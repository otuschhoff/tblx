package export

import (
	"github.com/otuschhoff/tblx"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAllPreservesMultiTableLayout(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "tables.csv")
	models := []tblx.Table{{Title: "First", Columns: tblx.TextColumns("A"), Rows: []tblx.Row{{"1"}}}, {Title: "Second", Columns: tblx.TextColumns("B"), Rows: []tblx.Row{{"2"}}}}
	options := Options{CSV: path}
	if formats := options.Requested(); len(formats) != 1 || formats[0] != CSV {
		t.Fatalf("requested formats = %#v", formats)
	}
	if err := WriteAll(models, options); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"01 First.csv", "02 Second.csv"} {
		if _, err := os.Stat(filepath.Join(directory, "tables", name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
