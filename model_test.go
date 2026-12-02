package tblx

import (
	"testing"
	"time"
)

func TestCellValueSupportsDisplayAndSort(t *testing.T) {
	model := Table{Columns: []Column{{Header: "WHEN", Kind: KindDate}}, Rows: []Row{{Cell{Value: time.Date(2026, 9, 12, 8, 30, 0, 0, time.UTC), Text: "later"}}, {Cell{Value: time.Date(2026, 9, 11, 8, 30, 0, 0, time.UTC), Text: "earlier"}}}}
	if cell, ok := model.Rows[0][0].(Cell); !ok || cell.TextValue() != "later" {
		t.Fatalf("display cell = %T(%v), want a Cell displaying later", model.Rows[0][0], model.Rows[0][0])
	}
	viewed, err := model.ApplyView(ViewOptions{Sort: []string{"when:asc"}})
	if err != nil {
		t.Fatal(err)
	}
	if cell, ok := viewed.Rows[0][0].(Cell); !ok || cell.Text != "earlier" {
		t.Fatalf("first sorted cell = %T(%v), want a Cell displaying earlier", viewed.Rows[0][0], viewed.Rows[0][0])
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
