package guimodel

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/otuschhoff/tblx"
)

func TestPayloadForV1ProjectionAndRoundTrip(t *testing.T) {
	model := tblx.Table{
		Title: "Volumes",
		Columns: []tblx.Column{
			{Key: "name", Header: "NAME"},
			{Key: "used", Header: "USED", Kind: tblx.KindBytes, Align: tblx.AlignRight},
			{Key: "graph", Header: "GRAPH", Kind: tblx.KindGraph, Graph: &tblx.GraphHints{Of: "used", Max: 100, Warn: 70, Critical: 90}},
		},
		Rows:   []tblx.Row{{tblx.Cell{Text: "vol1", Link: "object://vol1"}, tblx.Cell{Text: "80 GB", Tone: tblx.ToneWarning}, "========"}},
		Footer: tblx.Row{"TOTAL", "80 GB", ""},
	}
	payload := PayloadFor(model)
	if payload.Version != Version || payload.Stats.TotalRows != 1 {
		t.Fatalf("version/stats = %d/%#v", payload.Version, payload.Stats)
	}
	if payload.Columns[1].Kind != KindBytes || payload.Columns[2].Graph == nil || payload.Columns[2].Graph.Of != "used" {
		t.Fatalf("columns = %#v", payload.Columns)
	}
	if payload.CellTones[0][1] != ToneWarning || payload.CellLinks[0][0] != "object://vol1" {
		t.Fatalf("cell metadata = %#v / %#v", payload.CellTones, payload.CellLinks)
	}
	roundTrip := payload.Table()
	if roundTrip.Columns[2].Graph == nil || roundTrip.Columns[2].Graph.Warn != 70 {
		t.Fatalf("round-trip graph = %#v", roundTrip.Columns[2].Graph)
	}
	first, firstOK := roundTrip.Rows[0][0].(tblx.Cell)
	second, secondOK := roundTrip.Rows[0][1].(tblx.Cell)
	if !firstOK || !secondOK || first.Link != "object://vol1" || second.Tone != tblx.ToneWarning {
		t.Fatalf("round-trip cells = %#v", roundTrip.Rows[0])
	}
}

func TestPayloadV1JSONDoesNotExposeLegacyFields(t *testing.T) {
	encoded, err := json.Marshal(PayloadFor(tblx.Table{Columns: []tblx.Column{{Header: "A"}}, Rows: []tblx.Row{{"x"}}}))
	if err != nil {
		t.Fatal(err)
	}
	jsonText := string(encoded)
	for _, forbidden := range []string{`"headers"`, `"type"`, `"muted"`, `"graphMax"`} {
		if strings.Contains(jsonText, forbidden) {
			t.Errorf("v1 JSON contains legacy field %s: %s", forbidden, jsonText)
		}
	}
	for _, required := range []string{`"version":1`, `"columns"`, `"kind":"text"`} {
		if !strings.Contains(jsonText, required) {
			t.Errorf("v1 JSON lacks %s: %s", required, jsonText)
		}
	}
}

func TestInferencePreservesUnicodeCaseMapping(t *testing.T) {
	for _, test := range []struct {
		text string
		want bool
	}{
		{text: "miSmAtCh", want: true},
		{text: "m\u0131smatch", want: true},
		{text: "\u017fuccess", want: true},
		{text: "o\u212a", want: false},
		{text: "mismatch!", want: false},
		{text: "ok\xff", want: false},
	} {
		if got := isStatusCell(test.text); got != test.want {
			t.Errorf("isStatusCell(%q) = %t, want %t", test.text, got, test.want)
		}
	}
	rows := []tblx.Row{{" 1 \u212a "}, {"2 MiB"}, {"3"}}
	if got := inferNumericKind(rows, 0); got != KindBytes {
		t.Errorf("inferNumericKind(%q) = %q, want %q", rows, got, KindBytes)
	}
}

type namedStatus int

func (namedStatus) String() string { return "warning" }

