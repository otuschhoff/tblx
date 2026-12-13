// Package guimodel defines the versioned table payload consumed by GUI clients.
package guimodel

import (
	"math"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/tabledata"
)

//go:generate go run ./internal/generate

// Version is the current wire version produced by PayloadFor.
const Version = 1

// Align is a resolved horizontal alignment in the wire format.
type Align string

// Supported wire alignments.
const (
	AlignLeft   Align = "left"
	AlignRight  Align = "right"
	AlignCenter Align = "center"
)

// Kind is a column's resolved data kind in the wire format.
type Kind string

// Supported wire kinds.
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

// Tone is a semantic cell style in the wire format.
type Tone string

// Supported wire tones. ToneDefault requests no semantic style.
const (
	ToneDefault  Tone = ""
	ToneMuted    Tone = "muted"
	ToneEmphasis Tone = "emphasis"
	ToneInfo     Tone = "info"
	ToneSuccess  Tone = "success"
	ToneWarning  Tone = "warning"
	ToneCritical Tone = "critical"
)

// Graph describes a graph column's source key, scale, and thresholds.
type Graph struct {
	Of       string  `json:"of,omitempty"`
	Max      float64 `json:"max,omitempty"`
	Warn     float64 `json:"warn,omitempty"`
	Critical float64 `json:"critical,omitempty"`
}

// Column is the wire description of an included table column.
type Column struct {
	Key             string `json:"key"`
	Header          string `json:"header"`
	Align           Align  `json:"align"`
	Kind            Kind   `json:"kind"`
	HiddenByDefault bool   `json:"hiddenByDefault,omitempty"`
	Graph           *Graph `json:"graph,omitempty"`
}

// Stats describes the payload's data rows, excluding the footer and separators.
type Stats struct {
	TotalRows int `json:"totalRows"`
}

// Payload is a versioned GUI projection with optional cell metadata parallel to Rows.
// Use PayloadFor to produce a v1 payload; the zero value is not a valid wire payload.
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

// PayloadFor creates a v1 payload with independent slices and graph metadata.
// It converts included cells to plain display text, skips hidden columns and separators,
// normalizes invalid UTF-8 in links, strips executable browser link schemes
// (javascript:, vbscript:, and data:), and resolves row tones during projection.
// It does not retain typed values, callbacks, or presentation hints that the wire format cannot represent.
func PayloadFor(model tblx.Table) Payload {
	model, rowTones := visibleTable(model)
	headers := tabledata.Headers(model.Columns)
	columns := payloadColumns(model, headers, tabledata.Keys(headers, model.Columns))
	rows := payloadMatrix[string](len(model.Rows), len(columns))
	for index, row := range model.Rows {
		fillPlainRow(rows[index], row)
	}
	toneRows, linkRows := payloadCellMetadata(model, rowTones)

	var footer []string
	if len(model.Footer) > 0 {
		footer = make([]string, len(columns))
		fillPlainRow(footer, model.Footer)
	} else if len(rows) == 0 {
		rows = nil
	}
	return Payload{Version: Version, Title: tblx.StripANSI(model.Title), Columns: columns, Rows: rows, Footer: footer, Stats: Stats{TotalRows: len(rows)}, CellTones: toneRows, CellLinks: linkRows}
}

func fillPlainRow(values []string, row tblx.Row) {
	for index, value := range row {
		values[index] = tblx.StripANSI(tabledata.Text(value))
	}
}

func payloadCellMetadata(model tblx.Table, rowTones []tblx.Tone) ([][]Tone, [][]string) {
	var tones [][]Tone
	var links [][]string
	for rowIndex, row := range model.Rows {
		rowTone := ToneDefault
		if rowTones != nil {
			rowTone = payloadTone(rowTones[rowIndex])
		}
		for columnIndex := range model.Columns {
			tone, link := cellMetadata(row, columnIndex, rowTone)
			setMetadata(&tones, len(model.Rows), len(model.Columns), rowIndex, columnIndex, tone)
			setMetadata(&links, len(model.Rows), len(model.Columns), rowIndex, columnIndex, link)
		}
	}
	return tones, links
}

