package cli

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/ansi"
)

type treeRenderer struct {
	output       strings.Builder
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
		renderer.line(nil, "", model.Title, false)
	}
	for _, root := range model.Roots {
		renderer.line(nil, "", root.Label, root.Muted)
		renderer.children(nil, root.Children)
	}
	if model.Note != "" {
		renderer.line(nil, "", model.Note, false)
	}
	return renderer.output.String()
}

// RenderTreeTo writes a nonempty rendered tree and a newline, returning write errors.
func RenderTreeTo(writer io.Writer, model tblx.Tree, options Options) error {
	rendered := RenderTree(model, options)
	if rendered == "" {
		return nil
	}
	written, err := fmt.Fprintln(writer, rendered)
	if err != nil {
		return fmt.Errorf("write rendered tree: %w", err)
	}
	if written != len(rendered)+1 {
		return io.ErrShortWrite
	}
	return nil
}

func (renderer *treeRenderer) children(prefix []byte, nodes []tblx.TreeNode) {
	for index, node := range nodes {
		branch, next := renderer.connector, renderer.continuation
		if index == len(nodes)-1 {
			branch, next = renderer.last, "   "
		}
		renderer.line(prefix, branch, node.Label, node.Muted)
		if len(node.Children) != 0 {
			renderer.children(append(prefix, next...), node.Children)
		}
	}
}

func (renderer *treeRenderer) line(prefix []byte, branch, label string, muted bool) {
	if renderer.hasLine {
		renderer.output.WriteByte('\n')
	}
	renderer.hasLine = true
	if renderer.color && branch != "" {
		renderer.output.WriteString(ansi.Grey)
	}
	renderer.output.Write(prefix)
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
