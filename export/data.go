package export

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/sgr"
)

// Data holds the export projection with plain Rows and styled RawRows.
type Data struct {
	Title   string
	Headers []string
	Keys    []string
	Rows    [][]string
	RawRows [][]string
	Columns []tblx.Column
}

var keyPattern = regexp.MustCompile(`[^a-z0-9]+`)

// Keys derives unique keys from headers in order, using numbered fallbacks and suffixes.
func Keys(headers []string) []string { return columnKeys(headers, nil) }

type keyAllocator map[string]int

func (used keyAllocator) reserve(key string) bool {
	if used[key] != 0 {
		return false
	}
	used[key] = 2
	return true
}

func (used keyAllocator) claim(base string) string {
	if used.reserve(base) {
		return base
	}
	for suffix := used[base]; ; suffix++ {
		key := fmt.Sprintf("%s_%d", base, suffix)
		if used.reserve(key) {
			used[base] = suffix + 1
			return key
		}
	}
}

func columnKeys(headers []string, columns []tblx.Column, reserved ...string) []string {
	keys := make([]string, len(headers))
	used := make(keyAllocator, len(headers)+len(reserved))
	for _, key := range reserved {
		used.reserve(key)
	}
	for index, column := range columns {
		if key := strings.ToValidUTF8(column.Key, "\uFFFD"); key != "" && used.reserve(key) {
			keys[index] = key
		}
	}
	for index, column := range columns {
		if keys[index] == "" && column.Key != "" {
			keys[index] = used.claim(strings.ToValidUTF8(column.Key, "\uFFFD"))
		}
	}
	for index, header := range headers {
		if keys[index] != "" {
			continue
		}
		base := strings.Trim(keyPattern.ReplaceAllString(strings.ToLower(strings.TrimSpace(header)), "_"), "_")
		if base == "" {
			base = fmt.Sprintf("column_%d", index+1)
		}
		keys[index] = used.claim(base)
	}
	return keys
}

// DataFor converts visible cells to display strings, skips separators, and appends
// the footer if present. It allocates new slices but shares referenced column hints.
func DataFor(model tblx.Table) Data {
	visible := make([]int, 0, len(model.Columns))
	columns := make([]tblx.Column, 0, len(model.Columns))
	for index, column := range model.Columns {
		if !column.Hidden {
			visible = append(visible, index)
			columns = append(columns, column)
		}
	}
	headers := make([]string, len(columns))
	for index, column := range columns {
		headers[index] = tblx.StripANSI(column.Header)
	}
	data := Data{Title: tblx.StripANSI(model.Title), Headers: headers, Keys: columnKeys(headers, columns), Columns: columns}
	appendRow := func(row tblx.Row) {
		raw := make([]string, len(visible))
		clean := make([]string, len(visible))
		for index, source := range visible {
			if source >= len(row) {
				continue
			}
			raw[index] = fmt.Sprint(displayCell(row[source]))
			clean[index] = tblx.StripANSI(cellText(row[source]))
		}
		data.RawRows = append(data.RawRows, raw)
		data.Rows = append(data.Rows, clean)
	}
	for _, row := range model.Rows {
		if !tblx.IsSeparatorRow(row) {
			appendRow(row)
		}
	}
	if len(model.Footer) > 0 {
		appendRow(model.Footer)
	}
	return data
}

func cellText(value any) string {
	if cell, ok := value.(tblx.Cell); ok {
		return cell.TextValue()
	}
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func displayCell(value any) any {
	cell, ok := value.(tblx.Cell)
	if !ok {
		return value
	}
	return sgr.Decorate(cell.TextValue(), string(cell.Tone), cell.Bold, cell.Underline)
}

func cell(row []string, index int) string {
	if index < len(row) {
		return row[index]
	}
	return ""
}
