package guimodel

import (
	"fmt"
	"strings"

	"github.com/otuschhoff/tblx"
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
		if cell == "" || cell == "-" {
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
		if cell == "" || cell == "-" {
			continue
		}
		switch {
		case strings.HasSuffix(cell, "%"):
			percentCount++
		case hasBytesSuffix(cell):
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
	if cell, ok := value.(tblx.Cell); ok {
		return cell.TextValue()
	}
	return fmt.Sprint(value)
}

func hasBytesSuffix(value string) bool {
	for _, suffix := range []string{"b", "k", "kb", "kib", "m", "mb", "mib", "g", "gb", "gib", "t", "tb", "tib", "p", "pb", "pib", "e", "eb", "eib"} {
		if strings.HasSuffix(value, suffix) {
			return true
		}
	}
	return false
}
