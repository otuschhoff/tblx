package tabular

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGoldenTableStyles(t *testing.T) {
	model := Table{Title: "Style sample", Columns: []Column{LeftColumn("Left"), RightColumn("Right"), FixedColumn("Fixed", 8)}, Rows: []Row{{"alpha", "1", "▇▇"}, {"beta", "22", "▃"}, SeparatorRow(), {"total", "23", ""}}, Footer: Row{"", "23", ""}}
	assertStyleGolden(t, "golden_style_opsctl.txt", model.Render())
	model.CLI.Style = string(StyleRounded)
	assertStyleGolden(t, "golden_style_rounded.txt", model.Render())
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