func TestPayloadIntegerInferencePreservesFormatting(t *testing.T) {
	model := tblx.Table{
		Columns: tblx.TextColumns("SIGNED", "UNSIGNED", "CUSTOM", "TYPED"),
		Rows:    []tblx.Row{{int8(-42), uint64(math.MaxUint64), namedStatus(42), tblx.Cell{Value: 42, Text: "42%"}}},
	}
	payload := PayloadFor(model)
	for index, want := range []Kind{KindNumber, KindNumber, KindStatus, KindPercent} {
		if got := payload.Columns[index].Kind; got != want {
			t.Errorf("column %d kind = %q, want %q", index, got, want)
		}
	}
	if want := []string{"-42", "18446744073709551615", "warning", "42%"}; !slices.Equal(payload.Rows[0], want) {
		t.Errorf("row = %q, want %q", payload.Rows[0], want)
	}
}

func TestPayloadIntegerInferenceHonorsCustomStripPattern(t *testing.T) {
	originalPattern := tblx.ANSIPattern
	t.Cleanup(func() { tblx.ANSIPattern = originalPattern })
	tblx.ANSIPattern = regexp.MustCompile(`42`)
	payload := PayloadFor(tblx.Table{Columns: tblx.TextColumns("COUNT"), Rows: []tblx.Row{{42}}})
	if payload.Columns[0].Kind != KindText || payload.Rows[0][0] != "" {
		t.Fatalf("custom strip yielded kind %q and cell %q", payload.Columns[0].Kind, payload.Rows[0][0])
	}
}

func TestPayloadForInfersOnlyDefaultKind(t *testing.T) {
	model := tblx.Table{
		Columns: []tblx.Column{{Header: "AUTO", Align: tblx.AlignRight}, {Header: "EXPLICIT", Kind: tblx.KindNumber}},
		Rows:    []tblx.Row{{"5 GB", "5 GB"}},
	}
	payload := PayloadFor(model)
	if payload.Columns[0].Kind != KindBytes || payload.Columns[1].Kind != KindNumber {
		t.Fatalf("kinds = %#v", payload.Columns)
	}
}

func TestPayloadForInfersKindsAndIncludesFooter(t *testing.T) {
	model := tblx.Table{
		Title: "Test Cluster Volumes",
		Columns: []tblx.Column{
			tblx.TextColumn("VOLUME"),
			tblx.RightColumn("USED"),
			tblx.RightColumn("PCT"),
			tblx.FixedColumn("GRAPH", 6),
			tblx.TextColumn("STATUS"),
		},
		Rows: []tblx.Row{
			{"vol01", "1.5 TB", "85 %", "=======", "OK"},
			{"vol02", "200 GB", "40 %", "==", "WARN"},
			{"vol03", "10 MB", "5 %", "=", "ERROR"},
		},
		Footer: tblx.Row{"TOTAL", "1.71 TB", "", "", ""},
	}
	payload := PayloadFor(model)
	wantKinds := []Kind{KindText, KindBytes, KindPercent, KindGraph, KindStatus}
	for index, column := range payload.Columns {
		if column.Kind != wantKinds[index] {
			t.Errorf("column %d (%s) kind = %q, want %q", index, column.Header, column.Kind, wantKinds[index])
		}
	}
	if payload.Title != model.Title || payload.Stats.TotalRows != 3 || !reflect.DeepEqual(payload.Footer, []string{"TOTAL", "1.71 TB", "", "", ""}) {
		t.Fatalf("payload metadata = %#v", payload)
	}
}

func TestPayloadForGivesLegacyGraphAnExplicitSource(t *testing.T) {
	model := tblx.Table{
		Columns: []tblx.Column{{Key: "used", Header: "USED"}, tblx.LeftFixedColumn("GRAPH", 6)},
		Rows:    []tblx.Row{{"5 GB", "===   "}},
	}
	payload := PayloadFor(model)
	if payload.Columns[1].Kind != KindGraph || payload.Columns[1].Graph == nil || payload.Columns[1].Graph.Of != "used" {
		t.Fatalf("legacy graph column = %#v", payload.Columns[1])
	}
}

