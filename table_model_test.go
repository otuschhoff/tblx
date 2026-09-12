package tabular

import (
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestFromSpecCopiesDeclarativeColumnHints(t *testing.T) {
	spec := Spec{Columns: []Column{TextColumn("NAME"), {Header: "GRAPH", Hidden: true, CLI: CLIColumnHints{WidthMin: 6, WidthMax: 6}}}}
	model := FromSpec(spec)
	if model.Columns[1].CLI.WidthMin != 6 || model.Columns[1].CLI.WidthMax != 6 || !model.Columns[1].Hidden {
		t.Fatalf("column hints = %#v", model.Columns[1])
	}
}
func TestFromSpecPreservesLegacyTable(t *testing.T) {
	spec := Spec{Style: StyleRounded, Title: "Legacy", Columns: []Column{RightColumn("COUNT")}, Rows: []table.Row{{"2"}, SeparatorRow(), {"TOTAL"}}, Footer: table.Row{"2"}, RowPainter: func(table.Row) text.Colors { return text.Colors{text.FgMagenta} }}
	model := FromSpec(spec)
	if model.Title != spec.Title || model.CLI.Style != string(spec.Style) || !reflect.DeepEqual(model.Columns, spec.Columns) {
		t.Fatalf("model metadata = %#v", model)
	}
	if len(model.Rows) != len(spec.Rows) || !isSeparatorRow(model.Rows[1]) || !reflect.DeepEqual(model.Footer, Row(spec.Footer)) {
		t.Fatalf("model rows/footer = %#v / %#v", model.Rows, model.Footer)
	}
	if colors := model.rowPainter()(table.Row{"2"}); !reflect.DeepEqual(colors, text.Colors{text.FgMagenta}) {
		t.Fatalf("raw row colors = %#v", colors)
	}
}
func TestToneColorsRoundTrip(t *testing.T) {
	tests := []struct {
		tone  Tone
		color text.Color
	}{{ToneMuted, text.FgHiBlack}, {ToneInfo, text.FgCyan}, {ToneSuccess, text.FgGreen}, {ToneWarning, text.FgYellow}, {ToneCritical, text.FgRed}}
	for _, test := range tests {
		if got := ToneFromColors(ToneColors(test.tone)); got != test.tone {
			t.Errorf("ToneFromColors(ToneColors(%q)) = %q", test.tone, got)
		}
	}
	if got := ToneFromColors(ToneColors(ToneEmphasis)); got != ToneEmphasis {
		t.Errorf("emphasis round-trip = %q", got)
	}
}
func TestTableCellTonesRenderWithLegacyANSI(t *testing.T) {
	tests := []struct {
		tone Tone
		want string
	}{{ToneDefault, "value"}, {ToneMuted, Grey("value")}, {ToneEmphasis, Bold("value")}, {ToneInfo, Cyan("value")}, {ToneSuccess, Green("value")}, {ToneWarning, Yellow("value")}, {ToneCritical, Red("value")}}
	for _, test := range tests {
		model := Table{Columns: TextColumns("VALUE"), Rows: []Row{{Cell{Text: "value", Tone: test.tone}}}}
		if rendered := model.Render(); !strings.Contains(rendered, test.want) {
			t.Errorf("tone %q missing %q in %q", test.tone, test.want, rendered)
		}
	}
}
func TestCellValueSupportsDisplayExportAndSort(t *testing.T) {
	model := Table{Columns: []Column{{Header: "WHEN", Kind: KindDate}}, Rows: []Row{{Cell{Value: time.Date(2026, 9, 12, 8, 30, 0, 0, time.UTC), Text: "later"}}, {Cell{Value: time.Date(2026, 9, 11, 8, 30, 0, 0, time.UTC), Text: "earlier"}}}}
	data := model.ExportData()
	if data.Rows[0][0] != "later" {
		t.Fatalf("exported display text = %q", data.Rows[0][0])
	}
	viewed, err := model.ApplyView(ViewOptions{Sort: []string{"when:asc"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := viewed.Rows[0][0].(Cell).Text; got != "earlier" {
		t.Fatalf("typed sort first row = %q", got)
	}
}
func TestGUIPayloadCarriesExplicitCellTones(t *testing.T) {
	payload := (Table{Columns: []Column{{Header: "VALUE", Kind: KindNumber}}, Rows: []Row{{Cell{Text: "5", Tone: ToneWarning}}}}).GUIPayload()
	if len(payload.CellTones) != 1 || payload.CellTones[0][0] != ToneWarning {
		t.Fatalf("cell tones = %#v", payload.CellTones)
	}
}
func TestHiddenColumnsAreExcludedFromExportsAndGUI(t *testing.T) {
	model := Table{Columns: []Column{{Header: "VISIBLE"}, {Header: "SECRET", Hidden: true}}, Rows: []Row{{"shown", "hidden"}}, Footer: Row{"total", "secret total"}}
	data := model.ExportData()
	if !reflect.DeepEqual(data.Headers, []string{"VISIBLE"}) || !reflect.DeepEqual(data.Rows, [][]string{{"shown"}, {"total"}}) {
		t.Fatalf("export includes hidden column: %#v", data)
	}
	payload := model.GUIPayload()
	if len(payload.Headers) != 1 || !reflect.DeepEqual(payload.Rows, [][]string{{"shown"}}) || !reflect.DeepEqual(payload.Footer, []string{"total"}) {
		t.Fatalf("GUI includes hidden column: %#v", payload)
	}
}
func TestDeclaredKindDisablesInference(t *testing.T) {
	model := Table{Columns: []Column{{Header: "DATE", Kind: KindDate}}, Rows: []Row{{"2026-09-12"}}}
	if got := model.GUIPayload().Headers[0].Type; got != string(KindDate) {
		t.Fatalf("declared kind = %q", got)
	}
}
func TestNumericKindUsesAutomaticRightAlignment(t *testing.T) {
	model := Table{Columns: []Column{{Header: "COUNT", Kind: KindNumber}}, Rows: []Row{{2}}}
	if got := model.GUIPayload().Headers[0].Align; got != "right" {
		t.Fatalf("numeric automatic alignment = %q", got)
	}
	configs := model.columnConfigs()
	if len(configs) != 1 || configs[0].Align != text.AlignRight {
		t.Fatalf("numeric CLI alignment = %#v", configs)
	}
}
func TestCellBoldAndUnderlineRenderWithLegacyANSI(t *testing.T) {
	rendered := (Table{Columns: TextColumns("VALUE"), Rows: []Row{{Cell{Text: "value", Bold: true, Underline: true}}}}).Render()
	if !strings.Contains(rendered, ANSIBold) || !strings.Contains(rendered, ANSIUnderline) {
		t.Fatalf("bold/underline cell = %q", rendered)
	}
}
