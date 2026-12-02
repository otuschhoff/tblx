package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/ansi"
)

func TestRenderCanStripColor(t *testing.T) {
	model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{tblx.Cell{Text: "warn", Tone: tblx.ToneWarning}}}}
	if rendered := Render(model, Options{Color: false}); strings.Contains(rendered, "\033[") {
		t.Fatalf("color-disabled render contains ANSI: %q", rendered)
	}
	if rendered := Render(model, Options{Color: true}); !strings.Contains(rendered, "\033[") {
		t.Fatalf("color-enabled render lacks ANSI: %q", rendered)
	}
}

func TestRenderWithoutColorMatchesStrippedColor(t *testing.T) {
	model := tblx.Table{
		Title:   tblx.Bold("Report\nsecond line"),
		Columns: []tblx.Column{tblx.TextColumn("NAME"), tblx.FixedColumn("WRAPPED", 6)},
		Rows: []tblx.Row{
			{"\x1b[34mblue\x1b[0m\x1b[2J", tblx.Cell{Text: "two long lines\nwith ANSI", Bold: true}},
			tblx.SeparatorRow(),
			{"ragged"},
		},
		Footer: tblx.Row{"TOTAL", tblx.Yellow("sum")},
	}
	originalPattern := ansi.Pattern
	t.Cleanup(func() { ansi.Pattern = originalPattern })
	for _, test := range []struct {
		name    string
		pattern *regexp.Regexp
	}{
		{name: "default SGR", pattern: originalPattern},
		{name: "custom partial SGR", pattern: regexp.MustCompile(`\x1b\[34m`)},
	} {
		t.Run(test.name, func(t *testing.T) {
			ansi.Pattern = test.pattern
			for _, style := range []tblx.Style{tblx.StyleDefault, tblx.StyleRounded} {
				for _, tone := range []func(tblx.Row) tblx.Tone{nil, func(tblx.Row) tblx.Tone { return tblx.ToneWarning }} {
					model.RowTone = tone
					want := ansi.Strip(Render(model, Options{Style: style, Color: true}))
					if got := Render(model, Options{Style: style}); got != want {
						t.Errorf("style %s with row tone %t: got %q, want %q", style, tone != nil, got, want)
					}
				}
			}
		})
	}
}

func TestRenderPreservesTableStructureAndLayout(t *testing.T) {
	model := tblx.Table{
		Title:   "Report\nscope=all",
		Columns: []tblx.Column{tblx.LeftColumn("NAME"), tblx.RightColumn("COUNT"), tblx.FixedColumn("GRAPH", 6)},
		Rows:    []tblx.Row{{"a", "10", tblx.MetricGraphCell(5, 10, 6)}, tblx.SeparatorRow(), {"TOTAL", "10", ""}},
		Footer:  tblx.Row{"FOOTER", "10", ""},
	}
	rendered := Render(model, Options{Color: true})
	for _, want := range []string{"Report", "scope=all", "NAME", "COUNT", "TOTAL", "FOOTER", "╭", "├", "╰"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered table missing %q:\n%s", want, rendered)
		}
	}
	wantLayout := []table.ColumnConfig{
		{Number: 1, Align: text.AlignLeft, AlignHeader: text.AlignLeft},
		{Number: 2, Align: text.AlignRight, AlignHeader: text.AlignRight},
		{Number: 3, WidthMin: 6, WidthMax: 6},
	}
	if got := ColumnLayout(model); !reflect.DeepEqual(got, wantLayout) {
		t.Fatalf("column layout = %+v, want %+v", got, wantLayout)
	}
}

