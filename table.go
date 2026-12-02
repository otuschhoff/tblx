package tblx

import (
	"fmt"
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

type separatorMarker struct{}

func SeparatorRow() Row { return Row{separatorMarker{}} }
func IsSeparatorRow(row Row) bool {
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

func TextColumnsFromRow(header Row) []Column {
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

func HeaderRow(columns []Column) Row {
	if len(columns) == 0 {
		return nil
	}
	header := make(Row, len(columns))
	for index, column := range columns {
		header[index] = column.Header
	}
	return header
}
