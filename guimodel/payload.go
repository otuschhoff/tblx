// Package guimodel defines the versioned table payload consumed by GUI clients.
package guimodel

import (
	"fmt"
	"math"
	"strings"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/export"
)

//go:generate go run ./internal/generate

const Version = 1

type Align string

const (
	AlignLeft   Align = "left"
	AlignRight  Align = "right"
	AlignCenter Align = "center"
)

type Kind string

const (
	KindText     Kind = "text"
	KindNumber   Kind = "number"
	KindBytes    Kind = "bytes"
	KindPercent  Kind = "percent"
	KindDuration Kind = "duration"
	KindDate     Kind = "date"
	KindStatus   Kind = "status"
	KindGraph    Kind = "graph"
)

type Tone string

const (
	ToneDefault  Tone = ""
	ToneMuted    Tone = "muted"
	ToneEmphasis Tone = "emphasis"
	ToneInfo     Tone = "info"
	ToneSuccess  Tone = "success"
	ToneWarning  Tone = "warning"
	ToneCritical Tone = "critical"
)

type Graph struct {
	Of       string  `json:"of,omitempty"`
	Max      float64 `json:"max,omitempty"`
	Warn     float64 `json:"warn,omitempty"`
	Critical float64 `json:"critical,omitempty"`
}

type Column struct {
	Key             string `json:"key"`
	Header          string `json:"header"`
	Align           Align  `json:"align"`
	Kind            Kind   `json:"kind"`
	HiddenByDefault bool   `json:"hiddenByDefault,omitempty"`
	Graph           *Graph `json:"graph,omitempty"`
}

type Stats struct {
	TotalRows int `json:"totalRows"`
}

type Payload struct {
	Version   int        `json:"version"`
	Title     string     `json:"title"`
	Columns   []Column   `json:"columns"`
	Rows      [][]string `json:"rows"`
	Footer    []string   `json:"footer,omitempty"`
	Stats     Stats      `json:"stats"`
	CellTones [][]Tone   `json:"cellTones,omitempty"`
	CellLinks [][]string `json:"cellLinks,omitempty"`
}

func PayloadFor(model tblx.Table) Payload {
	model, rowTones := visibleTable(model)
	data := export.DataFor(model)
	rows := data.Rows
	if len(model.Footer) > 0 && len(rows) > 0 {
		rows = rows[:len(rows)-1]
	}

	columns := payloadColumns(model, data.Keys)

	toneRows := make([][]Tone, len(model.Rows))
	linkRows := make([][]string, len(model.Rows))
	hasTones, hasLinks := false, false
	for rowIndex, row := range model.Rows {
		toneRows[rowIndex] = make([]Tone, len(model.Columns))
		linkRows[rowIndex] = make([]string, len(model.Columns))
		rowTone := payloadTone(rowTones[rowIndex])
		for columnIndex := range columns {
			tone := rowTone
			if columnIndex < len(row) {
				if cell, ok := row[columnIndex].(tblx.Cell); ok {
					if override := payloadTone(cell.Tone); override != ToneDefault {
						tone = override
					}
					linkRows[rowIndex][columnIndex] = cell.Link
					hasLinks = hasLinks || cell.Link != ""
				}
			}
			toneRows[rowIndex][columnIndex] = tone
			hasTones = hasTones || tone != ToneDefault
		}
	}
	if !hasTones {
		toneRows = nil
	}
	if !hasLinks {
		linkRows = nil
	}

	var footer []string
	if len(model.Footer) > 0 && len(data.Rows) > 0 {
		footer = data.Rows[len(data.Rows)-1]
	}
	return Payload{Version: Version, Title: data.Title, Columns: columns, Rows: rows, Footer: footer, Stats: Stats{TotalRows: len(rows)}, CellTones: toneRows, CellLinks: linkRows}
}

func (payload Payload) Table() tblx.Table {
	columns := make([]tblx.Column, len(payload.Columns))
	for index, column := range payload.Columns {
		columns[index] = tblx.Column{
			Key:    column.Key,
			Header: column.Header,
			Kind:   coreKind(column.Kind),
			Align:  coreAlign(column.Align),
			GUI:    tblx.GUIColumnHints{HiddenByDefault: column.HiddenByDefault},
			Graph:  coreGraph(column.Graph),
		}
	}
	rows := make([]tblx.Row, len(payload.Rows))
	for rowIndex, values := range payload.Rows {
		rows[rowIndex] = payloadRow(values, payload.CellTones, payload.CellLinks, rowIndex)
	}
	footer := make(tblx.Row, len(payload.Footer))
	for index, value := range payload.Footer {
		footer[index] = value
	}
	return tblx.Table{Title: payload.Title, Columns: columns, Rows: rows, Footer: footer}
}

func Table(payload Payload) tblx.Table { return payload.Table() }

func visibleTable(model tblx.Table) (tblx.Table, []tblx.Tone) {
	visible := make([]int, 0, len(model.Columns))
	for index, column := range model.Columns {
		if !column.Hidden {
			visible = append(visible, index)
		}
	}
	columns := make([]tblx.Column, len(visible))
	for index, source := range visible {
		columns[index] = model.Columns[source]
	}
	projectRow := func(row tblx.Row) tblx.Row {
		if row == nil {
			return nil
		}
		projected := make(tblx.Row, len(visible))
		for index := range projected {
			projected[index] = ""
		}
		for index, source := range visible {
			if source < len(row) {
				projected[index] = row[source]
			}
		}
		return projected
	}
	rows := make([]tblx.Row, 0, len(model.Rows))
	rowTones := make([]tblx.Tone, 0, len(model.Rows))
	for _, row := range model.Rows {
		if !tblx.IsSeparatorRow(row) {
			rowTone := tblx.ToneDefault
			if model.RowTone != nil {
				rowTone = model.RowTone(row)
			}
			rows = append(rows, projectRow(row))
			rowTones = append(rowTones, rowTone)
		}
	}
	model.Columns = columns
	model.Rows = rows
	model.Footer = projectRow(model.Footer)
	model.RowTone = nil
	return model, rowTones
}

