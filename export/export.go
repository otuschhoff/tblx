package export

import "github.com/otuschhoff/tblx"

type Format = tblx.ExportFormat
type Options = tblx.ExportOptions
type Data = tblx.ExportData
type HTMLTheme = tblx.HTMLTheme

const (
	CSV   Format = tblx.ExportCSV
	JSON  Format = tblx.ExportJSON
	JSONL Format = tblx.ExportJSONL
	HTML  Format = tblx.ExportHTML
	XLSX  Format = tblx.ExportXLSX
)

var Formats = tblx.ExportFormats
var DefaultHTMLTheme = tblx.DefaultHTMLTheme

func Write(model tblx.Table, options Options) error { return tblx.Export(model, options) }
func WriteAll(models []tblx.Table, options Options) error {
	return tblx.ExportTables(models, options)
}
func ResolvePath(value, name string, format Format) string {
	return tblx.ResolveExportPath(value, name, format)
}
func Keys(headers []string) []string { return tblx.ExportKeys(headers) }
