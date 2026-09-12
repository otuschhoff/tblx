package tabular

import (
	"fmt"
	"io"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

// Column describes one table column and its layout.
type Column struct {
	Key    string
	Header string
	Kind   Kind
	Align  Align
	Hidden bool
	CLI    CLIColumnHints
	GUI    GUIColumnHints
	Export ExportColumnHints
	Graph  *GraphHints
}

type Style string

const (
	StyleDefault Style = ""
	StyleRounded Style = "rounded"
)

type Spec struct {
	Style      Style
	Title      string
	Columns    []Column
	Rows       []table.Row
	Footer     table.Row
	RowPainter func(table.Row) text.Colors
}

type separatorMarker struct{}

func SeparatorRow() table.Row { return table.Row{separatorMarker{}} }
func IsSeparatorRow(row table.Row) bool {
	if len(row) != 1 {
		return false
	}
	_, ok := row[0].(separatorMarker)
	return ok
}
func TextColumn(header string) Column { return Column{Header: header} }
func TextColumns(headers ...string) []Column {
	columns := make([]Column, 0, len(headers))
	for _, header := range headers {
		columns = append(columns, TextColumn(header))
	}
	return columns
}
func TextColumnsFromRow(header table.Row) []Column {
	columns := make([]Column, 0, len(header))
	for _, cell := range header {
		columns = append(columns, TextColumn(fmt.Sprint(cell)))
	}
	return columns
}
func LeftColumn(header string) Column {
	return Column{Header: header, Align: AlignLeft, CLI: CLIColumnHints{AlignHeader: AlignLeft}}
}
func RightColumn(header string) Column {
	return Column{Header: header, Align: AlignRight, CLI: CLIColumnHints{AlignHeader: AlignRight}}
}
func RightAlignColumnNumbers(columns []Column, numbers ...int) []Column {
	for _, number := range numbers {
		if number >= 1 && number <= len(columns) {
			columns[number-1] = RightColumn(columns[number-1].Header)
		}
	}
	return columns
}
func FixedColumn(header string, width int) Column {
	return Column{Header: header, CLI: CLIColumnHints{WidthMin: width, WidthMax: width}}
}
func LeftFixedColumn(header string, width int) Column {
	return Column{Header: header, Align: AlignLeft, CLI: CLIColumnHints{AlignHeader: AlignLeft, WidthMin: width, WidthMax: width}}
}
func MaxWidthColumn(header string, width int) Column {
	return Column{Header: header, CLI: CLIColumnHints{WidthMax: width}}
}
func DefaultTableStyle() table.Style {
	style := table.StyleRounded
	style.Name = "RoundedContinuous"
	style.Options.SeparateRows = false
	style.Color.Border = text.Colors{text.FgHiBlack}
	style.Color.Separator = text.Colors{text.FgHiBlack}
	return style
}
func TableStyle(style Style) table.Style {
	if style == StyleRounded {
		return table.StyleRounded
	}
	return DefaultTableStyle()
}
func HeaderRow(columns []Column) table.Row           { return FromSpec(Spec{Columns: columns}).headerRow() }
func (spec Spec) ColumnLayout() []table.ColumnConfig { return FromSpec(spec).columnConfigs() }
func (spec Spec) Render() string                     { return FromSpec(spec).Render() }
func RenderTo(writer io.Writer, spec Spec) {
	if rendered := spec.Render(); rendered != "" {
		fmt.Fprintln(writer, rendered)
	}
}