func TestRenderCellStyles(t *testing.T) {
	for _, test := range []struct {
		tone tblx.Tone
		want string
	}{{tblx.ToneDefault, "value"}, {tblx.ToneMuted, tblx.Grey("value")}, {tblx.ToneEmphasis, tblx.Bold("value")}, {tblx.ToneInfo, tblx.Cyan("value")}, {tblx.ToneSuccess, tblx.Green("value")}, {tblx.ToneWarning, tblx.Yellow("value")}, {tblx.ToneCritical, tblx.Red("value")}} {
		model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{tblx.Cell{Text: "value", Tone: test.tone}}}}
		if rendered := Render(model, Options{Color: true}); !strings.Contains(rendered, test.want) {
			t.Errorf("tone %q missing %q in %q", test.tone, test.want, rendered)
		}
	}
	model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{tblx.Cell{Text: "value", Bold: true, Underline: true}}}}
	rendered := Render(model, Options{Color: true})
	if !strings.Contains(rendered, tblx.ANSIBold) || !strings.Contains(rendered, tblx.ANSIUnderline) {
		t.Fatalf("bold/underline cell = %q", rendered)
	}
}

func TestDisplayRowPreservesNilRaggedAndTypedValues(t *testing.T) {
	if got := displayRow(nil); got != nil {
		t.Fatalf("nil row = %#v", got)
	}
	row := tblx.Row{nil, 42, tblx.Cell{Value: 12, Text: "shown", Bold: true, Underline: true, Tone: tblx.ToneWarning}}
	want := table.Row{nil, 42, tblx.Yellow(tblx.ANSIUnderline + tblx.Bold("shown") + tblx.ANSIReset)}
	if got := displayRow(row); !reflect.DeepEqual(got, want) {
		t.Errorf("display row = %#v, want %#v", got, want)
	}
	model := tblx.Table{Columns: tblx.TextColumns("A", "B", "C", "D"), Rows: []tblx.Row{row, {"\x1b[31mx\x1b[2J"}}}
	if got := Render(model, Options{}); strings.Contains(got, "\x1b[31m") || !strings.Contains(got, "x\x1b[2J") {
		t.Errorf("color-disabled render did not limit stripping to SGR: %q", got)
	}
}

func TestRenderToMatchesRenderAndSkipsEmpty(t *testing.T) {
	model := tblx.Table{Columns: tblx.TextColumns("A"), Rows: []tblx.Row{{"1"}}}
	var output bytes.Buffer
	RenderTo(&output, model, Options{Color: true})
	if output.String() != Render(model, Options{Color: true})+"\n" {
		t.Fatalf("RenderTo = %q", output.String())
	}
	output.Reset()
	RenderTo(&output, tblx.Table{}, Options{Color: true})
	if output.Len() != 0 {
		t.Fatalf("empty RenderTo = %q", output.String())
	}
}

type shortWriter struct{}

func (shortWriter) Write(data []byte) (int, error) { return len(data) - 1, nil }

func TestRenderToCheckedDetectsShortWriteAndSkipsEmpty(t *testing.T) {
	model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{"one"}}}
	if err := RenderToChecked(shortWriter{}, model, Options{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("render error = %v, want %v", err, io.ErrShortWrite)
	}
	if err := RenderToChecked(shortWriter{}, tblx.Table{}, Options{}); err != nil {
		t.Fatalf("empty render should not write: %v", err)
	}
}

func TestGoldenTableStyles(t *testing.T) {
	if text.FgHiBlack.Sprint("probe") == "probe" {
		text.EnableColors()
		t.Cleanup(text.DisableColors)
	}

	model := tblx.Table{Title: "Style sample", Columns: []tblx.Column{tblx.LeftColumn("Left"), tblx.RightColumn("Right"), tblx.FixedColumn("Fixed", 8)}, Rows: []tblx.Row{{"alpha", "1", "▇▇"}, {"beta", "22", "▃"}, tblx.SeparatorRow(), {"total", "23", ""}}, Footer: tblx.Row{"", "23", ""}}
	assertStyleGolden(t, "golden_style_opsctl.txt", Render(model, Options{Color: true}))
	model.CLI.Style = string(tblx.StyleRounded)
	assertStyleGolden(t, "golden_style_rounded.txt", Render(model, Options{Color: true}))
}

func assertStyleGolden(t *testing.T, name, actual string) {
	t.Helper()
	expected, err := os.ReadFile(filepath.Join("..", "testdata", name))
	if err != nil {
		t.Fatalf("read golden %s: %v", name, err)
	}
	if string(expected) != actual {
		t.Errorf("output does not match golden %s\n--- want ---\n%s\n--- got ---\n%s", name, expected, actual)
	}
}
