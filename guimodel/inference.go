package guimodel

import (
	"strings"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/cellsyntax"
	"github.com/otuschhoff/tblx/internal/sgr"
	"github.com/otuschhoff/tblx/internal/tabledata"
)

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
		cell := strings.TrimSpace(tblx.StripANSI(cellText(row[index])))
		if cellsyntax.IsMissing(cell) {
			continue
		}
		totalPopulated++
		if isStatusCell(cell) {
			statusCount++
		}
	}
	if totalPopulated > 0 && statusCount*2 >= totalPopulated {
		return KindStatus
	}
	return KindText
}

func isStatusCell(cell string) bool {
	var upper [len("MISMATCH")]byte
	for index := 0; index < len(cell); index++ {
		character := cell[index]
		if character >= 0x80 {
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
	plainIntegers := tblx.ANSIPattern != nil && tblx.ANSIPattern.String() == sgr.Pattern
	for _, row := range rows {
		if index >= len(row) {
			continue
		}
		if plainIntegers && cellsyntax.IsBuiltinInteger(row[index]) {
			numberCount++
			continue
		}
		cell := strings.TrimSpace(tblx.StripANSI(cellText(row[index])))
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

func cellText(value any) string {
	if value == nil {
		return "<nil>"
	}
	return tabledata.Text(value)
}
