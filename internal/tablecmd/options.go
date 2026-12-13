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

// Supported export format tokens shared by export and Cobra adapters.
const (
	CSV   = "csv"
	JSON  = "json"
	JSONL = "jsonl"
	HTML  = "html"
	XLSX  = "xlsx"
)

// FormatTarget selects the option field corresponding to format, or nil if unsupported.
func FormatTarget(format string, csv, json, jsonl, html, xlsx *string) *string {
	switch format {
	case CSV:
		return csv
	case JSON:
		return json
	case JSONL:
		return jsonl
	case HTML:
		return html
	case XLSX:
		return xlsx
	default:
		return nil
	}
}
