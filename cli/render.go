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

// Options controls terminal style, color, and control-character sanitization.
// The zero value uses the model's style and strips SGR styling, including
// pre-styled cell text, using ansi.Pattern. Bordered tables preserve other
// terminal controls in caller-supplied text unless Sanitize is true.
type Options struct {
	Style tblx.Style
	Color bool
	// Plain emits borderless tab-separated tables or ASCII tree branches, without color.
	Plain bool
	// Sanitize removes non-SGR escape sequences, C0/C1 control characters,
	// and Unicode Bidi controls from bordered table titles, headers, cells, and footers.
	Sanitize bool
}

var (
	mutedColors    = text.Colors{text.FgHiBlack}
	emphasisColors = text.Colors{text.Bold, text.Underline, text.FgHiWhite}
	infoColors     = text.Colors{text.FgCyan}
	successColors  = text.Colors{text.FgGreen}
	warningColors  = text.Colors{text.FgYellow}
	criticalColors = text.Colors{text.FgRed}
)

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
		rounded.Color.Border = mutedColors
		rounded.Color.Separator = mutedColors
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
	title := model.Title
	if options.Sanitize && title != "" {
		title = ansi.Sanitize(title)
	}
	writer := table.NewWriter()
	writer.SetStyle(configuredTableStyle(model, options, title))
	if title != "" {
		writer.SetTitle("%s", title)
	}
	appendTableContent(writer, model, options.Sanitize)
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
		rendered = title
	}
	if !options.Color {
		return ansi.Strip(rendered)
	}
	return rendered
}

func configuredTableStyle(model tblx.Table, options Options, title string) table.Style {
	style := tblx.Style(model.CLI.Style)
	if options.Style != tblx.StyleDefault {
		style = options.Style
	}
	tableStyle := TableStyle(style)
	if !options.Color && sgr.IsDefaultPattern(ansi.Pattern) {
		tableStyle.Color = table.ColorOptions{}
	}
	if title != "" {
		tableStyle.Size.WidthMin = max(tableStyle.Size.WidthMin, titleWidth(title, tableStyle))
	}
	return tableStyle
}

func appendTableContent(writer table.Writer, model tblx.Table, sanitize bool) {
	if len(model.Columns) > 0 && !model.CLI.HideHeader {
		writer.AppendHeader(headerRow(model.Columns, sanitize))
	}
	for _, row := range model.Rows {
		if tblx.IsSeparatorRow(row) {
			writer.AppendSeparator()
			continue
		}
		writer.AppendRow(displayRowWithOptions(row, sanitize))
	}
	if len(model.Footer) > 0 {
		writer.AppendFooter(displayRowWithOptions(model.Footer, sanitize))
	}
}

func headerRow(columns []tblx.Column, sanitize bool) table.Row {
	if !sanitize {
		return table.Row(tblx.HeaderRow(columns))
	}
	header := make(table.Row, len(columns))
	for index, column := range columns {
		header[index] = ansi.Sanitize(column.Header)
	}
	return header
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
	return writeRenderedLine(writer, Render(model, options), "rendered table")
}

func writeRenderedLine(writer io.Writer, rendered, label string) error {
	if rendered == "" {
		return nil
	}
	written, err := io.WriteString(writer, rendered)
	if err != nil {
		return fmt.Errorf("write %s: %w", label, err)
	}
	if written != len(rendered) {
		return io.ErrShortWrite
	}
	newlineWritten, err := io.WriteString(writer, "\n")
	if err != nil {
		return fmt.Errorf("write %s: %w", label, err)
	}
	if newlineWritten != 1 {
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
	return displayRowWithOptions(row, false)
}

func displayRowWithOptions(row tblx.Row, sanitize bool) table.Row {
	if row == nil {
		return nil
	}
	values := make(table.Row, len(row))
	for index, value := range row {
		values[index] = displayCell(value, sanitize)
	}
	return values
}

func displayCell(value any, sanitize bool) any {
	if cell, ok := value.(tblx.Cell); ok {
		if sanitize {
			cell = sanitizeCell(cell)
		}
		return tabledata.StyledCell(cell, cell.TextValue())
	}
	if !sanitize || value == nil {
		return value
	}
	if textValue, ok := value.(string); ok {
		return ansi.Sanitize(textValue)
	}
	return ansi.Sanitize(tabledata.Text(value))
}

func sanitizeCell(cell tblx.Cell) tblx.Cell {
	if cell.Text != "" {
		cell.Text = ansi.Sanitize(cell.Text)
		return cell
	}
	if len(cell.Spans) > 0 {
		spans := make([]tblx.Span, len(cell.Spans))
		for index, span := range cell.Spans {
			span.Text = ansi.Sanitize(span.Text)
			spans[index] = span
		}
		cell.Spans = spans
		return cell
	}
	if cell.Value != nil {
		cell.Text = ansi.Sanitize(cell.TextValue())
		cell.Value = nil
	}
	return cell
}

func toneColors(tone tblx.Tone) text.Colors {
	switch tone {
	case tblx.ToneMuted:
		return mutedColors
	case tblx.ToneEmphasis:
		return emphasisColors
	case tblx.ToneInfo:
		return infoColors
	case tblx.ToneSuccess:
		return successColors
	case tblx.ToneWarning:
		return warningColors
	case tblx.ToneCritical:
		return criticalColors
	default:
		return nil
	}
}
