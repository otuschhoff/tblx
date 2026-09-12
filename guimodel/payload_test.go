package guimodel

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/otuschhoff/tabular"
)

func TestPayloadForV1ProjectionAndRoundTrip(t *testing.T) {
	model := tabular.Table{
		Title: "Volumes",
		Columns: []tabular.Column{
			{Key: "name", Header: "NAME"},
			{Key: "used", Header: "USED", Kind: tabular.KindBytes, Align: tabular.AlignRight},
			{Key: "graph", Header: "GRAPH", Kind: tabular.KindGraph, Graph: &tabular.GraphHints{Of: "used", Max: 100, Warn: 70, Critical: 90}},
		},
		Rows:   []tabular.Row{{tabular.Cell{Text: "vol1", Link: "object://vol1"}, tabular.Cell{Text: "80 GB", Tone: tabular.ToneWarning}, "========"}},
		Footer: tabular.Row{"TOTAL", "80 GB", ""},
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
	first := roundTrip.Rows[0][0].(tabular.Cell)
	second := roundTrip.Rows[0][1].(tabular.Cell)
	if first.Link != "object://vol1" || second.Tone != tabular.ToneWarning {
		t.Fatalf("round-trip cells = %#v", roundTrip.Rows[0])
	}
}

func TestPayloadV1JSONDoesNotExposeLegacyFields(t *testing.T) {
	encoded, err := json.Marshal(PayloadFor(tabular.Table{Columns: []tabular.Column{{Header: "A"}}, Rows: []tabular.Row{{"x"}}}))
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

func TestPayloadForInfersOnlyDefaultKind(t *testing.T) {
	model := tabular.Table{
		Columns: []tabular.Column{{Header: "AUTO", Align: tabular.AlignRight}, {Header: "EXPLICIT", Kind: tabular.KindNumber}},
		Rows:    []tabular.Row{{"5 GB", "5 GB"}},
	}
	payload := PayloadFor(model)
	if payload.Columns[0].Kind != KindBytes || payload.Columns[1].Kind != KindNumber {
		t.Fatalf("kinds = %#v", payload.Columns)
	}
}

func TestPayloadForInfersKindsAndIncludesFooter(t *testing.T) {
	model := tabular.Table{
		Title: "Test Cluster Volumes",
		Columns: []tabular.Column{
			tabular.TextColumn("VOLUME"),
			tabular.RightColumn("USED"),
			tabular.RightColumn("PCT"),
			tabular.FixedColumn("GRAPH", 6),
			tabular.TextColumn("STATUS"),
		},
		Rows: []tabular.Row{
			{"vol01", "1.5 TB", "85 %", "=======", "OK"},
			{"vol02", "200 GB", "40 %", "==", "WARN"},
			{"vol03", "10 MB", "5 %", "=", "ERROR"},
		},
		Footer: tabular.Row{"TOTAL", "1.71 TB", "", "", ""},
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
	model := tabular.Table{
		Columns: []tabular.Column{{Key: "used", Header: "USED"}, tabular.LeftFixedColumn("GRAPH", 6)},
		Rows:    []tabular.Row{{"5 GB", "===   "}},
	}
	payload := PayloadFor(model)
	if payload.Columns[1].Kind != KindGraph || payload.Columns[1].Graph == nil || payload.Columns[1].Graph.Of != "used" {
		t.Fatalf("legacy graph column = %#v", payload.Columns[1])
	}
}

func TestPayloadForOmitsHiddenColumnsAndKeepsMetadataAligned(t *testing.T) {
	model := tabular.Table{
		Columns: []tabular.Column{{Header: "A"}, {Header: "SECRET", Hidden: true}, {Header: "B"}},
		Rows:    []tabular.Row{{tabular.Cell{Text: "a", Link: "a-link"}, tabular.Cell{Text: "secret", Tone: tabular.ToneCritical}, tabular.Cell{Text: "b", Tone: tabular.ToneSuccess}}},
	}
	payload := PayloadFor(model)
	if !reflect.DeepEqual(payload.Rows, [][]string{{"a", "b"}}) || payload.Footer != nil || payload.CellTones[0][1] != ToneSuccess || payload.CellLinks[0][0] != "a-link" {
		t.Fatalf("projected payload = %#v", payload)
	}
}
