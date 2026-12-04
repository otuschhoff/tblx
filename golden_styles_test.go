package tblx_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jedib0t/go-pretty/v6/text"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/cli"
	"github.com/otuschhoff/tblx/export"
	"github.com/otuschhoff/tblx/guimodel"
)

func TestHideHeaderOnlyAffectsCLI(t *testing.T) {
	model := tblx.Table{
		Columns: tblx.TextColumns("NAME"),
		Rows:    []tblx.Row{{"value"}},
	}
	withHeader := export.DataFor(model)
	withGUIHeader := guimodel.PayloadFor(model)
	model.CLI.HideHeader = true
	if got := export.DataFor(model); len(got.Columns) != 1 || got.Columns[0].Header != withHeader.Columns[0].Header {
		t.Fatalf("HideHeader changed export columns: %+v", got.Columns)
	}
	if got := guimodel.PayloadFor(model); len(got.Columns) != 1 || got.Columns[0].Header != withGUIHeader.Columns[0].Header {
		t.Fatalf("HideHeader changed GUI columns: %+v", got.Columns)
	}
}

func TestGoldenTableStyles(t *testing.T) {
	if text.FgHiBlack.Sprint("probe") == "probe" {
		text.EnableColors()
		t.Cleanup(text.DisableColors)
	}

	model := tblx.Table{Title: "Style sample", Columns: []tblx.Column{tblx.LeftColumn("Left"), tblx.RightColumn("Right"), tblx.FixedColumn("Fixed", 8)}, Rows: []tblx.Row{{"alpha", "1", "▇▇"}, {"beta", "22", "▃"}, tblx.SeparatorRow(), {"total", "23", ""}}, Footer: tblx.Row{"", "23", ""}}
	assertStyleGolden(t, "golden_style_opsctl.txt", cli.Render(model, cli.Options{Color: true}))
	model.CLI.Style = string(tblx.StyleRounded)
	assertStyleGolden(t, "golden_style_rounded.txt", cli.Render(model, cli.Options{}))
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