func payloadColumns(model tblx.Table, keys []string) []Column {
	columns := make([]Column, len(model.Columns))
	sources := make(map[string]bool, len(columns))
	for index, column := range model.Columns {
		kind := payloadKind(model, index, column)
		graph := payloadGraph(column.Graph)
		if kind == KindGraph && graph == nil {
			graph = &Graph{}
		}
		columns[index] = Column{
			Key:             keys[index],
			Header:          tblx.StripANSI(column.Header),
			Align:           payloadAlign(column.Align, kind),
			Kind:            kind,
			HiddenByDefault: column.GUI.HiddenByDefault,
			Graph:           graph,
		}
		if graph == nil {
			sources[keys[index]] = true
		}
	}
	var precedingSource string
	for _, column := range columns {
		switch {
		case column.Graph == nil:
			precedingSource = column.Key
		case column.Graph.Of == "":
			column.Graph.Of = precedingSource
		case !sources[column.Graph.Of]:
			column.Graph.Of = ""
		}
	}
	return columns
}

func payloadKind(model tblx.Table, index int, column tblx.Column) Kind {
	switch column.Kind {
	case tblx.KindText:
		return inferKind(model, index, column)
	case tblx.KindNumber, tblx.KindBytes, tblx.KindPercent, tblx.KindDuration, tblx.KindDate, tblx.KindStatus, tblx.KindGraph:
		return Kind(column.Kind)
	default:
		return KindText
	}
}

func payloadTone(tone tblx.Tone) Tone {
	switch tone {
	case tblx.ToneMuted, tblx.ToneEmphasis, tblx.ToneInfo, tblx.ToneSuccess, tblx.ToneWarning, tblx.ToneCritical:
		return Tone(tone)
	default:
		return ToneDefault
	}
}

func payloadAlign(align tblx.Align, kind Kind) Align {
	if align == tblx.AlignAuto {
		switch kind {
		case KindNumber, KindBytes, KindPercent, KindDuration:
			align = tblx.AlignRight
		default:
			align = tblx.AlignLeft
		}
	}
	switch align {
	case tblx.AlignRight:
		return AlignRight
	case tblx.AlignCenter:
		return AlignCenter
	default:
		return AlignLeft
	}
}

func payloadGraph(graph *tblx.GraphHints) *Graph {
	if graph == nil {
		return nil
	}
	return &Graph{
		Of:       strings.ToValidUTF8(graph.Of, "\uFFFD"),
		Max:      finiteGraphValue(graph.Max),
		Warn:     finiteGraphValue(graph.Warn),
		Critical: finiteGraphValue(graph.Critical),
	}
}

func finiteGraphValue(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}

func coreGraph(graph *Graph) *tblx.GraphHints {
	if graph == nil {
		return nil
	}
	return &tblx.GraphHints{Of: graph.Of, Max: graph.Max, Warn: graph.Warn, Critical: graph.Critical}
}

func coreAlign(align Align) tblx.Align {
	switch align {
	case AlignRight:
		return tblx.AlignRight
	case AlignCenter:
		return tblx.AlignCenter
	default:
		return tblx.AlignLeft
	}
}

func coreKind(kind Kind) tblx.Kind {
	if kind == KindText {
		return tblx.KindText
	}
	return tblx.Kind(kind)
}

func payloadRow(values []string, tones [][]Tone, links [][]string, rowIndex int) tblx.Row {
	row := make(tblx.Row, len(values))
	for columnIndex, value := range values {
		var tone Tone
		if rowIndex < len(tones) && columnIndex < len(tones[rowIndex]) {
			tone = tones[rowIndex][columnIndex]
		}
		var link string
		if rowIndex < len(links) && columnIndex < len(links[rowIndex]) {
			link = links[rowIndex][columnIndex]
		}
		if tone != ToneDefault || link != "" {
			row[columnIndex] = tblx.Cell{Text: value, Tone: tblx.Tone(tone), Link: link}
		} else {
			row[columnIndex] = value
		}
	}
	return row
}

func inferKind(model tblx.Table, index int, column tblx.Column) Kind {
	if column.Graph != nil || column.CLI.WidthMin > 0 && column.CLI.WidthMin == column.CLI.WidthMax {
		return KindGraph
	}
	if !model.ColumnIsNumeric(index) {
		statusCount, totalPopulated := 0, 0
		for _, row := range model.Rows {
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
	percentCount, bytesCount, numberCount := 0, 0, 0
	for _, row := range model.Rows {
		if index >= len(row) {
			continue
		}
		cell := strings.ToLower(strings.TrimSpace(tblx.StripANSI(cellText(row[index]))))
		if cell == "" || cell == "-" {
			continue
		}
		if strings.HasSuffix(cell, "%") {
			percentCount++
		} else if hasBytesSuffix(cell) {
			bytesCount++
		} else {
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
