package tabular

import (
	"bytes"
	"testing"
)

type recordingSink struct {
	model   Table
	options ExportOptions
}

func (sink *recordingSink) Table(model Table, options ExportOptions) error {
	sink.model = model
	sink.options = options
	return nil
}

func TestStdoutSinkRendersTable(t *testing.T) {
	var output bytes.Buffer
	sink := StdoutSink{Out: &output}
	model := Table{Columns: TextColumns("VALUE"), Rows: []Row{{"one"}}}
	if err := sink.Table(model, ExportOptions{}); err != nil {
		t.Fatal(err)
	}
	if output.String() != model.Render()+"\n" {
		t.Fatalf("sink output = %q", output.String())
	}
}
func TestSetDefaultSinkRestoreIsIdempotent(t *testing.T) {
	first := &recordingSink{}
	restoreFirst := SetDefaultSink(first)
	second := &recordingSink{}
	restoreSecond := SetDefaultSink(second)
	Print(Table{Title: "second"})
	if second.model.Title != "second" || first.model.Title != "" {
		t.Fatalf("active sink capture = first:%q second:%q", first.model.Title, second.model.Title)
	}
	restoreSecond()
	restoreSecond()
	Print(Table{Title: "first"})
	if first.model.Title != "first" {
		t.Fatalf("restored sink title = %q", first.model.Title)
	}
	restoreFirst()
}
func TestDefaultSinkCallback(t *testing.T) {
	sink := &recordingSink{}
	restore := SetDefaultSink(sink)
	defer restore()
	model := Table{Title: "Interception Test", Columns: TextColumns("A", "B"), Rows: []Row{{"1", "2"}}}
	options := ExportOptions{BaseName: "captured"}
	if err := PrintAndExport(model, options); err != nil {
		t.Fatal(err)
	}
	if sink.model.Title != "Interception Test" || len(sink.model.Rows) != 1 || sink.options.BaseName != options.BaseName {
		t.Fatalf("captured table/options = %#v / %#v", sink.model, sink.options)
	}
}
