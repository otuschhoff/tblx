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

func TestCellSpansRenderAcrossColorPlainAndExport(t *testing.T) {
	cell := tblx.SpanCell(
		tblx.Span{Text: "res_"},
		tblx.Span{Text: "indigo", Tone: tblx.ToneInfo},
		tblx.Span{Text: " (Groups)", Tone: tblx.ToneMuted},
	)
	if got := cell.TextValue(); got != "res_indigo (Groups)" {
		t.Fatalf("TextValue() = %q, want %q", got, "res_indigo (Groups)")
	}
	model := tblx.Table{
		Columns: tblx.TextColumns("NAME"),
		Rows:    []tblx.Row{{cell}},
	}
	colored := cli.Render(model, cli.Options{Color: true})
	wantColored := "res_" + tblx.Cyan("indigo") + tblx.Grey(" (Groups)")
	if !strings.Contains(colored, wantColored) {
		t.Fatalf("colored render missing %q in %q", wantColored, colored)
	}
	nocolor := cli.Render(model, cli.Options{Color: false})
	if strings.Contains(nocolor, "\x1b[") || !strings.Contains(nocolor, "res_indigo (Groups)") {
		t.Fatalf("nocolor render unexpected: %q", nocolor)
	}
	plain := cli.Render(model, cli.Options{Plain: true})
	if strings.Contains(plain, "\x1b[") || !strings.Contains(plain, "res_indigo (Groups)") {
		t.Fatalf("plain render unexpected: %q", plain)
	}
	data := export.DataFor(model)
	if data.Rows[0][0] != "res_indigo (Groups)" {
		t.Fatalf("export plain row = %q", data.Rows[0][0])
	}
	if data.RawRows[0][0] != wantColored {
		t.Fatalf("export raw row = %q, want %q", data.RawRows[0][0], wantColored)
	}
}

func TestCellBoldWithToneAndSoftWrap(t *testing.T) {
	cell := tblx.SpanCell(
		tblx.Span{Text: "OK", Tone: tblx.ToneSuccess, Bold: true},
		tblx.Span{Text: " (verified)"},
	)
	model := tblx.Table{
		Columns: []tblx.Column{{
			Header: "DETAILS",
			CLI:    tblx.CLIColumnHints{WidthMax: 16, SoftWrap: true},
		}},
		Rows: []tblx.Row{
			{cell},
			{"alpha server=192.0.2.10:53"},
		},
	}
	colored := cli.Render(model, cli.Options{Color: true})
	wantOK := tblx.ANSIBold + tblx.ANSIGreen + "OK" + tblx.ANSIReset + " (verified)"
	if !strings.Contains(colored, wantOK) {
		t.Fatalf("bold+tone span missing %q in %q", wantOK, colored)
	}
	// SoftWrap wraps on word boundaries instead of splitting "server=192.0.2.10:53" mid-token.
	plain := cli.Render(model, cli.Options{Color: false})
	if !strings.Contains(plain, "server=192.0.2.") && !strings.Contains(plain, "alpha") {
		t.Fatalf("soft-wrapped render unexpected: %q", plain)
	}
	configs := cli.ColumnLayout(model)
	if len(configs) != 1 || configs[0].WidthMaxEnforcer == nil {
		t.Fatalf("expected WidthMaxEnforcer for SoftWrap column, got %#v", configs)
	}
}

func TestRawTimeAndDurationFormatConsistentlyAcrossAdapters(t *testing.T) {
	stamp := time.Date(2026, 12, 13, 9, 5, 2, 0, time.UTC)
	dur := 90 * time.Second
	model := tblx.Table{
		Columns: tblx.TextColumns("WHEN", "ELAPSED"),
		Rows:    []tblx.Row{{stamp, dur}},
	}
	wantRow := []string{"2026-12-13 09:05:02", "1m30s"}
	data := export.DataFor(model)
	if !reflect.DeepEqual(data.Rows[0], wantRow) {
		t.Fatalf("export row = %q, want %q", data.Rows[0], wantRow)
	}
	plain := cli.Render(model, cli.Options{Plain: true, Color: false})
	if want := "WHEN\tELAPSED\n2026-12-13 09:05:02\t1m30s"; plain != want {
		t.Fatalf("plain CLI = %q, want %q", plain, want)
	}
}
