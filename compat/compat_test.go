package compat

import (
	"testing"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/otuschhoff/tabular"
)

func TestFromPrettyRows(t *testing.T) {
	rows := FromPrettyRows([]table.Row{{"value"}})
	if len(rows) != 1 || rows[0][0] != "value" {
		t.Fatalf("adapted rows = %#v", rows)
	}
}

func TestRowPainterAdapter(t *testing.T) {
	painter := RowPainterAdapter(func(row table.Row) text.Colors {
		if len(row) > 1 && row[1] == "off" {
			return text.Colors{text.FgHiBlack}
		}
		return nil
	})
	if got := painter(tabular.Row{"volume", "off"}); got != tabular.ToneMuted {
		t.Fatalf("adapted row tone = %q", got)
	}
}

func TestRowPainterAdapterHandlesNil(t *testing.T) {
	if RowPainterAdapter(nil) != nil {
		t.Fatal("nil painter adapter must return nil")
	}
}
