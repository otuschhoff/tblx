package tabular

import (
	"bytes"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"reflect"
	"strings"
	"testing"
)

func TestRenderPreservesSharedLayoutMechanics(t *testing.T) {
	rows := []Row{{"a", "10", MetricGraphCell(5, 10, 6)}, SeparatorRow(), {"TOTAL", "10", ""}}
	model := Table{Title: "Report\nscope=all", Columns: []Column{LeftColumn("NAME"), RightColumn("COUNT"), FixedColumn("GRAPH", 6)}, Rows: rows, Footer: Row{"FOOTER", "10", ""}}
	rendered := model.Render()
	for _, want := range []string{"Report", "scope=all", "NAME", "COUNT", "TOTAL", "FOOTER", "╭", "├", "╰"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered table missing %q:\n%s", want, rendered)
		}
	}
	if got := model.ColumnLayout(); !reflect.DeepEqual(got, []table.ColumnConfig{{Number: 1, Align: text.AlignLeft, AlignHeader: text.AlignLeft}, {Number: 2, Align: text.AlignRight, AlignHeader: text.AlignRight}, {Number: 3, WidthMin: 6, WidthMax: 6}}) {
		t.Fatalf("column layout = %+v", got)
	}
}
func TestRenderToMatchesRenderAndSkipsEmpty(t *testing.T) {
	model := Table{Columns: TextColumns("A"), Rows: []Row{{"1"}}}
	var output bytes.Buffer
	RenderTo(&output, model)
	if output.String() != model.Render()+"\n" {
		t.Fatalf("RenderTo = %q", output.String())
	}
	output.Reset()
	RenderTo(&output, Table{})
	if output.Len() != 0 {
		t.Fatalf("empty RenderTo = %q", output.String())
	}
}
func TestColumnConstructorsAndStyles(t *testing.T) {
	columns := RightAlignColumnNumbers(TextColumns("A", "B", "C"), 2, 9)
	if columns[1].Align != AlignRight || columns[0].Align != AlignAuto {
		t.Fatalf("columns = %+v", columns)
	}
	if HeaderRow(nil) != nil {
		t.Fatal("empty HeaderRow must be nil")
	}
	if TableStyle(StyleDefault).Name != DefaultTableStyle().Name {
		t.Fatal("default style mismatch")
	}
	if TableStyle(StyleRounded).Name != table.StyleRounded.Name {
		t.Fatal("rounded style mismatch")
	}
}
