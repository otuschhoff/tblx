package cli

import (
	"io"
	"strings"
	"unicode"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/ansi"
)

type treeRenderer struct {
	output       strings.Builder
	prefix       []byte
	connector    string
	last         string
	continuation string
	color        bool
	hasLine      bool
}

// RenderTree returns a tree without a trailing newline. Roots are unindented;
// titles, labels, and notes are treated as single lines of untrusted text.
// Plain changes branch glyphs to ASCII, but does not transliterate labels.
func RenderTree(model tblx.Tree, options Options) string {
	renderer := treeRenderer{
		connector:    "\u251c\u2500 ",
		last:         "\u2514\u2500 ",
		continuation: "\u2502  ",
		color:        options.Color && !options.Plain,
	}
	if options.Plain {
		renderer.connector, renderer.last, renderer.continuation = "|- ", "`- ", "|  "
	}
	if model.Title != "" {
		renderer.line("", model.Title, false)
	}
	for _, root := range model.Roots {
		renderer.line("", root.Label, root.Muted)
		renderer.children(root.Children)
	}
	if model.Note != "" {
		renderer.line("", model.Note, false)
	}
	return renderer.output.String()
}

// RenderTreeTo writes a nonempty rendered tree and a newline, returning write errors.
func RenderTreeTo(writer io.Writer, model tblx.Tree, options Options) error {
	return writeRenderedLine(writer, RenderTree(model, options), "rendered tree")
}

func (renderer *treeRenderer) children(nodes []tblx.TreeNode) {
	base := len(renderer.prefix)
	for index, node := range nodes {
		branch, next := renderer.connector, renderer.continuation
		if index == len(nodes)-1 {
			branch, next = renderer.last, "   "
		}
		renderer.line(branch, node.Label, node.Muted)
		if len(node.Children) != 0 {
			renderer.prefix = append(renderer.prefix, next...)
			renderer.children(node.Children)
			renderer.prefix = renderer.prefix[:base]
		}
	}
}

func (renderer *treeRenderer) line(branch, label string, muted bool) {
	if renderer.hasLine {
		renderer.output.WriteByte('\n')
	}
	renderer.hasLine = true
	if renderer.color && branch != "" {
		renderer.output.WriteString(ansi.Grey)
	}
	renderer.output.Write(renderer.prefix)
	renderer.output.WriteString(branch)
	if renderer.color && branch != "" {
		renderer.output.WriteString(ansi.Reset)
	}
	label = terminalField(label)
	if renderer.color && muted && label != "" {
		label = tblx.Grey(label)
	}
	renderer.output.WriteString(label)
}

func terminalField(value string) string {
	return strings.Map(func(char rune) rune {
		switch char {
		case '\t', '\r', '\n', '\u0085', '\u2028', '\u2029':
			return ' '
		default:
			if unicode.IsControl(char) || unicode.Is(unicode.Bidi_Control, char) {
				return -1
			}
			return char
		}
	}, ansi.Strip(value))
}
