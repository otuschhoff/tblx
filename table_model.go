package tblx

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Kind describes a column's data for sorting, alignment, and presentation.
type Kind string

// Column kinds accepted by the table model. The zero value leaves the kind unspecified.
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

// Align controls horizontal alignment. Its zero value lets the renderer decide.
type Align int

// Supported horizontal alignments.
const (
	AlignAuto Align = iota
	AlignLeft
	AlignRight
	AlignCenter
)

// Tone is a semantic styling hint. Renderers choose how to display it.
type Tone string

// Supported tones. ToneDefault leaves styling to the renderer or enclosing row.
const (
	ToneDefault  Tone = ""
	ToneMuted    Tone = "muted"
	ToneEmphasis Tone = "emphasis"
	ToneInfo     Tone = "info"
	ToneSuccess  Tone = "success"
	ToneWarning  Tone = "warning"
	ToneCritical Tone = "critical"
)

// GUIColumnHints controls GUI visibility and interaction. Nil options leave client defaults in place.
// Filterable and Sortable are advisory hints for downstream consumers and are omitted from v1 wire payloads.
type GUIColumnHints struct {
	HiddenByDefault bool
	Filterable      *bool
	Sortable        *bool
}

// CLIColumnHints overrides terminal header alignment and column width constraints.
type CLIColumnHints struct {
	AlignHeader Align
	WidthMin    int
	WidthMax    int
	SoftWrap    bool
}

// ExportColumnHints customizes presentation in export formats that support it.
// Width overrides XLSX column width when positive; NumberFormat and DataBar are
// advisory hints for downstream exporters.
type ExportColumnHints struct {
	NumberFormat string
	DataBar      bool
	Width        float64
}

// GraphHints describes a graph column's source key, scale, thresholds, and display width.
// Width is an advisory hint for downstream renderers and is omitted from v1 wire payloads.
type GraphHints struct {
	Of       string
	Max      float64
	Warn     float64
	Critical float64
	Width    int
}

// Span is a styled inline text fragment inside a Cell.
// Renderers style each span independently when rich output is enabled and
// concatenate their Text in plain or tabular exports.
type Span struct {
	Text      string
	Tone      Tone
	Bold      bool
	Underline bool
}

// Cell separates the typed Value used for sorting from its optional display Text,
// inline Spans, and styling. A zero Cell displays an empty string.
// Link holds a reference URI or identifier; GUI projection strips executable
// browser schemes (javascript:, vbscript:, and data:).
type Cell struct {
	Value     any
	Text      string
	Spans     []Span
	Tone      Tone
	Bold      bool
	Underline bool
	Link      string
}

// StyledCell builds a text Cell with a semantic Tone.
func StyledCell(text string, tone Tone) Cell {
	return Cell{Text: text, Tone: tone}
}

// SpanCell builds a Cell composed of independently styled inline Spans.
func SpanCell(spans ...Span) Cell {
	return Cell{Spans: spans}
}

// TextValue returns nonempty Text when supplied, concatenated Spans when present,
// otherwise a display string for Value.
func (cell Cell) TextValue() string {
	if cell.Text != "" {
		return cell.Text
	}
	if len(cell.Spans) > 0 {
		total := 0
		for _, span := range cell.Spans {
			total += len(span.Text)
		}
		var out strings.Builder
		out.Grow(total)
		for _, span := range cell.Spans {
			out.WriteString(span.Text)
		}
		return out.String()
	}
	return formatScalar(cell.Value)
}

type (
	// Row holds positional cell values. Use SeparatorRow to mark a separator.
	Row []any
	// CLITableHints selects presentation for terminal rendering.
	// Style accepts [Style] values (such as [StyleDefault] or [StyleRounded]).
	CLITableHints struct {
		Style      string
		HideHeader bool
	}
	// GUITableHints supplies advisory pagination and issue-column preferences to
	// downstream GUI consumers; these hints are omitted from v1 wire payloads.
	GUITableHints struct {
		PageSize    int
		IssueColumn string
	}
)

// ExportTableHints supplies fallback names for exported files and workbook sheets
// when the caller does not specify an explicit option override.
type ExportTableHints struct {
	BaseName  string
	SheetName string
}

// Table describes renderer-neutral tabular data. The zero value is an empty table.
// A Table value copy shares its slices and referenced values. Do not mutate them while
// a renderer, exporter, or callback is reading them.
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

func formatScalar(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case uint:
		return strconv.FormatUint(uint64(typed), 10)
	case uint64:
		return strconv.FormatUint(typed, 10)
	case bool:
		return strconv.FormatBool(typed)
	case time.Time:
		return typed.Format(time.DateTime)
	case time.Duration:
		return typed.String()
	default:
		return fmt.Sprint(value)
	}
}

func cellText(value any) string {
	if cell, ok := value.(Cell); ok {
		return cell.TextValue()
	}
	return formatScalar(value)
}
