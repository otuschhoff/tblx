package guimodel

import (
	"strings"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/cellsyntax"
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
		cell := strings.ToUpper(strings.TrimSpace(tblx.StripANSI(cellText(row[index]))))
		if cellsyntax.IsMissing(cell) {
			continue
		}
		totalPopulated++
		switch cell {
		case "OK", "MISMATCH", "WARN", "WARNING", "ERROR", "NO LDAP", "NO CACHE", "OFF", "ON", "FAIL", "SUCCESS":
			statusCount++
		}
	}
	if totalPopulated > 0 && statusCount*2 >= totalPopulated {
		return KindStatus
	}
	return KindText
}

func inferNumericKind(rows []tblx.Row, index int) Kind {
	percentCount, bytesCount, numberCount := 0, 0, 0
	for _, row := range rows {
		if index >= len(row) {
			continue
		}
		cell := strings.ToLower(strings.TrimSpace(tblx.StripANSI(cellText(row[index]))))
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