func TestPayloadForUsesResolvedKeysForGraphSources(t *testing.T) {
	model := tblx.Table{
		Columns: []tblx.Column{
			{Key: "used", Header: "HIDDEN", Hidden: true},
			{Header: "USED"},
			tblx.LeftFixedColumn("GRAPH", 6),
			{Key: "used", Header: "EXPLICIT"},
			{Key: "used", Header: "DUPLICATE"},
			{Header: "EXPLICIT GRAPH", Kind: tblx.KindGraph, Graph: &tblx.GraphHints{Of: "used"}},
		},
		Rows: []tblx.Row{{"hidden", "5", "===", "9", "2", "====="}},
	}
	payload := PayloadFor(model)
	keys := make([]string, 0, len(payload.Columns))
	for _, column := range payload.Columns {
		keys = append(keys, column.Key)
	}
	if want := []string{"used_3", "graph", "used", "used_2", "explicit_graph"}; !slices.Equal(keys, want) {
		t.Fatalf("payload keys = %q, want %q", keys, want)
	}
	if graph := payload.Columns[1].Graph; graph == nil || graph.Of != "used_3" {
		t.Fatalf("implicit graph = %#v, want source used_3", graph)
	}
	if graph := payload.Columns[4].Graph; graph == nil || graph.Of != "used" {
		t.Fatalf("explicit graph = %#v, want source used", graph)
	}
	roundTrip := payload.Table()
	if roundTrip.Footer != nil {
		t.Fatalf("round-trip nil footer = %#v, want nil", roundTrip.Footer)
	}
	if got := PayloadFor(roundTrip); !reflect.DeepEqual(got.Columns, payload.Columns) {
		t.Fatalf("round-trip columns = %#v, want %#v", got.Columns, payload.Columns)
	}
}

func TestPayloadStripsExecutableLinkSchemes(t *testing.T) {
	model := tblx.Table{
		Columns: tblx.TextColumns("ITEM"),
		Rows: []tblx.Row{
			{tblx.Cell{Text: "js", Link: "javascript:alert(1)"}},
			{tblx.Cell{Text: "obfuscated", Link: " \tJaVa\nScRiPt:alert(1)"}},
			{tblx.Cell{Text: "vbs", Link: "vbscript:msgbox(1)"}},
			{tblx.Cell{Text: "data", Link: "data:text/html,<script>alert(1)</script>"}},
			{tblx.Cell{Text: "https", Link: "https://example.test/item"}},
			{tblx.Cell{Text: "custom", Link: "object://cluster/vol1"}},
			{tblx.Cell{Text: "relative", Link: "/items/42"}},
		},
	}
	payload := PayloadFor(model)
	wantLinks := [][]string{{""}, {""}, {""}, {""}, {"https://example.test/item"}, {"object://cluster/vol1"}, {"/items/42"}}
	if !reflect.DeepEqual(payload.CellLinks, wantLinks) {
		t.Fatalf("CellLinks = %#v, want %#v", payload.CellLinks, wantLinks)
	}
	untrusted := Payload{
		Version:   Version,
		Columns:   []Column{{Key: "item", Header: "ITEM", Align: AlignLeft, Kind: KindText}},
		Rows:      [][]string{{"bad"}, {"good"}},
		CellLinks: [][]string{{"javascript:evil()"}, {"object://ok"}},
	}
	reconstructed := untrusted.Table()
	if got, isCell := reconstructed.Rows[0][0].(string); !isCell || got != "bad" {
		t.Fatalf("unsafe wire link was retained on Table(): %#v", reconstructed.Rows[0][0])
	}
	if got, isCell := reconstructed.Rows[1][0].(tblx.Cell); !isCell || got.Link != "object://ok" {
		t.Fatalf("safe wire link lost on Table(): %#v", reconstructed.Rows[1][0])
	}
}

