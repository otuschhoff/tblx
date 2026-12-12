// Package tabledata shares display projection rules between table adapters.
package tabledata

import (
	"fmt"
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
	if column.Align != tblx.AlignAuto {
		return column.Align
	}
	switch column.Kind {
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
		return fmt.Sprint(value)
	}
}

// StyledCell applies a typed cell's terminal styles to its formatted text.
// When Cell.Spans is populated and Cell.Text is empty, each span is styled
// independently (inheriting the cell's Tone/Bold/Underline when unset).
func StyledCell(cell tblx.Cell, text string) string {
	if len(cell.Spans) > 0 && cell.Text == "" {
		var out strings.Builder
		out.Grow(len(text))
		for _, span := range cell.Spans {
			if span.Text == "" {
				continue
			}
			tone := span.Tone
			if tone == tblx.ToneDefault {
				tone = cell.Tone
			}
			out.WriteString(applyTextStyle(span.Text, tone, span.Bold || cell.Bold, span.Underline || cell.Underline))
		}
		return out.String()
	}
	return applyTextStyle(text, cell.Tone, cell.Bold, cell.Underline)
}

func applyTextStyle(text string, tone tblx.Tone, bold, underline bool) string {
	if tone == tblx.ToneEmphasis {
		return sgr.Emphasize(text)
	}
	var prefix strings.Builder
	if bold {
		prefix.WriteString(sgr.Bold)
	}
	if underline {
		prefix.WriteString(sgr.Underline)
	}
	switch tone {
	case tblx.ToneMuted:
		prefix.WriteString(sgr.Grey)
	case tblx.ToneInfo:
		prefix.WriteString(sgr.Cyan)
	case tblx.ToneSuccess:
		prefix.WriteString(sgr.Green)
	case tblx.ToneWarning:
		prefix.WriteString(sgr.Yellow)
	case tblx.ToneCritical:
		prefix.WriteString(sgr.Red)
	case tblx.ToneDefault, tblx.ToneEmphasis:
	}
	if prefix.Len() == 0 {
		return text
	}
	return prefix.String() + text + sgr.Reset
}
