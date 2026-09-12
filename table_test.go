package tabular

import (
	"strings"
	"testing"
)

func TestRenderUsesDefaultStyleAndAlignment(t *testing.T) {
	t.Parallel()
	output := Table{Title: "Licenses", Columns: []Column{LeftColumn("Feature"), RightColumn("Count")}, Rows: []Row{{"alpha", "2"}}}.Render()
	for _, want := range []string{"Licenses", "FEATURE", "COUNT", "alpha", "2", "╭", "╯"} {
		if !strings.Contains(output, want) {
			t.Fatalf("rendered table does not contain %q:\n%s", want, output)
		}
	}
}
