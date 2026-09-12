package compat

import (
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/otuschhoff/tabular"
)

func FromSpec(spec tabular.Spec) tabular.Table { return tabular.FromSpec(spec) }
func FromPrettyRows(rows []table.Row) []tabular.Row {
	result := make([]tabular.Row, len(rows))
	for index, row := range rows {
		result[index] = tabular.Row(row)
	}
	return result
}
func ToneColors(tone tabular.Tone) text.Colors       { return tabular.ToneColors(tone) }
func ToneFromColors(colors text.Colors) tabular.Tone { return tabular.ToneFromColors(colors) }
