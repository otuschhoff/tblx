// Package compat adapts go-pretty rows and row styling to the tblx model.
package compat

import (
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"

	"github.com/otuschhoff/tblx"
)

// FromPrettyRows allocates a new outer slice but shares each row's storage.
func FromPrettyRows(rows []table.Row) []tblx.Row {
	result := make([]tblx.Row, len(rows))
	for index, row := range rows {
		result[index] = tblx.Row(row)
	}
	return result
}

// RowPainterAdapter converts a painter to a semantic tone callback. A nil painter
// returns nil; otherwise the callback passes the row's storage to the painter unchanged.
func RowPainterAdapter(painter func(table.Row) text.Colors) func(tblx.Row) tblx.Tone {
	if painter == nil {
		return nil
	}
	return func(row tblx.Row) tblx.Tone {
		return ToneFromColors(painter(table.Row(row)))
	}
}

// ToneFromColors returns the first supported color's tone, or tblx.ToneDefault.
func ToneFromColors(colors text.Colors) tblx.Tone {
	for _, color := range colors {
		switch color {
		case text.FgHiBlack:
			return tblx.ToneMuted
		case text.FgGreen:
			return tblx.ToneSuccess
		case text.FgRed:
			return tblx.ToneCritical
		case text.FgYellow:
			return tblx.ToneWarning
		case text.FgCyan:
			return tblx.ToneInfo
		case text.Bold, text.Underline, text.FgHiWhite:
			return tblx.ToneEmphasis
		default:
			continue
		}
	}
	return tblx.ToneDefault
}
