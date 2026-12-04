package cli

import (
	"strings"

	"github.com/otuschhoff/tblx"
)

func renderPlainTable(model tblx.Table) string {
	var output strings.Builder
	hasLine := false
	startLine := func() {
		if hasLine {
			output.WriteByte('\n')
		}
		hasLine = true
	}
	if model.Title != "" {
		startLine()
		output.WriteString(terminalField(model.Title))
	}
	writeRow := func(row tblx.Row) {
		width := max(len(model.Columns), len(row))
		first := true
		for index := range width {
			if index < len(model.Columns) && model.Columns[index].Hidden {
				continue
			}
			if first {
				startLine()
				first = false
			} else {
				output.WriteByte('\t')
			}
			if index < len(row) {
				cell, ok := row[index].(tblx.Cell)
				if !ok {
					cell.Value = row[index]
				}
				output.WriteString(terminalField(cell.TextValue()))
			}
		}
	}
	if len(model.Columns) > 0 && !model.CLI.HideHeader {
		writeRow(tblx.HeaderRow(model.Columns))
	}
	for _, row := range model.Rows {
		if !tblx.IsSeparatorRow(row) {
			writeRow(row)
		}
	}
	if len(model.Footer) > 0 {
		writeRow(model.Footer)
	}
	return output.String()
}
