package cli

import (
	"github.com/otuschhoff/tabular"
	"strings"
	"testing"
)

func TestRenderCanStripColor(t *testing.T) {
	model := tabular.Table{Columns: tabular.TextColumns("VALUE"), Rows: []tabular.Row{{tabular.Cell{Text: "warn", Tone: tabular.ToneWarning}}}}
	if rendered := Render(model, Options{Color: false}); strings.Contains(rendered, "\033[") {
		t.Fatalf("color-disabled render contains ANSI: %q", rendered)
	}
	if rendered := Render(model, Options{Color: true}); !strings.Contains(rendered, "\033[") {
		t.Fatalf("color-enabled render lacks ANSI: %q", rendered)
	}
}
