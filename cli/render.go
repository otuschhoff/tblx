package cli

import (
	"fmt"
	"io"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/ansi"
)

type Options struct {
	Style tblx.Style
	Color bool
}

func DefaultTableStyle() table.Style {
	style := table.StyleRounded
	style.Name = "RoundedContinuous"
	style.Options.SeparateRows = false
	style.Color.Border = text.Colors{text.FgHiBlack}
	style.Color.Separator = text.Colors{text.FgHiBlack}
	return style
}

func TableStyle(style tblx.Style) table.Style {
	if style == tblx.StyleRounded {
		return table.StyleRounded
	}
	return DefaultTableStyle()
}

func ColumnLayout(model tblx.Table) []table.ColumnConfig {
	var configs []table.ColumnConfig
	for index, column := range model.Columns {
		align := column.Align
		if align == tblx.AlignAuto && column.Kind != tblx.KindText {
			align = effectiveAlign(column)
		}
		if align == tblx.AlignAuto && column.CLI.AlignHeader == tblx.AlignAuto && column.CLI.WidthMin == 0 && column.CLI.WidthMax == 0 && !column.Hidden {
			continue
		}
		configs = append(configs, table.ColumnConfig{
			Number:      index + 1,
			Align:       prettyAlign(align),
			AlignHeader: prettyAlign(column.CLI.AlignHeader),
			WidthMin:    column.CLI.WidthMin,
			WidthMax:    column.CLI.WidthMax,
			Hidden:      column.Hidden,
		})
	}
	return configs
}

func Render(model tblx.Table, options Options) string {
	style := tblx.Style(model.CLI.Style)
	if options.Style != tblx.StyleDefault {
		style = options.Style
	}
	writer := table.NewWriter()
	writer.SetStyle(TableStyle(style))
	if model.Title != "" {
		writer.SetTitle(model.Title)
	}
	if len(model.Columns) > 0 {
		header := make(table.Row, len(model.Columns))
		for index, column := range model.Columns {
			header[index] = column.Header
		}
		writer.AppendHeader(header)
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
	if !options.Color {
		return ansi.Strip(rendered)
	}
	return rendered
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

func effectiveAlign(column tblx.Column) tblx.Align {
	if column.Align != tblx.AlignAuto {
		return column.Align
	}
	switch column.Kind {
	case tblx.KindNumber, tblx.KindBytes, tblx.KindPercent, tblx.KindDuration:
		return tblx.AlignRight
	default:
		return tblx.AlignLeft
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
	textValue := cell.TextValue()
	if cell.Bold {
		textValue = tblx.Bold(textValue)
	}
	if cell.Underline {
		textValue = tblx.ANSIUnderline + textValue + tblx.ANSIReset
	}
	switch cell.Tone {
	case tblx.ToneMuted:
		return tblx.Grey(textValue)
	case tblx.ToneEmphasis:
		return tblx.Bold(textValue)
	case tblx.ToneInfo:
		return tblx.Cyan(textValue)
	case tblx.ToneSuccess:
		return tblx.Green(textValue)
	case tblx.ToneWarning:
		return tblx.Yellow(textValue)
	case tblx.ToneCritical:
		return tblx.Red(textValue)
	default:
		return textValue
	}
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
