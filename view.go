package tblx

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/otuschhoff/tblx/internal/cellsyntax"
	"github.com/otuschhoff/tblx/internal/sgr"
	"github.com/otuschhoff/tblx/internal/tablecmd"
)

// ErrUnknownColumn indicates that a view option referenced a nonexistent column name.
var ErrUnknownColumn = errors.New("unknown column")

var columnNameSeparators = strings.NewReplacer("_", " ", "-", " ")

// ViewOptions describes columns to sort, hide, or move to the front by header name.
// Its zero value leaves the table unchanged.
type ViewOptions struct {
	Sort      []string
	HideCols  []string
	OrderCols []string
}

func (view ViewOptions) empty() bool {
	return len(view.Sort) == 0 && len(view.HideCols) == 0 && len(view.OrderCols) == 0
}

// NormalizeColumnName strips SGR codes, folds case, and normalizes separators and spaces.
func NormalizeColumnName(value string) string {
	value = StripANSI(value)
	value = columnNameSeparators.Replace(value)
	return strings.Join(strings.Fields(strings.ToLower(value)), " ")
}

func (model Table) columnIndexes() map[string][]int {
	indexes := make(map[string][]int, len(model.Columns))
	for index, column := range model.Columns {
		name := NormalizeColumnName(column.Header)
		indexes[name] = append(indexes[name], index)
	}
	return indexes
}

