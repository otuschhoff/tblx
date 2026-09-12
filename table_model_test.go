package tabular

import (
	"github.com/jedib0t/go-pretty/v6/text"
	"reflect"
	"strings"
	"testing"
	"time"
)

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
func TestHiddenColumnsAreExcludedFromExports(t *testing.T) {
	model := Table{Columns: []Column{{Header: "VISIBLE"}, {Header: "SECRET", Hidden: true}}, Rows: []Row{{"shown", "hidden"}}, Footer: Row{"total", "secret total"}}
	data := model.ExportData()
	if !reflect.DeepEqual(data.Headers, []string{"VISIBLE"}) || !reflect.DeepEqual(data.Rows, [][]string{{"shown"}, {"total"}}) {
		t.Fatalf("export includes hidden column: %#v", data)
	}
}
func TestNumericKindUsesAutomaticRightAlignment(t *testing.T) {
	model := Table{Columns: []Column{{Header: "COUNT", Kind: KindNumber}}, Rows: []Row{{2}}}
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
