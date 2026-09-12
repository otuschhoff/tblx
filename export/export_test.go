package export

import (
	"github.com/otuschhoff/tabular"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAllPreservesMultiTableLayout(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "tables.csv")
	models := []tabular.Table{{Title: "First", Columns: tabular.TextColumns("A"), Rows: []tabular.Row{{"1"}}}, {Title: "Second", Columns: tabular.TextColumns("B"), Rows: []tabular.Row{{"2"}}}}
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
