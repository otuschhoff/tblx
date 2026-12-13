// Package tabledata shares display projection rules between table adapters.
package tabledata

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/sgr"
)

var keyPattern = regexp.MustCompile(`[^a-z0-9]+`)

const (
	keySeparator         = "_"
	columnKeyPrefix      = "column_"
	firstCollisionSuffix = 2
)

type keyAllocator map[string]int

func (used keyAllocator) reserve(key string) bool {
	if used[key] != 0 {
		return false
	}
	used[key] = firstCollisionSuffix
	return true
}

func (used keyAllocator) claim(base string) string {
	if used.reserve(base) {
		return base
	}
	for suffix := used[base]; ; suffix++ {
		key := base + keySeparator + strconv.Itoa(suffix)
		if used.reserve(key) {
			used[base] = suffix + 1
			return key
		}
	}
}

// Keys returns unique keys for headers, preferring explicit column keys.
func Keys(headers []string, columns []tblx.Column, reserved ...string) []string {
	keys := make([]string, len(headers))
	used := make(keyAllocator, len(headers)+len(reserved))
	for _, key := range reserved {
		used.reserve(key)
	}
	for index, column := range columns {
		if key := ValidUTF8(column.Key); key != "" && used.reserve(key) {
			keys[index] = key
		}
	}
	for index, column := range columns {
		if keys[index] == "" && column.Key != "" {
			keys[index] = used.claim(ValidUTF8(column.Key))
		}
	}
	for index, header := range headers {
		if keys[index] != "" {
			continue
		}
		base := strings.Trim(keyPattern.ReplaceAllString(strings.ToLower(strings.TrimSpace(header)), keySeparator), keySeparator)
		if base == "" {
			base = columnKeyPrefix + strconv.Itoa(index+1)
		}
		keys[index] = used.claim(base)
	}
	return keys
}

// ValidUTF8 normalizes invalid UTF-8 consistently for keys and references.
func ValidUTF8(value string) string { return strings.ToValidUTF8(value, "\uFFFD") }

// Headers returns the columns' display headers without SGR styling.
func Headers(columns []tblx.Column) []string {
	headers := make([]string, len(columns))
	for index, column := range columns {
		headers[index] = tblx.StripANSI(column.Header)
	}
	return headers
}

// EffectiveAlign resolves automatic alignment for the column's declared kind.
func EffectiveAlign(column tblx.Column) tblx.Align {
	return ResolveAlign(column.Align, column.Kind)
}

// ResolveAlign resolves automatic alignment for the given explicit alignment and kind.
func ResolveAlign(align tblx.Align, kind tblx.Kind) tblx.Align {
	if align != tblx.AlignAuto {
		return align
	}
	switch kind {
	case tblx.KindNumber, tblx.KindBytes, tblx.KindPercent, tblx.KindDuration:
		return tblx.AlignRight
	default:
		return tblx.AlignLeft
	}
}

// Text returns display text, using empty text for nil.
func Text(value any) string {
	switch cell := value.(type) {
	case nil:
		return ""
	case string:
		return cell
	case tblx.Cell:
		return cell.TextValue()
	default:
		return (tblx.Cell{Value: value}).TextValue()
	}
}

// RawText formats value like Text, preserving "<nil>" for untyped nil cells.
func RawText(value any) string {
	if value == nil {
		return "<nil>"
	}
	return Text(value)
}

// StyledCell applies a typed cell's terminal styles to its formatted text.
// When Cell.Spans is populated and Cell.Text is empty, each span is styled
// independently (inheriting the cell's Tone/Bold/Underline when unset).
func StyledCell(cell tblx.Cell, text string) string {
	if len(cell.Spans) > 0 && cell.Text == "" {
		total := 0
		hasStyle := false
		for _, span := range cell.Spans {
			if span.Text == "" {
				continue
			}
			tone, bold, underline := spanStyle(cell, span)
			segLen := styledSegmentLen(len(span.Text), tone, bold, underline)
			if segLen != len(span.Text) {
				hasStyle = true
			}
			total += segLen
		}
		if !hasStyle {
			return text
		}
		var out strings.Builder
		out.Grow(total)
		for _, span := range cell.Spans {
			if span.Text == "" {
				continue
			}
			tone, bold, underline := spanStyle(cell, span)
			writeStyledSegment(&out, span.Text, tone, bold, underline)
		}
		return out.String()
	}
	return applyTextStyle(text, cell.Tone, cell.Bold, cell.Underline)
}

func spanStyle(cell tblx.Cell, span tblx.Span) (tblx.Tone, bool, bool) {
	tone := span.Tone
	if tone == tblx.ToneDefault {
		tone = cell.Tone
	}
	return tone, span.Bold || cell.Bold, span.Underline || cell.Underline
}

func applyTextStyle(text string, tone tblx.Tone, bold, underline bool) string {
	if tone == tblx.ToneEmphasis {
		return sgr.Emphasize(text)
	}
	seq := toneSequence(tone)
	if !bold && !underline {
		if seq == "" {
			return text
		}
		return seq + text + sgr.Reset
	}
	var out strings.Builder
	out.Grow(styledSegmentLen(len(text), tone, bold, underline))
	writeStyledSegment(&out, text, tone, bold, underline)
	return out.String()
}

func toneSequence(tone tblx.Tone) string {
	switch tone {
	case tblx.ToneMuted:
		return sgr.Grey
	case tblx.ToneInfo:
		return sgr.Cyan
	case tblx.ToneSuccess:
		return sgr.Green
	case tblx.ToneWarning:
		return sgr.Yellow
	case tblx.ToneCritical:
		return sgr.Red
	default:
		return ""
	}
}

func styledSegmentLen(textLen int, tone tblx.Tone, bold, underline bool) int {
	if tone == tblx.ToneEmphasis {
		return len(sgr.Bold) + len(sgr.Underline) + len(sgr.White) + textLen + len(sgr.Reset)
	}
	prefixLen := len(toneSequence(tone))
	if bold {
		prefixLen += len(sgr.Bold)
	}
	if underline {
		prefixLen += len(sgr.Underline)
	}
	if prefixLen == 0 {
		return textLen
	}
	return prefixLen + textLen + len(sgr.Reset)
}

func writeStyledSegment(out *strings.Builder, text string, tone tblx.Tone, bold, underline bool) {
	if tone == tblx.ToneEmphasis {
		out.WriteString(sgr.Bold)
		out.WriteString(sgr.Underline)
		out.WriteString(sgr.White)
		out.WriteString(text)
		out.WriteString(sgr.Reset)
		return
	}
	seq := toneSequence(tone)
	if !bold && !underline && seq == "" {
		out.WriteString(text)
		return
	}
	if bold {
		out.WriteString(sgr.Bold)
	}
	if underline {
		out.WriteString(sgr.Underline)
	}
	out.WriteString(seq)
	out.WriteString(text)
	out.WriteString(sgr.Reset)
}
