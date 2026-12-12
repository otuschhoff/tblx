// Package cli renders renderer-neutral tables and trees for terminal output.
package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/ansi"
	"github.com/otuschhoff/tblx/internal/sgr"
	"github.com/otuschhoff/tblx/internal/tabledata"
)

// Options controls terminal style and color. The zero value uses the model's
// style and strips SGR styling, including pre-styled cell text, using ansi.Pattern.
// Bordered tables do not sanitize other terminal controls in caller-supplied text.
type Options struct {
	Style tblx.Style
	Color bool
	// Plain emits borderless tab-separated tables or ASCII tree branches, without color.
	Plain bool
}

// DefaultTableStyle returns tblx's rounded layout without dividers between data rows.
func DefaultTableStyle() table.Style {
	style := TableStyle(tblx.StyleRounded)
	style.Name = "RoundedContinuous"
	style.Options.SeparateRows = false
	return style
}

// TableStyle maps a tblx style to go-pretty, falling back to DefaultTableStyle.
func TableStyle(style tblx.Style) table.Style {
	if style == tblx.StyleRounded {
		rounded := table.StyleRounded
		rounded.Color.Border = text.Colors{text.FgHiBlack}
		rounded.Color.Separator = rounded.Color.Border
		return rounded
	}
	return DefaultTableStyle()
}

// ColumnLayout translates non-default alignment, visibility, and width hints to go-pretty.
func ColumnLayout(model tblx.Table) []table.ColumnConfig {
	var configs []table.ColumnConfig
	for index, column := range model.Columns {
		align := column.Align
		if align == tblx.AlignAuto && column.Kind != tblx.KindText {
			align = tabledata.EffectiveAlign(column)
		}
		if align == tblx.AlignAuto && column.CLI.AlignHeader == tblx.AlignAuto &&
			column.CLI.WidthMin == 0 && column.CLI.WidthMax == 0 &&
			!column.CLI.SoftWrap && !column.Hidden {
			continue
		}
		cfg := table.ColumnConfig{
			Number:      index + 1,
			Align:       prettyAlign(align),
			AlignHeader: prettyAlign(column.CLI.AlignHeader),
			WidthMin:    column.CLI.WidthMin,
			WidthMax:    column.CLI.WidthMax,
			Hidden:      column.Hidden,
		}
		if column.CLI.SoftWrap {
			cfg.WidthMaxEnforcer = text.WrapSoft
		}
		configs = append(configs, cfg)
	}
	return configs
}

// Render returns the terminal representation without writing it.
func Render(model tblx.Table, options Options) string {
	if options.Plain {
		return renderPlainTable(model)
	}
	style := tblx.Style(model.CLI.Style)
	if options.Style != tblx.StyleDefault {
		style = options.Style
	}
	writer := table.NewWriter()
	tableStyle := TableStyle(style)
	if !options.Color && ansi.Pattern != nil && ansi.Pattern.String() == sgr.Pattern {
		tableStyle.Color = table.ColorOptions{}
	}
	if model.Title != "" {
		tableStyle.Size.WidthMin = max(tableStyle.Size.WidthMin, titleWidth(model.Title, tableStyle))
		writer.SetTitle("%s", model.Title)
	}
	writer.SetStyle(tableStyle)
	if len(model.Columns) > 0 && !model.CLI.HideHeader {
		writer.AppendHeader(table.Row(tblx.HeaderRow(model.Columns)))
	}
	for _, row := range model.Rows {
		if tblx.IsSeparatorRow(row) {
			writer.AppendSeparator()
			continue
		}
		writer.AppendRow(displayRow(row))
	}
	if len(model.Footer) > 0 {
		writer.AppendFooter(displayRow(model.Footer))
	}
	if configs := ColumnLayout(model); len(configs) > 0 {
		writer.SetColumnConfigs(configs)
	}
	if model.RowTone != nil {
		writer.SetRowPainter(func(row table.Row) text.Colors {
			values := make(tblx.Row, len(row))
			copy(values, row)
			return toneColors(model.RowTone(values))
		})
	}
	rendered := writer.Render()
	if rendered == "" {
		rendered = model.Title
	}
	if !options.Color {
		return ansi.Strip(rendered)
	}
	return rendered
}

func titleWidth(title string, style table.Style) int {
	width := 0
	for line := range strings.SplitSeq(title, "\n") {
		width = max(width, text.StringWidthWithoutEscSequences(line))
	}
	width += text.StringWidthWithoutEscSequences(style.Box.PaddingLeft + style.Box.PaddingRight)
	if style.Options.DrawBorder {
		width += text.StringWidthWithoutEscSequences(style.Box.Left + style.Box.Right)
	}
	return width
}

// RenderTo writes the rendered table and discards write errors for compatibility.
func RenderTo(writer io.Writer, model tblx.Table, options Options) {
	_ = RenderToChecked(writer, model, options)
}

// RenderToChecked writes a nonempty rendered table and a newline, returning write errors.
func RenderToChecked(writer io.Writer, model tblx.Table, options Options) error {
	rendered := Render(model, options)
	if rendered == "" {
		return nil
	}
	written, err := fmt.Fprintln(writer, rendered)
	if err != nil {
		return fmt.Errorf("write rendered table: %w", err)
	}
	if written != len(rendered)+1 {
		return io.ErrShortWrite
	}
	return nil
}

func prettyAlign(align tblx.Align) text.Align {
	switch align {
	case tblx.AlignLeft:
		return text.AlignLeft
	case tblx.AlignRight:
		return text.AlignRight
	case tblx.AlignCenter:
		return text.AlignCenter
	default:
		return text.AlignDefault
	}
}

func displayRow(row tblx.Row) table.Row {
	if row == nil {
		return nil
	}
	values := make(table.Row, len(row))
	for index, value := range row {
		values[index] = displayCell(value)
	}
	return values
}

func displayCell(value any) any {
	cell, ok := value.(tblx.Cell)
	if !ok {
		return value
	}
	return tabledata.StyledCell(cell, cell.TextValue())
}

func toneColors(tone tblx.Tone) text.Colors {
	switch tone {
	case tblx.ToneMuted:
		return text.Colors{text.FgHiBlack}
	case tblx.ToneEmphasis:
		return text.Colors{text.Bold, text.Underline, text.FgHiWhite}
	case tblx.ToneInfo:
		return text.Colors{text.FgCyan}
	case tblx.ToneSuccess:
		return text.Colors{text.FgGreen}
	case tblx.ToneWarning:
		return text.Colors{text.FgYellow}
	case tblx.ToneCritical:
		return text.Colors{text.FgRed}
	default:
		return nil
	}
}
