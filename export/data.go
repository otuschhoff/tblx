package export

import (
	"strings"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/tabledata"
)

func firstTitleLine(title string) string {
	line, _, _ := strings.Cut(title, "\n")
	return line
}

// Data holds the export projection with plain Rows and styled RawRows.
type Data struct {
	Title   string
	Headers []string
	Keys    []string
	Rows    [][]string
	RawRows [][]string
	Columns []tblx.Column
}

// Keys derives unique keys from headers in order, using numbered fallbacks and suffixes.
func Keys(headers []string) []string { return tabledata.Keys(headers, nil) }

// DataFor converts visible cells to display strings, skips separators, and appends
// the footer if present. It allocates new slices but shares referenced column hints.
func DataFor(model tblx.Table) Data {
	return dataFor(model, true)
}

func dataFor(model tblx.Table, styled bool) Data {
	visible := make([]int, 0, len(model.Columns))
	columns := make([]tblx.Column, 0, len(model.Columns))
	for index, column := range model.Columns {
		if !column.Hidden {
			visible = append(visible, index)
			columns = append(columns, column)
		}
	}
	headers := tabledata.Headers(columns)
	data := Data{Title: tblx.StripANSI(model.Title), Headers: headers, Keys: tabledata.Keys(headers, columns), Columns: columns}
	if len(model.Rows) > 0 || len(model.Footer) > 0 {
		capacity := len(model.Rows)
		if len(model.Footer) > 0 {
			capacity++
		}
		data.Rows = make([][]string, 0, capacity)
		if styled {
			data.RawRows = make([][]string, 0, capacity)
		}
	}
	for _, row := range model.Rows {
		if !tblx.IsSeparatorRow(row) {
			data.appendProjectedRow(row, visible, styled)
		}
	}
	if len(model.Footer) > 0 {
		data.appendProjectedRow(model.Footer, visible, styled)
	}
	if len(data.Rows) == 0 {
		data.Rows, data.RawRows = nil, nil
	}
	return data
}

func (data *Data) appendProjectedRow(row tblx.Row, visible []int, styled bool) {
	clean := make([]string, len(visible))
	var raw []string
	if styled {
		raw = make([]string, len(visible))
	}
	for index, source := range visible {
		if source >= len(row) {
			continue
		}
		value := row[source]
		text := tabledata.Text(value)
		clean[index] = tblx.StripANSI(text)
		if raw != nil {
			raw[index] = styledText(value, text)
		}
	}
	if raw != nil {
		data.RawRows = append(data.RawRows, raw)
	}
	data.Rows = append(data.Rows, clean)
}

func styledText(value any, text string) string {
	if value == nil {
		return "<nil>"
	}
	if cell, ok := value.(tblx.Cell); ok {
		return tabledata.StyledCell(cell, text)
	}
	return text
}

func cell(row []string, index int) string {
	if index < len(row) {
		return row[index]
	}
	return ""
}
