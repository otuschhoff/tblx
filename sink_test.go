package tabular

import (
	"bytes"
	"github.com/jedib0t/go-pretty/v6/table"
	"testing"
)

func TestStdoutSinkRendersTable(t *testing.T) {
	var output bytes.Buffer
	sink := StdoutSink{Out: &output}
	model := FromSpec(Spec{Columns: TextColumns("VALUE"), Rows: []table.Row{{"one"}}})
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
	Print(Spec{Title: "second"})
	if second.model.Title != "second" || first.model.Title != "" {
		t.Fatalf("active sink capture = first:%q second:%q", first.model.Title, second.model.Title)
	}
	restoreSecond()
	restoreSecond()
	Print(Spec{Title: "first"})
	if first.model.Title != "first" {
		t.Fatalf("restored sink title = %q", first.model.Title)
	}
	restoreFirst()
}
