// Package guimodel defines the versioned table payload consumed by GUI clients.
package guimodel

import (
	"fmt"
	"strings"

	"github.com/otuschhoff/tabular"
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

func PayloadFor(model tabular.Table) Payload {
	model = visibleTable(model)
	data := model.ExportData()
	rows := data.Rows
	if len(model.Footer) > 0 && len(rows) > 0 {
		rows = rows[:len(rows)-1]
	}

	columns := make([]Column, len(model.Columns))
	for index, column := range model.Columns {
		kind := Kind(column.Kind)
		if column.Kind == tabular.KindText {
			kind = inferKind(model, index, column)
		}
		graph := payloadGraph(column.Graph)
		if kind == KindGraph && graph == nil {
			graph = &Graph{}
		}
		if graph != nil && graph.Of == "" && index > 0 {
			graph.Of = data.Keys[index-1]
		}
		columns[index] = Column{
			Key:             data.Keys[index],
			Header:          tabular.StripANSI(column.Header),
			Align:           payloadAlign(column),
			Kind:            kind,
			HiddenByDefault: column.GUI.HiddenByDefault,
			Graph:           graph,
		}
	}

	toneRows := make([][]Tone, len(model.Rows))
	linkRows := make([][]string, len(model.Rows))
	hasTones, hasLinks := false, false
	for rowIndex, row := range model.Rows {
		toneRows[rowIndex] = make([]Tone, len(model.Columns))
		linkRows[rowIndex] = make([]string, len(model.Columns))
		for columnIndex, value := range row {
			cell, ok := value.(tabular.Cell)
			if !ok {
				continue
			}
			toneRows[rowIndex][columnIndex] = Tone(cell.Tone)
			linkRows[rowIndex][columnIndex] = cell.Link
			hasTones = hasTones || cell.Tone != tabular.ToneDefault
			hasLinks = hasLinks || cell.Link != ""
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

// LegacyPayload returns the pre-v1 GUI shape for compatibility during migration.
func LegacyPayload(model tabular.Table) tabular.GUITablePayload { return model.GUIPayload() }

func (payload Payload) Table() tabular.Table {
	columns := make([]tabular.Column, len(payload.Columns))
	for index, column := range payload.Columns {
		columns[index] = tabular.Column{
			Key:    column.Key,
			Header: column.Header,
			Kind:   coreKind(column.Kind),
			Align:  coreAlign(column.Align),
			GUI:    tabular.GUIColumnHints{HiddenByDefault: column.HiddenByDefault},
			Graph:  coreGraph(column.Graph),
		}
	}
	rows := make([]tabular.Row, len(payload.Rows))
	for rowIndex, values := range payload.Rows {
		rows[rowIndex] = payloadRow(values, payload.CellTones, payload.CellLinks, rowIndex)
	}
	footer := make(tabular.Row, len(payload.Footer))
	for index, value := range payload.Footer {
		footer[index] = value
	}
	return tabular.Table{Title: payload.Title, Columns: columns, Rows: rows, Footer: footer}
}

func Table(payload Payload) tabular.Table { return payload.Table() }

func visibleTable(model tabular.Table) tabular.Table {
	visible := make([]int, 0, len(model.Columns))
	for index, column := range model.Columns {
		if !column.Hidden {
			visible = append(visible, index)
		}
	}
	if len(visible) == len(model.Columns) {
		return model
	}
	columns := make([]tabular.Column, len(visible))
	for index, source := range visible {
		columns[index] = model.Columns[source]
	}
	projectRow := func(row tabular.Row) tabular.Row {
		if row == nil {
			return nil
		}
		projected := make(tabular.Row, len(visible))
		for index, source := range visible {
			if source < len(row) {
				projected[index] = row[source]
			}
		}
		return projected
	}
	rows := make([]tabular.Row, 0, len(model.Rows))
	for _, row := range model.Rows {
		if !tabular.IsTableSeparatorRow(row) {
			rows = append(rows, projectRow(row))
		}
	}
	model.Columns = columns
	model.Rows = rows
	model.Footer = projectRow(model.Footer)
	return model
}

func payloadAlign(column tabular.Column) Align {
	align := column.Align
	if align == tabular.AlignAuto {
		switch column.Kind {
		case tabular.KindNumber, tabular.KindBytes, tabular.KindPercent, tabular.KindDuration:
			align = tabular.AlignRight
		default:
			align = tabular.AlignLeft
		}
	}
	switch align {
	case tabular.AlignRight:
		return AlignRight
	case tabular.AlignCenter:
		return AlignCenter
	default:
		return AlignLeft
	}
}

func payloadGraph(graph *tabular.GraphHints) *Graph {
	if graph == nil {
		return nil
	}
	return &Graph{Of: graph.Of, Max: graph.Max, Warn: graph.Warn, Critical: graph.Critical}
}

func coreGraph(graph *Graph) *tabular.GraphHints {
	if graph == nil {
		return nil
	}
	return &tabular.GraphHints{Of: graph.Of, Max: graph.Max, Warn: graph.Warn, Critical: graph.Critical}
}

func coreAlign(align Align) tabular.Align {
	switch align {
	case AlignRight:
		return tabular.AlignRight
	case AlignCenter:
		return tabular.AlignCenter
	default:
		return tabular.AlignLeft
	}
}

func coreKind(kind Kind) tabular.Kind {
	if kind == KindText {
		return tabular.KindText
	}
	return tabular.Kind(kind)
}

func payloadRow(values []string, tones [][]Tone, links [][]string, rowIndex int) tabular.Row {
	row := make(tabular.Row, len(values))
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
			row[columnIndex] = tabular.Cell{Text: value, Tone: tabular.Tone(tone), Link: link}
		} else {
			row[columnIndex] = value
		}
	}
	return row
}

func inferKind(model tabular.Table, index int, column tabular.Column) Kind {
	if column.Graph != nil || column.CLI.WidthMin > 0 && column.CLI.WidthMin == column.CLI.WidthMax {
		return KindGraph
	}
	if !model.ColumnIsNumeric(index) {
		statusCount, totalPopulated := 0, 0
		for _, row := range model.Rows {
			if index >= len(row) {
				continue
			}
			cell := strings.ToUpper(strings.TrimSpace(tabular.StripANSI(cellText(row[index]))))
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
		cell := strings.ToLower(strings.TrimSpace(tabular.StripANSI(cellText(row[index]))))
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
	if cell, ok := value.(tabular.Cell); ok {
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
