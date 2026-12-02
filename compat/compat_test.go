package compat

import (
	"testing"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"

	"github.com/otuschhoff/tblx"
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
	if got := painter(tblx.Row{"volume", "off"}); got != tblx.ToneMuted {
		t.Fatalf("adapted row tone = %q", got)
	}
}

func TestRowPainterAdapterHandlesNil(t *testing.T) {
	if RowPainterAdapter(nil) != nil {
		t.Fatal("nil painter adapter must return nil")
	}
}

func TestToneFromColors(t *testing.T) {
	for _, test := range []struct {
		colors text.Colors
		want   tblx.Tone
	}{{text.Colors{text.FgHiBlack}, tblx.ToneMuted}, {text.Colors{text.FgCyan}, tblx.ToneInfo}, {text.Colors{text.FgGreen}, tblx.ToneSuccess}, {text.Colors{text.FgYellow}, tblx.ToneWarning}, {text.Colors{text.FgRed}, tblx.ToneCritical}, {text.Colors{text.Bold}, tblx.ToneEmphasis}} {
		if got := ToneFromColors(test.colors); got != test.want {
			t.Errorf("ToneFromColors(%v) = %q, want %q", test.colors, got, test.want)
		}
	}
}
