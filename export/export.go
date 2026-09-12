package export

import "github.com/otuschhoff/tabular"

type Format = tabular.ExportFormat
type Options = tabular.ExportOptions
type Data = tabular.ExportData
type HTMLTheme = tabular.HTMLTheme

const (
	CSV   Format = tabular.ExportCSV
	JSON  Format = tabular.ExportJSON
	JSONL Format = tabular.ExportJSONL
	HTML  Format = tabular.ExportHTML
	XLSX  Format = tabular.ExportXLSX
)

var Formats = tabular.ExportFormats
var DefaultHTMLTheme = tabular.DefaultHTMLTheme

func Write(model tabular.Table, options Options) error { return tabular.ExportTable(model, options) }
func WriteAll(models []tabular.Table, options Options) error {
	return tabular.ExportTableModels(models, options)
}
func ResolvePath(value, name string, format Format) string {
	return tabular.ResolveExportPath(value, name, format)
}
func Keys(headers []string) []string { return tabular.ExportKeys(headers) }
