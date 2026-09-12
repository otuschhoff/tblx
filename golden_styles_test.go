package tabular

import (
	"github.com/jedib0t/go-pretty/v6/table"
	"os"
	"path/filepath"
	"testing"
)

func TestGoldenTableStyles(t *testing.T) {
	spec := Spec{Title: "Style sample", Columns: []Column{LeftColumn("Left"), RightColumn("Right"), FixedColumn("Fixed", 8)}, Rows: []table.Row{{"alpha", "1", "▇▇"}, {"beta", "22", "▃"}, SeparatorRow(), {"total", "23", ""}}, Footer: table.Row{"", "23", ""}}
	assertStyleGolden(t, "golden_style_opsctl.txt", spec.Render())
	spec.Style = StyleRounded
	assertStyleGolden(t, "golden_style_rounded.txt", spec.Render())
}
func assertStyleGolden(t *testing.T, name, actual string) {
	t.Helper()
	expected, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read golden %s: %v", name, err)
	}
	if string(expected) != actual {
		t.Errorf("output does not match golden %s\n--- want ---\n%s\n--- got ---\n%s", name, expected, actual)
	}
}