func TestPayloadForNormalizesExplicitGraphSourceLikeItsKey(t *testing.T) {
	const source = "used\xff"
	model := tblx.Table{Columns: []tblx.Column{
		{Key: source},
		{Header: "GRAPH", Kind: tblx.KindGraph, Graph: &tblx.GraphHints{Of: source}},
	}}
	columns := PayloadFor(model).Columns
	if graph := columns[1].Graph; graph == nil || graph.Of != columns[0].Key {
		t.Fatalf("graph = %#v, want source %q", graph, columns[0].Key)
	}
}

func TestPayloadForOmitsHiddenColumnsAndKeepsMetadataAligned(t *testing.T) {
	model := tblx.Table{
		Columns: []tblx.Column{{Header: "A"}, {Header: "SECRET", Hidden: true}, {Header: "B"}},
		Rows:    []tblx.Row{{tblx.Cell{Text: "a", Link: "a-link"}, tblx.Cell{Text: "secret", Tone: tblx.ToneCritical}, tblx.Cell{Text: "b", Tone: tblx.ToneSuccess}}},
	}
	payload := PayloadFor(model)
	if !reflect.DeepEqual(payload.Rows, [][]string{{"a", "b"}}) || payload.Footer != nil || payload.CellTones[0][1] != ToneSuccess || payload.CellLinks[0][0] != "a-link" {
		t.Fatalf("projected payload = %#v", payload)
	}
}

func TestPayloadForNormalizesSeparatorsAndAppliesRowTone(t *testing.T) {
	model := tblx.Table{
		Columns: []tblx.Column{{Header: "A"}, {Header: "B"}},
		Rows: []tblx.Row{
			{"first", tblx.Cell{Text: "warning", Tone: tblx.ToneWarning}},
			tblx.SeparatorRow(),
			{"second", "plain"},
		},
		RowTone: func(row tblx.Row) tblx.Tone {
			if row[0] == "first" {
				return tblx.ToneMuted
			}
			return tblx.ToneSuccess
		},
	}

	payload := PayloadFor(model)
	if !reflect.DeepEqual(payload.Rows, [][]string{{"first", "warning"}, {"second", "plain"}}) {
		t.Fatalf("rows = %#v", payload.Rows)
	}
	wantTones := [][]Tone{{ToneMuted, ToneWarning}, {ToneSuccess, ToneSuccess}}
	if !reflect.DeepEqual(payload.CellTones, wantTones) {
		t.Fatalf("cell tones = %#v, want %#v", payload.CellTones, wantTones)
	}
}

func TestPayloadForProjectsRowsFooterAndMetadataTogether(t *testing.T) {
	model := tblx.Table{
		Columns: []tblx.Column{{Header: "A"}, {Header: "SECRET", Hidden: true}, {Header: "B"}},
		Rows: []tblx.Row{
			tblx.SeparatorRow(),
			{"first", "mute", tblx.Cell{Text: "linked", Tone: tblx.ToneWarning, Link: "object://first"}},
			tblx.SeparatorRow(),
			tblx.SeparatorRow(),
			{"ragged"},
			{"wide", "plain", "last", "discarded"},
			tblx.SeparatorRow(),
		},
		Footer: tblx.Row{"TOTAL", "hidden total", "3", "discarded total"},
		RowTone: func(row tblx.Row) tblx.Tone {
			if len(row) > 1 && row[1] == "mute" {
				return tblx.ToneMuted
			}
			return tblx.ToneDefault
		},
	}

	payload := PayloadFor(model)
	wantRows := [][]string{{"first", "linked"}, {"ragged", ""}, {"wide", "last"}}
	if !reflect.DeepEqual(payload.Rows, wantRows) {
		t.Fatalf("rows = %#v, want %#v", payload.Rows, wantRows)
	}
	if !reflect.DeepEqual(payload.Footer, []string{"TOTAL", "3"}) {
		t.Fatalf("footer = %#v", payload.Footer)
	}
	if payload.Stats.TotalRows != len(wantRows) {
		t.Fatalf("total rows = %d, want %d", payload.Stats.TotalRows, len(wantRows))
	}
	wantTones := [][]Tone{{ToneMuted, ToneWarning}, {ToneDefault, ToneDefault}, {ToneDefault, ToneDefault}}
	if !reflect.DeepEqual(payload.CellTones, wantTones) {
		t.Fatalf("cell tones = %#v, want %#v", payload.CellTones, wantTones)
	}
	wantLinks := [][]string{{"", "object://first"}, {"", ""}, {"", ""}}
	if !reflect.DeepEqual(payload.CellLinks, wantLinks) {
		t.Fatalf("cell links = %#v, want %#v", payload.CellLinks, wantLinks)
	}

	roundTrip := payload.Table()
	linked, ok := roundTrip.Rows[0][1].(tblx.Cell)
	if !ok || linked.Text != "linked" || linked.Tone != tblx.ToneWarning || linked.Link != "object://first" {
		t.Fatalf("round-trip linked cell = %#v", roundTrip.Rows[0][1])
	}
}

