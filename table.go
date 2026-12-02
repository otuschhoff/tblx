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

// Style names a terminal layout. Its zero value selects the default layout.
type Style string

// Supported terminal layouts.
const (
	StyleDefault Style = ""
	StyleRounded Style = "rounded"
)

type separatorMarker struct{}

// SeparatorRow creates a terminal divider that is omitted from data exports.
func SeparatorRow() Row { return Row{separatorMarker{}} }

// IsSeparatorRow reports whether row contains the marker from SeparatorRow.
func IsSeparatorRow(row Row) bool {
	if len(row) != 1 {
		return false
	}
	_, ok := row[0].(separatorMarker)
	return ok
}

// TextColumn creates a column with a header and default layout.
func TextColumn(header string) Column { return Column{Header: header} }

// TextColumns creates a column for each header, in order.
func TextColumns(headers ...string) []Column {
	columns := make([]Column, 0, len(headers))
	for _, header := range headers {
		columns = append(columns, TextColumn(header))
	}
	return columns
}

// TextColumnsFromRow formats each row entry with fmt.Sprint to create column headers.
func TextColumnsFromRow(header Row) []Column {
	columns := make([]Column, 0, len(header))
	for _, cell := range header {
		columns = append(columns, TextColumn(fmt.Sprint(cell)))
	}
	return columns
}

// LeftColumn aligns the header and cells to the left.
func LeftColumn(header string) Column {
	return Column{Header: header, Align: AlignLeft, CLI: CLIColumnHints{AlignHeader: AlignLeft}}
}

// RightColumn aligns the header and cells to the right.
func RightColumn(header string) Column {
	return Column{Header: header, Align: AlignRight, CLI: CLIColumnHints{AlignHeader: AlignRight}}
}

// RightAlignColumnNumbers replaces selected columns in place with RightColumn values,
// keeping only their headers. Column numbers are one-based; out-of-range numbers are ignored.
func RightAlignColumnNumbers(columns []Column, numbers ...int) []Column {
	for _, number := range numbers {
		if number >= 1 && number <= len(columns) {
			columns[number-1] = RightColumn(columns[number-1].Header)
		}
	}
	return columns
}

// FixedColumn sets both terminal width bounds to width.
func FixedColumn(header string, width int) Column {
	return Column{Header: header, CLI: CLIColumnHints{WidthMin: width, WidthMax: width}}
}

// LeftFixedColumn is a FixedColumn with left-aligned headers and cells.
func LeftFixedColumn(header string, width int) Column {
	return Column{Header: header, Align: AlignLeft, CLI: CLIColumnHints{AlignHeader: AlignLeft, WidthMin: width, WidthMax: width}}
}

// MaxWidthColumn sets an upper terminal width bound without setting a lower bound.
func MaxWidthColumn(header string, width int) Column {
	return Column{Header: header, CLI: CLIColumnHints{WidthMax: width}}
}

// HeaderRow returns a new row of headers, or nil if there are no columns.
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
