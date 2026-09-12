package view

import (
	"github.com/otuschhoff/tabular"
	"testing"
)

func TestApplyProjectsNeutralTable(t *testing.T) {
	model := tabular.Table{Columns: tabular.TextColumns("A", "B"), Rows: []tabular.Row{{"1", "2"}}}
	viewed, err := Apply(model, Options{HideCols: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(viewed.Columns) != 1 || viewed.Columns[0].Header != "B" {
		t.Fatalf("viewed columns = %#v", viewed.Columns)
	}
}