func TestPayloadRowsCanBeAppendedIndependently(t *testing.T) {
	model := tblx.Table{
		Columns: tblx.TextColumns("VALUE"),
		Rows: []tblx.Row{
			{tblx.Cell{Text: "first", Tone: tblx.ToneSuccess, Link: "first-link"}},
			{tblx.Cell{Text: "second", Tone: tblx.ToneSuccess, Link: "second-link"}},
		},
	}
	payload := PayloadFor(model)
	payload.Rows[0] = append(payload.Rows[0], "extra")
	payload.CellTones[0] = append(payload.CellTones[0], ToneDefault)
	payload.CellLinks[0] = append(payload.CellLinks[0], "extra-link")
	model.Rows[1][0] = "changed source"
	if payload.Rows[1][0] != "second" || payload.CellTones[1][0] == ToneDefault || payload.CellLinks[1][0] != "second-link" {
		t.Fatalf("appending or changing the source changed the next payload row: %#v", payload)
	}
}

func TestPayloadForEmptyTable(t *testing.T) {
	payload := PayloadFor(tblx.Table{})
	if payload.Version != Version || payload.Stats.TotalRows != 0 || len(payload.Columns) != 0 || payload.Rows != nil || payload.Footer != nil || payload.CellTones != nil || payload.CellLinks != nil {
		t.Fatalf("empty payload = %#v", payload)
	}
}

func TestPayloadForFooterWithoutRows(t *testing.T) {
	payload := PayloadFor(tblx.Table{Columns: tblx.TextColumns("VALUE"), Footer: tblx.Row{"TOTAL"}})
	if payload.Rows == nil || len(payload.Rows) != 0 || !reflect.DeepEqual(payload.Footer, []string{"TOTAL"}) {
		t.Fatalf("footer-only payload = %#v", payload)
	}
}

func TestPayloadForConformsToV1Schema(t *testing.T) {
	resolved := resolveV1Schema(t)
	viewed := graphSourceModel(t)
	for _, test := range payloadSchemaCases(viewed) {
		t.Run(test.name, func(t *testing.T) {
			payload := PayloadFor(test.model)
			encoded, err := json.Marshal(payload)
			if err != nil {
				t.Fatalf("marshal payload: %v", err)
			}
			var instance any
			if err := json.Unmarshal(encoded, &instance); err != nil {
				t.Fatal(err)
			}
			if err := resolved.Validate(instance); err != nil {
				t.Errorf("validate payload: %v", err)
			}
			assertPayloadShape(t, payload)
			assertPayloadColumnReferences(t, payload.Columns)
			if test.check != nil {
				test.check(t, payload)
			}
		})
	}
}

