package tblx

import (
	"fmt"
	"time"
)

type Kind string

const (
	KindText     Kind = ""
	KindNumber   Kind = "number"
	KindBytes    Kind = "bytes"
	KindPercent  Kind = "percent"
	KindDuration Kind = "duration"
	KindDate     Kind = "date"
	KindStatus   Kind = "status"
	KindGraph    Kind = "graph"
)

type Align int

const (
	AlignAuto Align = iota
	AlignLeft
	AlignRight
	AlignCenter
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

type GUIColumnHints struct {
	HiddenByDefault bool
	Filterable      *bool
	Sortable        *bool
}
type CLIColumnHints struct {
	AlignHeader Align
	WidthMin    int
	WidthMax    int
}
type ExportColumnHints struct {
	NumberFormat string
	DataBar      bool
	Width        float64
}
type GraphHints struct {
	Of       string
	Max      float64
	Warn     float64
	Critical float64
	Width    int
}
type Cell struct {
	Value     any
	Text      string
	Tone      Tone
	Bold      bool
	Underline bool
	Link      string
}

func (cell Cell) TextValue() string {
	if cell.Text != "" {
		return cell.Text
	}
	if cell.Value == nil {
		return ""
	}
	switch value := cell.Value.(type) {
	case time.Time:
		return value.Format("2006-01-02 15:04:05")
	case time.Duration:
		return value.String()
	default:
		return fmt.Sprint(value)
	}
}

type (
	Row           []any
	CLITableHints struct{ Style string }
	GUITableHints struct {
		PageSize    int
		IssueColumn string
	}
)

type ExportTableHints struct {
	BaseName  string
	SheetName string
}
type Table struct {
	Title   string
	Columns []Column
	Rows    []Row
	Footer  Row
	RowTone func(Row) Tone
	CLI     CLITableHints
	GUI     GUITableHints
	Export  ExportTableHints
}

func isSeparatorRow(row Row) bool {
	return IsSeparatorRow(row)
}

func cellText(value any) string {
	if cell, ok := value.(Cell); ok {
		return cell.TextValue()
	}
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}
