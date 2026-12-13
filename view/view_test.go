package view

import (
	"errors"
	"testing"

	"github.com/otuschhoff/tblx"
)

func TestApplyProjectsNeutralTable(t *testing.T) {
	model := tblx.Table{Columns: tblx.TextColumns("A", "B"), Rows: []tblx.Row{{"1", "2"}}}
	viewed, err := Apply(model, Options{HideCols: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(viewed.Columns) != 1 || viewed.Columns[0].Header != "B" {
		t.Fatalf("viewed columns = %#v", viewed.Columns)
	}
	if _, err := Apply(model, Options{Sort: []string{"missing"}}); !errors.Is(err, ErrUnknownColumn) {
		t.Fatalf("unknown column error = %v, want ErrUnknownColumn", err)
	}
}