func resolveV1Schema(t *testing.T) *jsonschema.Resolved {
	t.Helper()
	content, err := os.ReadFile("schema/payload.v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(content, &schema); err != nil {
		t.Fatal(err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func graphSourceModel(t *testing.T) tblx.Table {
	t.Helper()
	graphModel := tblx.Table{Columns: []tblx.Column{
		{Key: "source", Header: "SOURCE", Kind: tblx.KindNumber},
		{Key: "hidden", Header: "HIDDEN", Kind: tblx.KindNumber},
		{Key: "explicit", Header: "EXPLICIT", Kind: tblx.KindGraph, Graph: &tblx.GraphHints{Of: "source"}},
		{Key: "missing", Header: "MISSING", Kind: tblx.KindGraph, Graph: &tblx.GraphHints{Of: "hidden"}},
		{Key: "self", Header: "SELF", Kind: tblx.KindGraph, Graph: &tblx.GraphHints{Of: "self"}},
		{Key: "chain", Header: "CHAIN", Kind: tblx.KindGraph, Graph: &tblx.GraphHints{Of: "explicit"}},
		{Key: "implicit", Header: "IMPLICIT", Kind: tblx.KindGraph},
	}}
	viewed, err := graphModel.ApplyView(tblx.ViewOptions{
		HideCols: []string{"hidden"}, OrderCols: []string{"explicit", "source", "missing", "self", "chain", "implicit"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return viewed
}

type payloadSchemaCase struct {
	name  string
	model tblx.Table
	check func(*testing.T, Payload)
}

func payloadSchemaCases(viewed tblx.Table) []payloadSchemaCase {
	return []payloadSchemaCase{
		{name: "empty"},
		{name: "zero rows", model: tblx.Table{Columns: tblx.TextColumns("VALUE"), Footer: tblx.Row{"TOTAL"}}},
		{name: "zero visible columns", model: tblx.Table{
			Columns: []tblx.Column{{Header: "HIDDEN", Hidden: true}}, Rows: []tblx.Row{{"hidden"}, nil, tblx.SeparatorRow()},
		}, check: func(t *testing.T, payload Payload) {
			if len(payload.Rows) != 2 || len(payload.Columns) != 0 || payload.CellTones != nil || payload.CellLinks != nil {
				t.Errorf("unexpected zero-column payload: %+v", payload)
			}
		}},
		{name: "unknown kinds and tones", model: tblx.Table{
			Columns: []tblx.Column{{Header: "VALUE", Kind: tblx.Kind("future")}, {Header: "LINK"}},
			Rows: []tblx.Row{
				{42, tblx.Cell{Text: "entry", Tone: tblx.Tone("future"), Link: "object://entry"}},
				tblx.SeparatorRow(),
				{tblx.Cell{Text: "warning", Tone: tblx.ToneWarning}},
				nil,
			},
			RowTone: func(row tblx.Row) tblx.Tone {
				if len(row) == 1 {
					return tblx.Tone("future")
				}
				return tblx.ToneMuted
			},
		}, check: assertUnknownKindAndToneProjection},
		{name: "alignment", model: tblx.Table{
			Columns: []tblx.Column{
				{Header: "INFERRED"},
				{Header: "EXPLICIT", Kind: tblx.KindDuration},
				{Header: "LEFT", Align: tblx.AlignLeft},
				{Header: "CENTER", Kind: tblx.KindNumber, Align: tblx.AlignCenter},
			},
			Rows: []tblx.Row{{"5 GB", "1h", 3, 4}},
		}, check: func(t *testing.T, payload Payload) {
			for index, want := range []Align{AlignRight, AlignRight, AlignLeft, AlignCenter} {
				if got := payload.Columns[index].Align; got != want {
					t.Errorf("column %d align = %q, want %q", index, got, want)
				}
			}
		}},
		{name: "view graph sources", model: viewed, check: func(t *testing.T, payload Payload) {
			for index, want := range map[int]string{0: "source", 2: "", 3: "", 4: "", 5: "source"} {
				if got := payload.Columns[index].Graph; got == nil || got.Of != want {
					t.Errorf("graph %q = %+v, want source %q", payload.Columns[index].Key, got, want)
				}
			}
		}},
		{name: "graph without source and nonfinite hints", model: tblx.Table{Columns: []tblx.Column{
			{Kind: tblx.KindGraph, Graph: &tblx.GraphHints{Max: math.Inf(1), Warn: math.NaN(), Critical: 90}},
			{Kind: tblx.KindGraph},
			{Key: "hinted", Kind: tblx.KindNumber, Graph: &tblx.GraphHints{}},
			{Kind: tblx.KindGraph, Graph: &tblx.GraphHints{Of: "hinted"}},
		}}, check: assertNonfiniteGraphProjection},
	}
}

func assertUnknownKindAndToneProjection(t *testing.T, payload Payload) {
	t.Helper()
	if payload.Columns[0].Kind != KindText || payload.Columns[0].Align != AlignLeft {
		t.Errorf("unsupported kind projection = %+v", payload.Columns[0])
	}
	if want := [][]Tone{{ToneMuted, ToneMuted}, {ToneWarning, ToneDefault}, {ToneMuted, ToneMuted}}; !reflect.DeepEqual(payload.CellTones, want) {
		t.Errorf("cell tones = %v, want %v", payload.CellTones, want)
	}
	if want := [][]string{{"", "object://entry"}, {"", ""}, {"", ""}}; !reflect.DeepEqual(payload.CellLinks, want) {
		t.Errorf("cell links = %v, want %v", payload.CellLinks, want)
	}
}

func assertNonfiniteGraphProjection(t *testing.T, payload Payload) {
	t.Helper()
	if graph := payload.Columns[0].Graph; graph == nil || *graph != (Graph{Critical: 90}) {
		t.Errorf("graph = %+v, want only a critical threshold", graph)
	}
	if graph := payload.Columns[1].Graph; graph == nil || graph.Of != "" {
		t.Errorf("graph with no preceding non-graph source = %+v", graph)
	}
	if graph := payload.Columns[3].Graph; graph == nil || graph.Of != "" {
		t.Errorf("graph referring to a column with graph hints = %+v", graph)
	}
}

func assertPayloadShape(t *testing.T, payload Payload) {
	t.Helper()
	if payload.Stats.TotalRows != len(payload.Rows) {
		t.Errorf("total rows = %d, want %d", payload.Stats.TotalRows, len(payload.Rows))
	}
	width := len(payload.Columns)
	if len(payload.Footer) != 0 && len(payload.Footer) != width {
		t.Errorf("footer width = %d, want %d", len(payload.Footer), width)
	}
	if payload.CellTones != nil && len(payload.CellTones) != len(payload.Rows) {
		t.Fatalf("tone rows = %d, want %d", len(payload.CellTones), len(payload.Rows))
	}
	if payload.CellLinks != nil && len(payload.CellLinks) != len(payload.Rows) {
		t.Fatalf("link rows = %d, want %d", len(payload.CellLinks), len(payload.Rows))
	}
	for index, row := range payload.Rows {
		if len(row) != width || payload.CellTones != nil && len(payload.CellTones[index]) != width || payload.CellLinks != nil && len(payload.CellLinks[index]) != width {
			t.Errorf("row %d and its metadata must have width %d", index, width)
		}
	}
}

func assertPayloadColumnReferences(t *testing.T, projected []Column) {
	t.Helper()
	columns := make(map[string]Column, len(projected))
	for _, column := range projected {
		if _, exists := columns[column.Key]; exists || column.Key == "" {
			t.Errorf("duplicate or empty key %q", column.Key)
		}
		columns[column.Key] = column
	}
	for _, column := range projected {
		if column.Graph != nil && column.Graph.Of != "" {
			if source, exists := columns[column.Graph.Of]; !exists || source.Kind == KindGraph || source.Graph != nil || column.Key == column.Graph.Of {
				t.Errorf("column %q has invalid graph source %q", column.Key, column.Graph.Of)
			}
		}
	}
}
