package cli

import (
	"strings"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/tabledata"
)

type plainTableWriter struct {
	output  strings.Builder
	columns []tblx.Column
	hasLine bool
}

func (writer *plainTableWriter) startLine() {
	if writer.hasLine {
		writer.output.WriteByte('\n')
	}
	writer.hasLine = true
}

func (writer *plainTableWriter) writeHeader() {
	first := true
	for _, column := range writer.columns {
		if column.Hidden {
			continue
		}
		writer.writeSeparator(&first)
		writer.output.WriteString(terminalField(column.Header))
	}
}

func (writer *plainTableWriter) writeRow(row tblx.Row) {
	width := max(len(writer.columns), len(row))
	first := true
	for index := range width {
		if index < len(writer.columns) && writer.columns[index].Hidden {
			continue
		}
		writer.writeSeparator(&first)
		if index < len(row) {
			writer.output.WriteString(terminalField(tabledata.Text(row[index])))
		}
	}
}

func (writer *plainTableWriter) writeSeparator(first *bool) {
	if *first {
		writer.startLine()
		*first = false
	} else {
		writer.output.WriteByte('\t')
	}
}

func renderPlainTable(model tblx.Table) string {
	writer := plainTableWriter{columns: model.Columns}
	if model.Title != "" {
		writer.startLine()
		writer.output.WriteString(terminalField(model.Title))
	}
	if len(model.Columns) > 0 && !model.CLI.HideHeader {
		writer.writeHeader()
	}
	for _, row := range model.Rows {
		if !tblx.IsSeparatorRow(row) {
			writer.writeRow(row)
		}
	}
	if len(model.Footer) > 0 {
		writer.writeRow(model.Footer)
	}
	return writer.output.String()
}
