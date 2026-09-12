package cli

import (
	"fmt"
	"io"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/ansi"
)

type Options struct {
	Style tblx.Style
	Color bool
}

func Render(model tblx.Table, options Options) string {
	if options.Style != tblx.StyleDefault {
		model.CLI.Style = string(options.Style)
	}
	rendered := model.Render()
	if !options.Color {
		return ansi.Strip(rendered)
	}
	return rendered
}
func RenderTo(writer io.Writer, model tblx.Table, options Options) {
	if rendered := Render(model, options); rendered != "" {
		fmt.Fprintln(writer, rendered)
	}
}
