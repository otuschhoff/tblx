package output

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/cli"
	"github.com/otuschhoff/tblx/export"
)

type recordingSink struct {
	model   tblx.Table
	options export.Options
}

func (sink *recordingSink) Table(model tblx.Table, options export.Options) error {
	sink.model = model
	sink.options = options
	return nil
}

func TestStdoutSinkRendersTable(t *testing.T) {
	var output bytes.Buffer
	sink := StdoutSink{Out: &output}
	model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{"one"}}}
	if err := sink.Table(model, export.Options{}); err != nil {
		t.Fatal(err)
	}
	if output.String() != cli.Render(model, cli.Options{Color: true})+"\n" {
		t.Fatalf("sink output = %q", output.String())
	}
}

func TestStdoutSinkRoutesExportAnnouncementToOut(t *testing.T) {
	var output bytes.Buffer
	sink := StdoutSink{Out: &output}
	model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{"one"}}}
	path := filepath.Join(t.TempDir(), "table.json")
	if err := sink.Table(model, export.Options{JSON: path}); err != nil {
		t.Fatal(err)
	}
	want := cli.Render(model, cli.Options{Color: true}) + "\nwrote 1 rows to " + path + "\n"
	if output.String() != want {
		t.Errorf("sink output = %q, want %q", output.String(), want)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

type failingWriter struct{ err error }

func (writer failingWriter) Write([]byte) (int, error) { return 0, writer.err }

func TestStdoutSinkReturnsRenderErrorBeforeExport(t *testing.T) {
	model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{"one"}}}
	writeErr := errors.New("test writer failed")
	sink := StdoutSink{Out: failingWriter{err: writeErr}}
	path := filepath.Join(t.TempDir(), "table.json")
	if err := sink.Table(model, export.Options{JSON: path}); !errors.Is(err, writeErr) {
		t.Errorf("sink error = %v, want %v", err, writeErr)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("export should not have started; stat error = %v", err)
	}
}

func TestSetDefaultSinkRestoreIsIdempotent(t *testing.T) {
	first := &recordingSink{}
	restoreFirst := SetDefaultSink(first)
	second := &recordingSink{}
	restoreSecond := SetDefaultSink(second)
	Print(tblx.Table{Title: "second"})
	if second.model.Title != "second" || first.model.Title != "" {
		t.Fatalf("active sink capture = first:%q second:%q", first.model.Title, second.model.Title)
	}
	restoreSecond()
	restoreSecond()
	Print(tblx.Table{Title: "first"})
	if first.model.Title != "first" {
		t.Fatalf("restored sink title = %q", first.model.Title)
	}
	restoreFirst()
}

func TestDefaultSinkCallback(t *testing.T) {
	sink := &recordingSink{}
	restore := SetDefaultSink(sink)
	defer restore()
	model := tblx.Table{Title: "Interception Test", Columns: tblx.TextColumns("A", "B"), Rows: []tblx.Row{{"1", "2"}}}
	options := export.Options{BaseName: "captured"}
	if err := PrintAndExport(model, options); err != nil {
		t.Fatal(err)
	}
	if sink.model.Title != "Interception Test" || len(sink.model.Rows) != 1 || sink.options.BaseName != options.BaseName {
		t.Fatalf("captured table/options = %#v / %#v", sink.model, sink.options)
	}
}

func TestCollectorExportsAllPrintedTables(t *testing.T) {
	sink := &recordingSink{}
	restore := SetDefaultSink(sink)
	defer restore()
	var collector Collector
	collector.Print(tblx.Table{Title: "First", Columns: tblx.TextColumns("A"), Rows: []tblx.Row{{"1"}}})
	collector.Print(tblx.Table{Title: "Second", Columns: tblx.TextColumns("B"), Rows: []tblx.Row{{"2"}}})
	path := filepath.Join(t.TempDir(), "tables.json")
	if err := collector.Export(export.Options{JSON: path}); err != nil {
		t.Fatal(err)
	}
}
