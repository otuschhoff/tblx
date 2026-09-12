package tabular

import (
	"github.com/jedib0t/go-pretty/v6/table"
	"reflect"
	"testing"
)

func TestGUIPayloadExtractionAndTypeInference(t *testing.T) {
	spec := Spec{Title: "Test Cluster Volumes", Columns: []Column{TextColumn("VOLUME"), RightColumn("USED"), RightColumn("PCT"), FixedColumn("GRAPH", 6), TextColumn("STATUS")}, Rows: []table.Row{{"vol01", "1.5 TB", "85 %", "=======", "OK"}, {"vol02", "200 GB", "40 %", "==", "WARN"}, {"vol03", "10 MB", "5 %", "=", "ERROR"}}, Footer: table.Row{"TOTAL", "1.71 TB", "", "", ""}}
	payload := spec.GUIPayload()
	if payload.Title != "Test Cluster Volumes" {
		t.Errorf("payload.Title = %q", payload.Title)
	}
	if len(payload.Headers) != 5 {
		t.Fatalf("headers len = %d", len(payload.Headers))
	}
	expectedTypes := []string{"text", "bytes", "percent", "graph", "status"}
	for index, column := range payload.Headers {
		if column.Type != expectedTypes[index] {
			t.Errorf("column %d (%s) type = %q, want %q", index, column.Header, column.Type, expectedTypes[index])
		}
	}
	if len(payload.Rows) != 3 || payload.Stats.TotalRows != 3 {
		t.Fatalf("payload rows/stats = %#v", payload)
	}
	if !reflect.DeepEqual(payload.Footer, []string{"TOTAL", "1.71 TB", "", "", ""}) {
		t.Errorf("footer = %v", payload.Footer)
	}
}
func TestGUIPayloadUsesColumnConfigForGraphTypeAndAlignment(t *testing.T) {
	payload := (Spec{Columns: []Column{RightColumn("USED PHYS"), FixedColumn("GRAPH", 6)}, Rows: []table.Row{{"1.5 TB", "====  "}}}).GUIPayload()
	if payload.Headers[0].Align != "right" || payload.Headers[0].Type != "bytes" {
		t.Fatalf("numeric header = %#v", payload.Headers[0])
	}
	if payload.Headers[1].Type != "graph" {
		t.Fatalf("graph header = %#v", payload.Headers[1])
	}
}
func TestGUIPayloadPreservesMutedNumericCells(t *testing.T) {
	payload := (Spec{Columns: []Column{RightColumn("USED")}, Rows: []table.Row{{Grey("5.00 GB")}, {"1.00 TB"}}}).GUIPayload()
	if len(payload.Muted) != 2 || !payload.Muted[0][0] || payload.Muted[1][0] {
		t.Fatalf("muted cells = %#v", payload.Muted)
	}
}

type recordingSink struct {
	model   Table
	options ExportOptions
}

func (sink *recordingSink) Table(model Table, options ExportOptions) error {
	sink.model = model
	sink.options = options
	return nil
}
func TestDefaultSinkCallback(t *testing.T) {
	sink := &recordingSink{}
	restore := SetDefaultSink(sink)
	defer restore()
	spec := Spec{Title: "Interception Test", Columns: TextColumns("A", "B"), Rows: []table.Row{{"1", "2"}}}
	options := ExportOptions{BaseName: "captured"}
	if err := PrintAndExport(spec, options); err != nil {
		t.Fatal(err)
	}
	if sink.model.Title != "Interception Test" || len(sink.model.Rows) != 1 || sink.options.BaseName != options.BaseName {
		t.Fatalf("captured table/options = %#v / %#v", sink.model, sink.options)
	}
}
func TestGUITablePayloadSpecPreservesProjection(t *testing.T) {
	payload := GUITablePayload{Title: "Projected", Headers: []GUIColumn{{Key: "used", Header: "USED", Align: "right", Type: "bytes"}, {Key: "host", Header: "HOST", Align: "left", Type: "text"}}, Rows: [][]string{{"2 GB", "host-b"}, {"1 GB", "host-a"}}, Footer: []string{"3 GB", "TOTAL"}}
	spec := payload.Spec()
	if spec.Title != payload.Title || len(spec.Columns) != 2 || spec.Columns[0].Header != "USED" {
		t.Fatalf("spec metadata = %#v", spec)
	}
	if got := spec.GUIPayload(); !reflect.DeepEqual(got.Rows, payload.Rows) || !reflect.DeepEqual(got.Footer, payload.Footer) {
		t.Fatalf("round-trip payload = %#v", got)
	}
}
func TestGUITablePayloadSpecPreservesCellTones(t *testing.T) {
	payload := GUITablePayload{Headers: []GUIColumn{{Key: "status", Header: "STATUS", Type: "status"}}, Rows: [][]string{{"WARN"}}, CellTones: [][]Tone{{ToneWarning}}, Stats: GUITableStats{TotalRows: 1}}
	roundTrip := payload.Spec().GUIPayload()
	if len(roundTrip.CellTones) != 1 || roundTrip.CellTones[0][0] != ToneWarning {
		t.Fatalf("round-trip cell tones = %#v", roundTrip.CellTones)
	}
}
