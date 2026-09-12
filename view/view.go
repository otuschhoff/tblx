package view

import "github.com/otuschhoff/tblx"

type Options = tblx.ViewOptions

func Apply(model tblx.Table, options Options) (tblx.Table, error) {
	return model.ApplyView(options)
}
func ParseCellNumber(value string) (float64, bool)   { return tblx.ParseCellNumber(value) }
func ParseSortTerm(term string) (string, bool, bool) { return tblx.ParseSortTerm(term) }
func NormalizeColumnName(value string) string        { return tblx.NormalizeColumnName(value) }
