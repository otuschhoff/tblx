package compat

import (
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/otuschhoff/tabular"
)

func FromPrettyRows(rows []table.Row) []tabular.Row {
	result := make([]tabular.Row, len(rows))
	for index, row := range rows {
		result[index] = tabular.Row(row)
	}
	return result
}
func RowPainterAdapter(painter func(table.Row) text.Colors) func(tabular.Row) tabular.Tone {
	if painter == nil {
		return nil
	}
	return func(row tabular.Row) tabular.Tone {
		return tabular.ToneFromColors(painter(table.Row(row)))
	}
}
