package tabular

import (
	"fmt"
	"time"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

type Kind string

const (
	KindText     Kind = ""
	KindNumber   Kind = "number"
	KindBytes    Kind = "bytes"
	KindPercent  Kind = "percent"
	KindDuration Kind = "duration"
	KindDate     Kind = "date"
	KindStatus   Kind = "status"
	KindGraph    Kind = "graph"
)

type Align int

const (
	AlignAuto Align = iota
	AlignLeft
	AlignRight
	AlignCenter
)

type Tone string

const (
	ToneDefault  Tone = ""
	ToneMuted    Tone = "muted"
	ToneEmphasis Tone = "emphasis"
	ToneInfo     Tone = "info"
	ToneSuccess  Tone = "success"
	ToneWarning  Tone = "warning"
	ToneCritical Tone = "critical"
)

type GUIColumnHints struct {
	HiddenByDefault bool
	Filterable      *bool
	Sortable        *bool
}
type CLIColumnHints struct {
	AlignHeader Align
	WidthMin    int
	WidthMax    int
}
type ExportColumnHints struct {
	NumberFormat string
	DataBar      bool
	Width        float64
}
type GraphHints struct {
	Of       string
	Max      float64
	Warn     float64
	Critical float64
	Width    int
}
type Cell struct {
	Value     any
	Text      string
	Tone      Tone
	Bold      bool
	Underline bool
	Link      string
}

func (cell Cell) TextValue() string {
	if cell.Text != "" {
		return cell.Text
	}
	if cell.Value == nil {
		return ""
	}
	switch value := cell.Value.(type) {
	case time.Time:
		return value.Format("2006-01-02 15:04:05")
	case time.Duration:
		return value.String()
	default:
		return fmt.Sprint(value)
	}
}

type Row []any
type CLITableHints struct{ Style string }
type GUITableHints struct {
	PageSize    int
	IssueColumn string
}
type ExportTableHints struct {
	BaseName  string
	SheetName string
}
type Table struct {
	Title        string
	Columns      []Column
	Rows         []Row
	Footer       Row
	RowTone      func(Row) Tone
	CLI          CLITableHints
	GUI          GUITableHints
	Export       ExportTableHints
	rawRowColors func(Row) text.Colors
}

func FromSpec(spec Spec) Table {
	columns := append([]Column(nil), spec.Columns...)
	rows := make([]Row, len(spec.Rows))
	for index, row := range spec.Rows {
		rows[index] = Row(row)
	}
	model := Table{Title: spec.Title, Columns: columns, Rows: rows, Footer: Row(spec.Footer), CLI: CLITableHints{Style: string(spec.Style)}}
	if spec.RowPainter != nil {
		model.RowTone = func(row Row) Tone { return ToneFromColors(spec.RowPainter(table.Row(row))) }
		model.rawRowColors = func(row Row) text.Colors { return spec.RowPainter(table.Row(row)) }
	}
	return model
}
func (model Table) legacySpec() Spec {
	rows := make([]table.Row, len(model.Rows))
	for index, row := range model.Rows {
		rows[index] = table.Row(row)
	}
	return Spec{Style: Style(model.CLI.Style), Title: model.Title, Columns: append([]Column(nil), model.Columns...), Rows: rows, Footer: table.Row(model.Footer), RowPainter: model.rowPainter()}
}
func (model Table) headerRow() table.Row {
	if len(model.Columns) == 0 {
		return nil
	}
	header := make(table.Row, len(model.Columns))
	for index, column := range model.Columns {
		header[index] = column.Header
	}
	return header
}
func prettyAlign(align Align) text.Align {
	switch align {
	case AlignLeft:
		return text.AlignLeft
	case AlignRight:
		return text.AlignRight
	case AlignCenter:
		return text.AlignCenter
	default:
		return text.AlignDefault
	}
}
func effectiveAlign(column Column) Align {
	if column.Align != AlignAuto {
		return column.Align
	}
	switch column.Kind {
	case KindNumber, KindBytes, KindPercent, KindDuration:
		return AlignRight
	default:
		return AlignLeft
	}
}
func (model Table) columnConfigs() []table.ColumnConfig {
	var configs []table.ColumnConfig
	for index, column := range model.Columns {
		align := column.Align
		if align == AlignAuto && column.Kind != KindText {
			align = effectiveAlign(column)
		}
		if align == AlignAuto && column.CLI.AlignHeader == AlignAuto && column.CLI.WidthMin == 0 && column.CLI.WidthMax == 0 && !column.Hidden {
			continue
		}
		configs = append(configs, table.ColumnConfig{Number: index + 1, Align: prettyAlign(align), AlignHeader: prettyAlign(column.CLI.AlignHeader), WidthMin: column.CLI.WidthMin, WidthMax: column.CLI.WidthMax, Hidden: column.Hidden})
	}
	return configs
}
func (model Table) withoutHiddenColumns() Table {
	order := make([]int, 0, len(model.Columns))
	for index, column := range model.Columns {
		if !column.Hidden {
			order = append(order, index)
		}
	}
	if len(order) == len(model.Columns) {
		return model
	}
	return model.selectColumns(order)
}
func (model Table) displayRow(row Row) table.Row {
	if row == nil {
		return nil
	}
	values := make(table.Row, len(row))
	for index, value := range row {
		values[index] = displayCell(value)
	}
	return values
}
func isSeparatorRow(row Row) bool {
	if len(row) != 1 {
		return false
	}
	_, ok := row[0].(separatorMarker)
	return ok
}
func IsTableSeparatorRow(row Row) bool { return isSeparatorRow(row) }
func cellText(value any) string {
	if cell, ok := value.(Cell); ok {
		return cell.TextValue()
	}
	return fmt.Sprint(value)
}
func cellTone(value any) Tone {
	if cell, ok := value.(Cell); ok {
		return cell.Tone
	}
	return ToneDefault
}
func displayCell(value any) any {
	cell, ok := value.(Cell)
	if !ok {
		return value
	}
	textValue := cell.TextValue()
	if cell.Bold {
		textValue = Bold(textValue)
	}
	if cell.Underline {
		textValue = color(ANSIUnderline, textValue)
	}
	switch cell.Tone {
	case ToneMuted:
		return Grey(textValue)
	case ToneEmphasis:
		return Bold(textValue)
	case ToneInfo:
		return Cyan(textValue)
	case ToneSuccess:
		return Green(textValue)
	case ToneWarning:
		return Yellow(textValue)
	case ToneCritical:
		return Red(textValue)
	default:
		return textValue
	}
}
func (model Table) rowPainter() func(table.Row) text.Colors {
	if model.RowTone == nil && model.rawRowColors == nil {
		return nil
	}
	return func(row table.Row) text.Colors {
		values := make(Row, len(row))
		copy(values, row)
		if model.rawRowColors != nil {
			return model.rawRowColors(values)
		}
		return ToneColors(model.RowTone(values))
	}
}
func (model Table) Render() string {
	writer := table.NewWriter()
	writer.SetStyle(TableStyle(Style(model.CLI.Style)))
	if model.Title != "" {
		writer.SetTitle(model.Title)
	}
	if header := model.headerRow(); len(header) > 0 {
		writer.AppendHeader(header)
	}
	for _, row := range model.Rows {
		if isSeparatorRow(row) {
			writer.AppendSeparator()
			continue
		}
		writer.AppendRow(model.displayRow(row))
	}
	if len(model.Footer) > 0 {
		writer.AppendFooter(model.displayRow(model.Footer))
	}
	if configs := model.columnConfigs(); len(configs) > 0 {
		writer.SetColumnConfigs(configs)
	}
	if painter := model.rowPainter(); painter != nil {
		writer.SetRowPainter(painter)
	}
	return writer.Render()
}
