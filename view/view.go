package view

import "github.com/otuschhoff/tabular"

type Options = tabular.ViewOptions

func Apply(model tabular.Table, options Options) (tabular.Table, error) {
	return model.ApplyView(options)
}
func ParseCellNumber(value string) (float64, bool)   { return tabular.ParseCellNumber(value) }
func ParseSortTerm(term string) (string, bool, bool) { return tabular.ParseSortTerm(term) }
func NormalizeColumnName(value string) string        { return tabular.NormalizeColumnName(value) }
