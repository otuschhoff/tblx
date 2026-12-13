package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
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

func TestSetDefaultSinkRestoresOutOfOrder(t *testing.T) {
	base, first, second, third := &recordingSink{}, &recordingSink{}, &recordingSink{}, &recordingSink{}
	t.Cleanup(SetDefaultSink(base))
	restoreFirst := SetDefaultSink(first)
	t.Cleanup(restoreFirst)
	restoreSecond := SetDefaultSink(second)
	t.Cleanup(restoreSecond)
	restoreThird := SetDefaultSink(third)
	t.Cleanup(restoreThird)

	restoreSecond()
	if currentSink() != third {
		t.Error("restoring the middle registration displaced the newest sink")
	}
	restoreThird()
	if currentSink() != first {
		t.Error("restoring the newest sink did not reveal the surviving registration")
	}
	restoreSecond()
	restoreFirst()
	if currentSink() != base {
		t.Error("an already restored sink was revived")
	}
}

func TestSetDefaultSinkConcurrentRestores(t *testing.T) {
	base := &recordingSink{}
	t.Cleanup(SetDefaultSink(base))
	restoreFirst := SetDefaultSink(&recordingSink{})
	restoreDefault := SetDefaultSink(nil)
	t.Cleanup(restoreFirst)
	t.Cleanup(restoreDefault)
	if _, ok := currentSink().(StdoutSink); !ok {
		t.Fatal("nil registration did not select stdout")
	}
	var restores sync.WaitGroup
	for range 4 {
		restores.Go(restoreFirst)
		restores.Go(restoreDefault)
	}
	restores.Wait()
	if currentSink() != base {
		t.Error("concurrent restores did not reveal the surviving registration")
	}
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

type mutatingSink struct{}

func (mutatingSink) Table(model tblx.Table, _ export.Options) error {
	model.Rows[0][0] = "sink changed row"
	return nil
}

func TestCollectorSnapshotsTableStructureBeforePrinting(t *testing.T) {
	t.Cleanup(SetDefaultSink(mutatingSink{}))
	var shared bytes.Buffer
	model := tblx.Table{
		Columns: tblx.TextColumns("VALUE"),
		Rows:    []tblx.Row{{tblx.Cell{Text: "original"}}, tblx.SeparatorRow(), {&shared}},
		Footer:  tblx.Row{"TOTAL"},
	}
	var collector Collector
	collector.Print(model)
	model.Columns[0].Header = "changed header"
	model.Rows[0][0] = "caller changed cell"
	model.Rows[1][0] = "caller changed separator"
	model.Rows[2] = tblx.Row{"caller replaced row"}
	model.Footer[0] = "caller changed footer"
	shared.WriteString("borrowed value")

	path := filepath.Join(t.TempDir(), "table.json")
	if err := collector.Export(export.Options{JSON: path}); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]string
	if err := json.Unmarshal(encoded, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0]["value"] != "original" || rows[1]["value"] != "borrowed value" || rows[2]["value"] != "TOTAL" {
		t.Errorf("exported rows = %v", rows)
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

func TestCollectorPrintCheckedPropagatesErrorAndRetainsSnapshot(t *testing.T) {
	sinkErr := errors.New("sink failed")
	t.Cleanup(SetDefaultSink(StdoutSink{Out: failingWriter{err: sinkErr}}))
	var collector Collector
	model := tblx.Table{Title: "Captured", Columns: tblx.TextColumns("A"), Rows: []tblx.Row{{"value"}}}
	if err := collector.PrintChecked(model); !errors.Is(err, sinkErr) {
		t.Fatalf("PrintChecked error = %v, want %v", err, sinkErr)
	}
	model.Rows[0][0] = "mutated"
	path := filepath.Join(t.TempDir(), "captured.json")
	if err := collector.Export(export.Options{JSON: path}); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(encoded, []byte(`"value"`)) {
		t.Fatalf("snapshot not retained after sink failure: %s", encoded)
	}
}