func cellMetadata(row tblx.Row, index int, fallback Tone) (Tone, string) {
	if index < len(row) {
		if cell, ok := row[index].(tblx.Cell); ok {
			link := sanitizeCellLink(cell.Link)
			if tone := payloadTone(cell.Tone); tone != ToneDefault {
				return tone, link
			}
			return fallback, link
		}
	}
	return fallback, ""
}

func sanitizeCellLink(link string) string {
	if link == "" {
		return ""
	}
	link = tabledata.ValidUTF8(link)
	if hasUnsafeLinkScheme(link) {
		return ""
	}
	return link
}

func hasUnsafeLinkScheme(link string) bool {
	var scheme [len("javascript")]byte
	length := 0
	for index := range len(link) {
		ch := link[index]
		if ch <= ' ' {
			continue
		}
		if ch == ':' {
			switch string(scheme[:length]) {
			case "javascript", "vbscript", "data":
				return true
			default:
				return false
			}
		}
		if ch == '/' || ch == '?' || ch == '#' || length == len(scheme) {
			return false
		}
		if ch >= 'A' && ch <= 'Z' {
			ch += 'a' - 'A'
		}
		scheme[length] = ch
		length++
	}
	return false
}

func setMetadata[Value ~string](matrix *[][]Value, height, width, row, column int, value Value) {
	if value == "" {
		return
	}
	if *matrix == nil {
		*matrix = payloadMatrix[Value](height, width)
	}
	(*matrix)[row][column] = value
}

func payloadMatrix[Value ~string](height, width int) [][]Value {
	rows := make([][]Value, height)
	cells := make([]Value, height*width)
	for index := range rows {
		end := (index + 1) * width
		rows[index] = cells[end-width : end : end]
	}
	return rows
}

// Table reconstructs a display-oriented table without validating the payload or its version.
// The conversion cannot restore typed values, hidden columns, separators, callbacks,
// or presentation hints omitted by PayloadFor. Retained tones and links become cell metadata.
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
	var footer tblx.Row
	if len(payload.Footer) > 0 {
		footer = make(tblx.Row, len(payload.Footer))
		for index, value := range payload.Footer {
			footer[index] = value
		}
	}
	return tblx.Table{Title: payload.Title, Columns: columns, Rows: rows, Footer: footer}
}

// Table is the function form of [Payload.Table], with the same lossy conversion.
func Table(payload Payload) tblx.Table { return payload.Table() }

func visibleTable(model tblx.Table) (tblx.Table, []tblx.Tone) {
	if canReadPayloadRowsDirectly(model) {
		return model, nil
	}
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
		for index, source := range visible {
			if source < len(row) {
				projected[index] = row[source]
			} else {
				projected[index] = ""
			}
		}
		return projected
	}
	rows := make([]tblx.Row, 0, len(model.Rows))
	var rowTones []tblx.Tone
	if model.RowTone != nil {
		rowTones = make([]tblx.Tone, 0, len(model.Rows))
	}
	for _, row := range model.Rows {
		if !tblx.IsSeparatorRow(row) {
			if model.RowTone != nil {
				rowTones = append(rowTones, model.RowTone(row))
			}
			rows = append(rows, projectRow(row))
		}
	}
	model.Columns = columns
	model.Rows = rows
	model.Footer = projectRow(model.Footer)
	model.RowTone = nil
	return model, rowTones
}

func canReadPayloadRowsDirectly(model tblx.Table) bool {
	width := len(model.Columns)
	if model.RowTone != nil || len(model.Footer) != 0 && len(model.Footer) != width {
		return false
	}
	for _, column := range model.Columns {
		if column.Hidden {
			return false
		}
	}
	for _, row := range model.Rows {
		if len(row) != width || tblx.IsSeparatorRow(row) {
			return false
		}
	}
	return true
}

func payloadColumns(model tblx.Table, headers, keys []string) []Column {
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
			Header:          headers[index],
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
	switch tabledata.ResolveAlign(align, coreKind(kind)) {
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
		Of:       tabledata.ValidUTF8(graph.Of),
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
			link = sanitizeCellLink(links[rowIndex][columnIndex])
		}
		if tone != ToneDefault || link != "" {
			row[columnIndex] = tblx.Cell{Text: value, Tone: tblx.Tone(tone), Link: link}
		} else {
			row[columnIndex] = value
		}
	}
	return row
}
