package tblx_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jedib0t/go-pretty/v6/text"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/cli"
)

func TestGoldenTableStyles(t *testing.T) {
	if text.FgHiBlack.Sprint("probe") == "probe" {
		text.EnableColors()
		t.Cleanup(text.DisableColors)
	}

	model := tblx.Table{Title: "Style sample", Columns: []tblx.Column{tblx.LeftColumn("Left"), tblx.RightColumn("Right"), tblx.FixedColumn("Fixed", 8)}, Rows: []tblx.Row{{"alpha", "1", "▇▇"}, {"beta", "22", "▃"}, tblx.SeparatorRow(), {"total", "23", ""}}, Footer: tblx.Row{"", "23", ""}}
	assertStyleGolden(t, "golden_style_opsctl.txt", cli.Render(model, cli.Options{Color: true}))
	model.CLI.Style = string(tblx.StyleRounded)
	assertStyleGolden(t, "golden_style_rounded.txt", cli.Render(model, cli.Options{Color: true}))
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
