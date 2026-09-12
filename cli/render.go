package cli

import (
	"fmt"
	"io"

	"github.com/otuschhoff/tabular"
	"github.com/otuschhoff/tabular/ansi"
)

type Options struct {
	Style tabular.Style
	Color bool
}

func Render(model tabular.Table, options Options) string {
	if options.Style != tabular.StyleDefault {
		model.CLI.Style = string(options.Style)
	}
	rendered := model.Render()
	if !options.Color {
		return ansi.Strip(rendered)
	}
	return rendered
}
func RenderTo(writer io.Writer, model tabular.Table, options Options) {
	if rendered := Render(model, options); rendered != "" {
		fmt.Fprintln(writer, rendered)
	}
}
