package guimodel

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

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
	first := roundTrip.Rows[0][0].(tblx.Cell)
	second := roundTrip.Rows[0][1].(tblx.Cell)
	if first.Link != "object://vol1" || second.Tone != tblx.ToneWarning {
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
