package tabular

import (
	"fmt"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
)

type GUIColumn struct {
	Key             string  `json:"key"`
	Header          string  `json:"header"`
	Align           string  `json:"align"`
	Type            string  `json:"type"`
	GraphMax        float64 `json:"graphMax,omitempty"`
	GraphWarn       float64 `json:"graphWarn,omitempty"`
	GraphCritical   float64 `json:"graphCritical,omitempty"`
	HiddenByDefault bool    `json:"hiddenByDefault,omitempty"`
}
type GUITableStats struct {
	TotalRows int `json:"totalRows"`
}
type GUITablePayload struct {
	Title     string        `json:"title"`
	Headers   []GUIColumn   `json:"headers"`
	Rows      [][]string    `json:"rows"`
	Muted     [][]bool      `json:"muted,omitempty"`
	CellTones [][]Tone      `json:"cellTones,omitempty"`
	Footer    []string      `json:"footer,omitempty"`
	Stats     GUITableStats `json:"stats"`
}

func (payload GUITablePayload) Spec() Spec {
	columns := make([]Column, 0, len(payload.Headers))
	for _, header := range payload.Headers {
		column := TextColumn(header.Header)
		switch header.Align {
		case "right":
			column = RightColumn(header.Header)
		case "center":
			column.Align = AlignCenter
			column.CLI.AlignHeader = AlignCenter
		}
		columns = append(columns, column)
	}
	rows := make([]table.Row, 0, len(payload.Rows))
	for rowIndex, values := range payload.Rows {
		row := make(table.Row, len(values))
		for index, value := range values {
			if rowIndex < len(payload.CellTones) && index < len(payload.CellTones[rowIndex]) && payload.CellTones[rowIndex][index] != ToneDefault {
				row[index] = Cell{Text: value, Tone: payload.CellTones[rowIndex][index]}
			} else {
				row[index] = value
			}
		}
		rows = append(rows, row)
	}
	footer := make(table.Row, len(payload.Footer))
	for index, value := range payload.Footer {
		footer[index] = value
	}
	return Spec{Title: payload.Title, Columns: columns, Rows: rows, Footer: footer}
}
func (model Table) GUIPayload() GUITablePayload {
	model = model.withoutHiddenColumns()
	data := model.ExportData()
	headers := make([]GUIColumn, 0, len(model.Columns))
	for index, column := range model.Columns {
		key := fmt.Sprintf("column_%d", index+1)
		if column.Key != "" {
			key = column.Key
		} else if index < len(data.Keys) {
			key = data.Keys[index]
		}
		align := "left"
		switch effectiveAlign(column) {
		case AlignRight:
			align = "right"
		case AlignCenter:
			align = "center"
		}
		header := GUIColumn{Key: key, Header: StripANSI(column.Header), Align: align, Type: inferColumnType(model, index, column), HiddenByDefault: column.GUI.HiddenByDefault}
		if column.Graph != nil {
			header.GraphMax = column.Graph.Max
			header.GraphWarn = column.Graph.Warn
			header.GraphCritical = column.Graph.Critical
		}
		headers = append(headers, header)
	}
	dataRows := data.Rows
	rawRows := data.RawRows
	var footer []string
	if len(model.Footer) > 0 && len(dataRows) > 0 {
		footer = dataRows[len(dataRows)-1]
		dataRows = dataRows[:len(dataRows)-1]
		rawRows = rawRows[:len(rawRows)-1]
	}
	muted := make([][]bool, len(rawRows))
	toneRows := make([][]Tone, len(rawRows))
	hasMuted, hasTones := false, false
	for rowIndex, rawRow := range rawRows {
		muted[rowIndex] = make([]bool, len(model.Columns))
		toneRows[rowIndex] = make([]Tone, len(model.Columns))
		for columnIndex, rawCell := range rawRow {
			explicitTone := ToneDefault
			if rowIndex < len(model.Rows) && columnIndex < len(model.Rows[rowIndex]) {
				explicitTone = cellTone(model.Rows[rowIndex][columnIndex])
			}
			toneRows[rowIndex][columnIndex] = explicitTone
			if explicitTone != ToneDefault {
				hasTones = true
			}
			mutedTone := explicitTone
			if mutedTone == ToneDefault && strings.HasPrefix(rawCell, ANSIGrey) {
				mutedTone = ToneMuted
			}
			if columnIndex < len(model.Columns) && model.ColumnIsNumeric(columnIndex) && mutedTone == ToneMuted {
				muted[rowIndex][columnIndex] = true
				hasMuted = true
			}
		}
	}
	if !hasMuted {
		muted = nil
	}
	if !hasTones {
		toneRows = nil
	}
	return GUITablePayload{Title: StripANSI(model.Title), Headers: headers, Rows: dataRows, Muted: muted, CellTones: toneRows, Footer: footer, Stats: GUITableStats{TotalRows: len(dataRows)}}
}
func (spec Spec) GUIPayload() GUITablePayload { return FromSpec(spec).GUIPayload() }
func inferColumnType(model Table, index int, column Column) string {
	if column.Kind != KindText {
		return string(column.Kind)
	}
	if column.Kind == KindGraph || column.Graph != nil || column.CLI.WidthMin > 0 && column.CLI.WidthMin == column.CLI.WidthMax {
		return "graph"
	}
	if !model.ColumnIsNumeric(index) {
		statusCount, totalPopulated := 0, 0
		for _, row := range model.Rows {
			if isSeparatorRow(row) {
				break
			}
			if index >= len(row) {
				continue
			}
			cell := strings.ToUpper(strings.TrimSpace(StripANSI(cellText(row[index]))))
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
			return "status"
		}
		return "text"
	}
	percentCount, bytesCount, numCount := 0, 0, 0
	for _, row := range model.Rows {
		if isSeparatorRow(row) {
			break
		}
		if index >= len(row) {
			continue
		}
		cell := strings.ToLower(strings.TrimSpace(StripANSI(cellText(row[index]))))
		if cell == "" || cell == "-" {
			continue
		}
		if strings.HasSuffix(cell, "%") {
			percentCount++
		} else if isBytesSuffix(cell) {
			bytesCount++
		} else {
			numCount++
		}
	}
	if percentCount > 0 && percentCount >= bytesCount && percentCount >= numCount {
		return "percent"
	}
	if bytesCount > 0 && bytesCount >= numCount {
		return "bytes"
	}
	return "number"
}
func isBytesSuffix(value string) bool {
	for _, suffix := range []string{"b", "k", "kb", "kib", "m", "mb", "mib", "g", "gb", "gib", "t", "tb", "tib", "p", "pb", "pib", "e", "eb", "eib"} {
		if strings.HasSuffix(value, suffix) {
			return true
		}
	}
	return false
}
