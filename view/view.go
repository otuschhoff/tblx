// Package view forwards view operations to the renderer-neutral table model.
package view

import "github.com/otuschhoff/tblx"

// Options is the shared view configuration. See [tblx.ViewOptions].
type Options = tblx.ViewOptions

// ErrUnknownColumn matches unknown-column errors returned by [Apply].
var ErrUnknownColumn = tblx.ErrUnknownColumn

// Apply forwards to [tblx.Table.ApplyView], with the same ownership and error behavior.
func Apply(model tblx.Table, options Options) (tblx.Table, error) {
	return model.ApplyView(options)
}

// ParseCellNumber parses display numbers using the rules of [tblx.ParseCellNumber].
func ParseCellNumber(value string) (float64, bool) { return tblx.ParseCellNumber(value) }

// ParseSortTerm uses the same syntax and return values as [tblx.ParseSortTerm].
func ParseSortTerm(term string) (string, bool, bool) { return tblx.ParseSortTerm(term) }

// NormalizeColumnName applies the same normalization as view column selection.
func NormalizeColumnName(value string) string { return tblx.NormalizeColumnName(value) }