func (model Table) columnNames() []string {
	names := make([]string, 0, len(model.Columns))
	seen := make(map[string]struct{}, len(model.Columns))
	for _, column := range model.Columns {
		name := NormalizeColumnName(column.Header)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names
}

func (model Table) resolveColumnNames(names []string, flag string) ([]int, error) {
	indexes := model.columnIndexes()
	resolved := make([]int, 0, len(names))
	seen := make(map[int]struct{}, len(names))
	for _, raw := range names {
		name := NormalizeColumnName(raw)
		if name == "" {
			continue
		}
		matches, ok := indexes[name]
		if !ok {
			return nil, fmt.Errorf("--%s %q: %w; available columns: %s", flag, strings.TrimSpace(raw), ErrUnknownColumn, strings.Join(model.columnNames(), ", "))
		}
		for _, index := range matches {
			if _, ok := seen[index]; ok {
				continue
			}
			seen[index] = struct{}{}
			resolved = append(resolved, index)
		}
	}
	return resolved, nil
}

type sortKey struct {
	index      int
	descending bool
}

func parseSortTerm(term string) (name string, descending bool, explicit bool) {
	cut := strings.LastIndex(term, ":")
	if cut < 0 {
		return term, false, false
	}
	switch strings.ToLower(strings.TrimSpace(term[cut+1:])) {
	case "desc", "descending", "down", "d":
		return term[:cut], true, true
	case "asc", "ascending", "up", "a":
		return term[:cut], false, true
	default:
		return term, false, false
	}
}

// ParseSortTerm returns the column name, whether descending was requested, and
// whether a recognized direction suffix was present.
func ParseSortTerm(term string) (string, bool, bool) { return parseSortTerm(term) }

func (model Table) resolveSortKeys(terms []string) ([]sortKey, error) {
	keys := make([]sortKey, 0, len(terms))
	seen := make(map[int]struct{}, len(terms))
	for _, term := range terms {
		name, descending, explicit := parseSortTerm(term)
		if strings.TrimSpace(name) == "" {
			continue
		}
		indexes, err := model.resolveColumnNames([]string{name}, tablecmd.Sort)
		if err != nil {
			return nil, err
		}
		for _, index := range indexes {
			if _, ok := seen[index]; ok {
				continue
			}
			seen[index] = struct{}{}
			desc := descending
			if !explicit {
				desc = model.columnIsNumeric(index)
			}
			keys = append(keys, sortKey{index: index, descending: desc})
		}
	}
	return keys, nil
}

func (model Table) columnIsNumeric(index int) bool {
	if index >= 0 && index < len(model.Columns) {
		switch model.Columns[index].Kind {
		case KindNumber, KindBytes, KindPercent, KindDuration:
			return true
		case KindDate, KindStatus, KindGraph:
			return false
		case KindText:
			break
		}
	}
	populated := 0
	plainIntegers := sgr.IsDefaultPattern(ANSIPattern)
	for _, row := range model.Rows {
		if IsSeparatorRow(row) {
			break
		}
		if plainIntegers && index >= 0 && index < len(row) && cellsyntax.IsBuiltinInteger(row[index]) {
			populated++
			continue
		}
		cell := strings.TrimSpace(rowCell(row, index))
		if cellsyntax.IsMissing(cell) {
			continue
		}
		if _, ok := ParseCellNumber(cell); !ok {
			return false
		}
		populated++
	}
	return populated > 0
}

// ColumnIsNumeric reports whether a column sorts as numeric by default.
// For unspecified kinds it inspects populated values up to the first separator.
func (model Table) ColumnIsNumeric(index int) bool { return model.columnIsNumeric(index) }

func (model Table) columnOrder(view ViewOptions) ([]int, error) {
	hidden := make(map[int]struct{})
	if len(view.HideCols) > 0 {
		indexes, err := model.resolveColumnNames(view.HideCols, tablecmd.HideColumn)
		if err != nil {
			return nil, err
		}
		for _, index := range indexes {
			hidden[index] = struct{}{}
		}
	}
	var order []int
	placed := make(map[int]struct{})
	if len(view.OrderCols) > 0 {
		indexes, err := model.resolveColumnNames(view.OrderCols, tablecmd.OrderColumn)
		if err != nil {
			return nil, err
		}
		for _, index := range indexes {
			if _, ok := hidden[index]; ok {
				continue
			}
			order = append(order, index)
			placed[index] = struct{}{}
		}
	}
	for index := range model.Columns {
		if _, ok := hidden[index]; ok {
			continue
		}
		if _, ok := placed[index]; ok {
			continue
		}
		order = append(order, index)
	}
	return order, nil
}

func projectRow(projected, row Row, order []int) {
	for target, index := range order {
		if index < len(row) {
			projected[target] = row[index]
		} else {
			projected[target] = ""
		}
	}
}

func restoreRow(projected Row, order []int, columnCount int) Row {
	restored := make(Row, columnCount)
	for projectedIndex, originalIndex := range order {
		if projectedIndex < len(projected) && originalIndex < len(restored) {
			restored[originalIndex] = projected[projectedIndex]
		}
	}
	return restored
}

func (model Table) selectColumns(order []int) Table {
	result := model
	originalColumnCount := len(model.Columns)
	result.Columns = make([]Column, 0, len(order))
	for _, index := range order {
		result.Columns = append(result.Columns, model.Columns[index])
	}
	result.Rows = make([]Row, 0, len(model.Rows))
	width := len(order)
	cells := make(Row, len(model.Rows)*width)
	for _, row := range model.Rows {
		if IsSeparatorRow(row) {
			result.Rows = append(result.Rows, slices.Clone(row))
		} else {
			projected := cells[:width:width]
			projectRow(projected, row, order)
			result.Rows = append(result.Rows, projected)
			cells = cells[width:]
		}
	}
	if len(model.Footer) > 0 {
		result.Footer = make(Row, width)
		projectRow(result.Footer, model.Footer, order)
	}
	if model.RowTone != nil {
		rowTone := model.RowTone
		result.RowTone = func(row Row) Tone { return rowTone(restoreRow(row, order, originalColumnCount)) }
	}
	return result
}

func rowCell(row Row, index int) string {
	if index >= len(row) {
		return ""
	}
	if cell, ok := row[index].(Cell); ok && cell.Value != nil {
		return StripANSI(fmt.Sprint(cell.Value))
	}
	return StripANSI(cellText(row[index]))
}

type sortClass int

const (
	sortNumber sortClass = iota
	sortText
	sortMissing
)

type sortCell struct {
	class  sortClass
	number float64
	text   string
}

func classifySortCell(value string) sortCell {
	text := strings.ToLower(strings.TrimSpace(value))
	if cellsyntax.IsMissing(text) {
		return sortCell{class: sortMissing}
	}
	if number, ok := cellsyntax.ParseNumber(text); ok {
		return sortCell{class: sortNumber, number: number}
	}
	return sortCell{class: sortText, text: text}
}

func compareSortCells(leftCell, rightCell sortCell) int {
	if order := cmp.Compare(leftCell.class, rightCell.class); order != 0 {
		return order
	}
	if leftCell.class == sortNumber {
		return cmp.Compare(leftCell.number, rightCell.number)
	}
	return strings.Compare(leftCell.text, rightCell.text)
}

func sortRows(rows []Row, keys []sortKey) {
	cut := len(rows)
	for index, row := range rows {
		if IsSeparatorRow(row) {
			cut = index
			break
		}
	}
	if cut < 2 || len(keys) == 0 {
		return
	}
	values := make([][]sortCell, len(keys))
	for index, key := range keys {
		column := make([]sortCell, cut)
		for rowIndex, row := range rows[:cut] {
			column[rowIndex] = classifySortCell(rowCell(row, key.index))
		}
		values[index] = column
	}
	order := make([]int, cut)
	for index := range order {
		order[index] = index
	}
	slices.SortStableFunc(order, func(left, right int) int {
		for index, column := range values {
			if comparison := compareSortCells(column[left], column[right]); comparison != 0 {
				if keys[index].descending {
					return -comparison
				}
				return comparison
			}
		}
		return 0
	})
	for index, source := range order {
		if source == index {
			continue
		}
		first := rows[index]
		target := index
		for source != index {
			rows[target] = rows[source]
			order[target] = target
			target = source
			source = order[target]
		}
		rows[target] = first
		order[target] = target
	}
}

// ParseCellNumber parses display text with optional grouping, percent, or byte-unit notation.
// A blank or dash returns zero with a true result.
func ParseCellNumber(value string) (float64, bool) {
	trimmed := strings.TrimSpace(value)
	if cellsyntax.IsMissing(trimmed) {
		return 0, true
	}
	return cellsyntax.ParseNumber(trimmed)
}

// ApplyView projects and sorts a table. An empty view returns the original table
// value. Other views copy column and row slices, not values referenced by cells
// or column hints. A projected RowTone callback receives a fresh row in source
// column order; hidden positions are nil and visible values come from its input.
// An unknown column name returns an error.
func (model Table) ApplyView(view ViewOptions) (Table, error) {
	if view.empty() {
		return model, nil
	}
	order, err := model.columnOrder(view)
	if err != nil {
		return model, err
	}
	result := model.selectColumns(order)
	if len(view.Sort) > 0 {
		keys, err := result.resolveSortKeys(view.Sort)
		if err != nil {
			return model, err
		}
		sortRows(result.Rows, keys)
	}
	return result, nil
}
