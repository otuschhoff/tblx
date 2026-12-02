package tblx

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	sortFlagName        = "sort"
	hideColumnFlagName  = "hide-col"
	orderColumnFlagName = "order-col"
)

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
	value = strings.NewReplacer("_", " ", "-", " ").Replace(value)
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
			return nil, fmt.Errorf("--%s %q: unknown column; available columns: %s", flag, strings.TrimSpace(raw), strings.Join(model.columnNames(), ", "))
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
		indexes, err := model.resolveColumnNames([]string{name}, sortFlagName)
		if err != nil {
			return nil, err
		}
		for _, index := range indexes {
			if _, ok := seen[index]; ok {
				continue
			}
			seen[index] = struct{}{}
			keys = append(keys, sortKey{index: index, descending: explicit && descending || !explicit && model.columnIsNumeric(index)})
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
	for _, row := range model.Rows {
		if isSeparatorRow(row) {
			break
		}
		cell := strings.TrimSpace(rowCell(row, index))
		if cell == "" || cell == "-" {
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
		indexes, err := model.resolveColumnNames(view.HideCols, hideColumnFlagName)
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
		indexes, err := model.resolveColumnNames(view.OrderCols, orderColumnFlagName)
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

func projectRow(row Row, order []int) Row {
	projected := make(Row, 0, len(order))
	for _, index := range order {
		if index < len(row) {
			projected = append(projected, row[index])
		} else {
			projected = append(projected, "")
		}
	}
	return projected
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
	for _, row := range model.Rows {
		if isSeparatorRow(row) {
			result.Rows = append(result.Rows, slices.Clone(row))
		} else {
			result.Rows = append(result.Rows, projectRow(row, order))
		}
	}
	if len(model.Footer) > 0 {
		result.Footer = projectRow(model.Footer, order)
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
	if text == "" || text == "-" {
		return sortCell{class: sortMissing}
	}
	if number, ok := parseNormalizedCellNumber(text); ok {
		return sortCell{class: sortNumber, number: number}
	}
	return sortCell{class: sortText, text: text}
}

func compareCells(left, right string) int {
	leftCell, rightCell := classifySortCell(left), classifySortCell(right)
	if order := cmp.Compare(leftCell.class, rightCell.class); order != 0 {
		return order
	}
	if leftCell.class == sortNumber {
		return cmp.Compare(leftCell.number, rightCell.number)
	}
	return strings.Compare(leftCell.text, rightCell.text)
}

func sortRows(rows []Row, keys []sortKey) []Row {
	if len(keys) == 0 {
		return rows
	}
	cut := len(rows)
	for index, row := range rows {
		if isSeparatorRow(row) {
			cut = index
			break
		}
	}
	sorted := append([]Row(nil), rows[:cut]...)
	sort.SliceStable(sorted, func(left, right int) bool {
		for _, key := range keys {
			comparison := compareCells(rowCell(sorted[left], key.index), rowCell(sorted[right], key.index))
			if comparison == 0 {
				continue
			}
			if key.descending {
				return comparison > 0
			}
			return comparison < 0
		}
		return false
	})
	return append(sorted, rows[cut:]...)
}

var (
	cellNumberPattern = regexp.MustCompile(`^([+-]?[0-9][0-9,]*(?:\.[0-9]+)?)\s*(%|[kmgtpe]i?b?|b)?$`)
	cellUnitScale     = map[string]float64{"": 1, "%": 1, "b": 1, "k": 1 << 10, "kb": 1 << 10, "kib": 1 << 10, "m": 1 << 20, "mb": 1 << 20, "mib": 1 << 20, "g": 1 << 30, "gb": 1 << 30, "gib": 1 << 30, "t": 1 << 40, "tb": 1 << 40, "tib": 1 << 40, "p": 1 << 50, "pb": 1 << 50, "pib": 1 << 50, "e": 1 << 60, "eb": 1 << 60, "eib": 1 << 60}
)

// ParseCellNumber parses display text with optional grouping, percent, or byte-unit notation.
// A blank or dash returns zero with a true result.
func ParseCellNumber(value string) (float64, bool) {
	trimmed := strings.ToLower(strings.TrimSpace(value))
	if trimmed == "" || trimmed == "-" {
		return 0, true
	}
	return parseNormalizedCellNumber(trimmed)
}

func parseNormalizedCellNumber(value string) (float64, bool) {
	match := cellNumberPattern.FindStringSubmatch(value)
	if match == nil {
		return 0, false
	}
	number, err := strconv.ParseFloat(strings.ReplaceAll(match[1], ",", ""), 64)
	if err != nil {
		return 0, false
	}
	scale, ok := cellUnitScale[match[2]]
	if !ok {
		return 0, false
	}
	return number * scale, true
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
		result.Rows = sortRows(result.Rows, keys)
	}
	return result, nil
}
