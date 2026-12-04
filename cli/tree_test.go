package cli

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/otuschhoff/tblx"
)

func TestRenderTreeBranchesAndColor(t *testing.T) {
	model := tblx.Tree{Title: "100%", Roots: []tblx.TreeNode{{Label: "root", Children: []tblx.TreeNode{
		{Label: "reference", Muted: true, Children: []tblx.TreeNode{{Label: "first"}, {Label: "second"}}},
		{Label: "last", Children: []tblx.TreeNode{{Label: "leaf"}}},
	}}, {Label: "other root"}}, Note: "done"}
	want := "100%\nroot\n\u251c\u2500 reference\n\u2502  \u251c\u2500 first\n\u2502  \u2514\u2500 second\n\u2514\u2500 last\n   \u2514\u2500 leaf\nother root\ndone"
	if got := RenderTree(model, Options{}); got != want {
		t.Fatalf("Unicode tree = %q, want %q", got, want)
	}
	colored := RenderTree(model, Options{Color: true})
	if tblx.StripANSI(colored) != want || !strings.Contains(colored, tblx.Grey("\u251c\u2500 ")+tblx.Grey("reference")) ||
		!strings.Contains(colored, tblx.Grey("\u2502  \u251c\u2500 ")+"first") {
		t.Errorf("colored tree = %q", colored)
	}
	wantPlain := "100%\nroot\n|- reference\n|  |- first\n|  `- second\n`- last\n   `- leaf\nother root\ndone"
	if got := RenderTree(model, Options{Plain: true, Color: true}); got != wantPlain {
		t.Errorf("ASCII tree = %q, want %q", got, wantPlain)
	}
}

func TestRenderTreeSanitizesUntrustedText(t *testing.T) {
	model := tblx.Tree{Title: "unsafe\rtitle", Roots: []tblx.TreeNode{{Label: "\x1b[31mred\x1b[0m\n\tlabel\x1b[2J\a\u202e"}}, Note: "end\u2028note"}
	want := "unsafe title\nred  label[2J\nend note"
	if got := RenderTree(model, Options{Color: true}); got != want {
		t.Errorf("sanitized tree = %q, want %q", got, want)
	}
}

func TestRenderTreeTo(t *testing.T) {
	model := tblx.Tree{Roots: []tblx.TreeNode{{Label: "root"}}}
	var output bytes.Buffer
	if err := RenderTreeTo(&output, model, Options{}); err != nil || output.String() != "root\n" {
		t.Fatalf("RenderTreeTo = %q, %v", output.String(), err)
	}
	if err := RenderTreeTo(shortWriter{}, model, Options{}); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("short tree write error = %v", err)
	}
	if err := RenderTreeTo(shortWriter{}, tblx.Tree{}, Options{}); err != nil {
		t.Errorf("empty tree write error = %v", err)
	}
}
