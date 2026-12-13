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
	Title     string
	SheetName string
	Headers   []string
	Keys      []string
	Rows      [][]string
	RawRows   [][]string
	Columns   []tblx.Column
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
	data := Data{
		Title:     tblx.StripANSI(model.Title),
		SheetName: tblx.StripANSI(model.Export.SheetName),
		Headers:   headers,
		Keys:      tabledata.Keys(headers, columns),
		Columns:   columns,
	}
	rowCount := projectedRowCount(model)
	if rowCount == 0 {
		return data
	}
	width := len(visible)
	data.Rows = make([][]string, 0, rowCount)
	cleanSlab := make([]string, rowCount*width)
	var rawSlab []string
	if styled {
		data.RawRows = make([][]string, 0, rowCount)
		rawSlab = make([]string, rowCount*width)
	}
	emitRow := func(row tblx.Row) {
		clean := cleanSlab[:width:width]
		cleanSlab = cleanSlab[width:]
		var raw []string
		if styled {
			raw = rawSlab[:width:width]
			rawSlab = rawSlab[width:]
		}
		fillProjectedRow(row, visible, clean, raw)
		data.Rows = append(data.Rows, clean)
		if styled {
			data.RawRows = append(data.RawRows, raw)
		}
	}
	for _, row := range model.Rows {
		if !tblx.IsSeparatorRow(row) {
			emitRow(row)
		}
	}
	if len(model.Footer) > 0 {
		emitRow(model.Footer)
	}
	return data
}

func projectedRowCount(model tblx.Table) int {
	count := 0
	for _, row := range model.Rows {
		if !tblx.IsSeparatorRow(row) {
			count++
		}
	}
	if len(model.Footer) > 0 {
		count++
	}
	return count
}

func fillProjectedRow(row tblx.Row, visible []int, clean, raw []string) {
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
}

func styledText(value any, text string) string {
	if value == nil {
		return tabledata.RawText(nil)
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
