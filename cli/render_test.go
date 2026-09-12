package cli

import (
	"github.com/otuschhoff/tblx"
	"strings"
	"testing"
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
