package guimodel

import (
	"strings"
	"unicode/utf8"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/cellsyntax"
	"github.com/otuschhoff/tblx/internal/sgr"
	"github.com/otuschhoff/tblx/internal/tabledata"
)

const statusMajorityFactor = 2

func inferKind(model tblx.Table, index int, column tblx.Column) Kind {
	if column.Graph != nil || column.CLI.WidthMin > 0 && column.CLI.WidthMin == column.CLI.WidthMax {
		return KindGraph
	}
	if !model.ColumnIsNumeric(index) {
		return inferTextKind(model.Rows, index)
	}
	return inferNumericKind(model.Rows, index)
}

func inferTextKind(rows []tblx.Row, index int) Kind {
	statusCount, totalPopulated := 0, 0
	for _, row := range rows {
		if index >= len(row) {
			continue
		}
		cell := strings.TrimSpace(tblx.StripANSI(tabledata.RawText(row[index])))
		if cellsyntax.IsMissing(cell) {
			continue
		}
		totalPopulated++
		if isStatusCell(cell) {
			statusCount++
		}
	}
	if totalPopulated > 0 && statusCount*statusMajorityFactor >= totalPopulated {
		return KindStatus
	}
	return KindText
}

func isStatusCell(cell string) bool {
	var upper [len("MISMATCH")]byte
	for index := range len(cell) {
		character := cell[index]
		if character >= utf8.RuneSelf {
			return isUpperStatus(strings.ToUpper(cell))
		}
		if index == len(upper) {
			return false
		}
		if character >= 'a' && character <= 'z' {
			character -= 'a' - 'A'
		}
		upper[index] = character
	}
	return isUpperStatus(string(upper[:len(cell)]))
}

// isUpperStatus matches canonical status tokens, including legacy directory/cache
// health states ("NO LDAP", "NO CACHE") retained for compatibility.
func isUpperStatus(cell string) bool {
	switch cell {
	case "OK", "MISMATCH", "WARN", "WARNING", "ERROR", "NO LDAP", "NO CACHE", "OFF", "ON", "FAIL", "SUCCESS":
		return true
	default:
		return false
	}
}

func inferNumericKind(rows []tblx.Row, index int) Kind {
	percentCount, bytesCount, numberCount := 0, 0, 0
	plainIntegers := sgr.IsDefaultPattern(tblx.ANSIPattern)
	for _, row := range rows {
		if index >= len(row) {
			continue
		}
		if plainIntegers && cellsyntax.IsBuiltinInteger(row[index]) {
			numberCount++
			continue
		}
		cell := strings.TrimSpace(tblx.StripANSI(tabledata.RawText(row[index])))
		if cellsyntax.IsMissing(cell) {
			continue
		}
		switch {
		case strings.HasSuffix(cell, "%"):
			percentCount++
		case cellsyntax.HasByteUnitEnding(cell):
			bytesCount++
		default:
			numberCount++
		}
	}
	if percentCount > 0 && percentCount >= bytesCount && percentCount >= numberCount {
		return KindPercent
	}
	if bytesCount > 0 && bytesCount >= numberCount {
		return KindBytes
	}
	return KindNumber
}
