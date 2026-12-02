// Package tablecmd defines option tokens shared by the model and CLI adapters.
package tablecmd

const (
	// Sort names the sort flag.
	Sort = "sort"
	// HideColumn names the column hiding flag.
	HideColumn = "hide-col"
	// OrderColumn names the column ordering flag.
	OrderColumn = "order-col"
	// AutomaticPath asks the export adapter to generate a filename.
	AutomaticPath = "auto"
)
