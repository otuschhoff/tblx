package tblx_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jedib0t/go-pretty/v6/text"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/cli"
	"github.com/otuschhoff/tblx/export"
)

func TestTableCellTonesRenderWithLegacyANSI(t *testing.T) {
	tests := []struct {
		tone tblx.Tone
		want string
	}{{tblx.ToneDefault, "value"}, {tblx.ToneMuted, tblx.Grey("value")}, {tblx.ToneEmphasis, tblx.Bold("value")}, {tblx.ToneInfo, tblx.Cyan("value")}, {tblx.ToneSuccess, tblx.Green("value")}, {tblx.ToneWarning, tblx.Yellow("value")}, {tblx.ToneCritical, tblx.Red("value")}}
	for _, test := range tests {
		model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{tblx.Cell{Text: "value", Tone: test.tone}}}}
		if rendered := cli.Render(model, cli.Options{Color: true}); !strings.Contains(rendered, test.want) {
			t.Errorf("tone %q missing %q in %q", test.tone, test.want, rendered)
		}
	}
}

func TestCellValueSupportsDisplayExportAndSort(t *testing.T) {
	model := tblx.Table{Columns: []tblx.Column{{Header: "WHEN", Kind: tblx.KindDate}}, Rows: []tblx.Row{{tblx.Cell{Value: time.Date(2026, 9, 12, 8, 30, 0, 0, time.UTC), Text: "later"}}, {tblx.Cell{Value: time.Date(2026, 9, 11, 8, 30, 0, 0, time.UTC), Text: "earlier"}}}}
	data := export.DataFor(model)
	if data.Rows[0][0] != "later" {
		t.Fatalf("exported display text = %q", data.Rows[0][0])
	}
	viewed, err := model.ApplyView(tblx.ViewOptions{Sort: []string{"when:asc"}})
	if err != nil {
		t.Fatal(err)
	}
	if cell, ok := viewed.Rows[0][0].(tblx.Cell); !ok || cell.Text != "earlier" {
		t.Fatalf("first sorted cell = %T(%v), want a Cell displaying earlier", viewed.Rows[0][0], viewed.Rows[0][0])
	}
}

func TestHiddenColumnsAreExcludedFromExports(t *testing.T) {
	model := tblx.Table{Columns: []tblx.Column{{Header: "VISIBLE"}, {Header: "SECRET", Hidden: true}}, Rows: []tblx.Row{{"shown", "hidden"}}, Footer: tblx.Row{"total", "secret total"}}
	data := export.DataFor(model)
	if !reflect.DeepEqual(data.Headers, []string{"VISIBLE"}) || !reflect.DeepEqual(data.Rows, [][]string{{"shown"}, {"total"}}) {
		t.Fatalf("export includes hidden column: %#v", data)
	}
}

func TestNumericKindUsesAutomaticRightAlignment(t *testing.T) {
	model := tblx.Table{Columns: []tblx.Column{{Header: "COUNT", Kind: tblx.KindNumber}}, Rows: []tblx.Row{{2}}}
	configs := cli.ColumnLayout(model)
	if len(configs) != 1 || configs[0].Align != text.AlignRight {
		t.Fatalf("numeric CLI alignment = %#v", configs)
	}
}

func TestCellBoldAndUnderlineRenderWithLegacyANSI(t *testing.T) {
	rendered := cli.Render(tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{tblx.Cell{Text: "value", Bold: true, Underline: true}}}}, cli.Options{Color: true})
	if !strings.Contains(rendered, tblx.ANSIBold) || !strings.Contains(rendered, tblx.ANSIUnderline) {
		t.Fatalf("bold/underline cell = %q", rendered)
	}
}
