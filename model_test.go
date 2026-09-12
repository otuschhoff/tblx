package tblx

import (
	"testing"
	"time"
)

func TestCellValueSupportsDisplayAndSort(t *testing.T) {
	model := Table{Columns: []Column{{Header: "WHEN", Kind: KindDate}}, Rows: []Row{{Cell{Value: time.Date(2026, 9, 12, 8, 30, 0, 0, time.UTC), Text: "later"}}, {Cell{Value: time.Date(2026, 9, 11, 8, 30, 0, 0, time.UTC), Text: "earlier"}}}}
	if got := model.Rows[0][0].(Cell).TextValue(); got != "later" {
		t.Fatalf("display text = %q", got)
	}
	viewed, err := model.ApplyView(ViewOptions{Sort: []string{"when:asc"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := viewed.Rows[0][0].(Cell).Text; got != "earlier" {
		t.Fatalf("typed sort first row = %q", got)
	}
}

func TestColumnConstructors(t *testing.T) {
	columns := RightAlignColumnNumbers(TextColumns("A", "B", "C"), 2, 9)
	if columns[1].Align != AlignRight || columns[0].Align != AlignAuto {
		t.Fatalf("columns = %+v", columns)
	}
	if HeaderRow(nil) != nil {
		t.Fatal("empty HeaderRow must be nil")
	}
}
