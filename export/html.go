package export

import (
	"fmt"
	"html"
	"os"
	"strings"

	"github.com/otuschhoff/tblx"
)

// HTMLTheme replaces the default stylesheet with trusted, unescaped CSS.
type HTMLTheme struct{ CSS string }

// DefaultHTMLTheme is used when Options.HTMLTheme is nil. Do not modify it
// concurrently with exports.
var DefaultHTMLTheme = HTMLTheme{CSS: "body{margin:24px;background:#101317;color:#e6e9ee;font:14px ui-monospace,SFMono-Regular,Consolas,monospace}" + "h1{font-size:18px;margin:0 0 16px;white-space:pre}" + "table{border-collapse:collapse;white-space:pre}" + "th,td{border:1px solid #39414b;padding:5px 8px}" + "th{position:sticky;top:0;background:#212832;color:#eef2f6;text-align:left}" + "tbody tr:nth-child(even){background:#171d24}" + ".numeric{text-align:right}.graph{letter-spacing:0}" + ".ansi-grey{color:#777}.ansi-white{color:#f5f5f5}.ansi-yellow{color:#f0c674}" + ".ansi-red{color:#ef5350}.ansi-green{color:#66bb6a}.ansi-cyan{color:#4dd0e1}" + ".ansi-bold{font-weight:700}.ansi-underline{text-decoration:underline}"}

func htmlTheme(options Options) HTMLTheme {
	if options.HTMLTheme != nil {
		return *options.HTMLTheme
	}
	return DefaultHTMLTheme
}

func writeHTML(path string, tables []Data, baseName string, theme HTMLTheme) error {
	title := strings.TrimSpace(baseName)
	if title == "" {
		title = "table"
	}
	if len(tables) > 0 && strings.TrimSpace(tables[0].Title) != "" {
		title = tables[0].Title
	}
	var document strings.Builder
	document.WriteString("<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">\n")
	document.WriteString("<title>" + html.EscapeString(strings.ReplaceAll(title, "\n", " ")) + "</title><style>" + theme.CSS + "</style></head><body>\n")
	for _, data := range tables {
		if strings.TrimSpace(data.Title) != "" {
			document.WriteString("<h1>" + html.EscapeString(data.Title) + "</h1>\n")
		}
		document.WriteString("<table><thead><tr>")
		for index, header := range data.Headers {
			document.WriteString("<th" + htmlCellClass(data, index) + ">" + html.EscapeString(header) + "</th>")
		}
		document.WriteString("</tr></thead><tbody>\n")
		for _, row := range data.RawRows {
			document.WriteString("<tr>")
			for index := range data.Headers {
				document.WriteString("<td" + htmlCellClass(data, index) + ">" + tblx.ANSIToHTML(cell(row, index)) + "</td>")
			}
			document.WriteString("</tr>\n")
		}
		document.WriteString("</tbody></table>\n")
	}
	document.WriteString("</body></html>\n")
	if err := os.WriteFile(path, []byte(document.String()), 0o644); err != nil {
		return fmt.Errorf("write HTML export %q: %w", path, err)
	}
	return nil
}

func htmlCellClass(data Data, index int) string {
	if index >= len(data.Columns) {
		return ""
	}
	column := data.Columns[index]
	if column.CLI.WidthMin > 0 && column.CLI.WidthMin == column.CLI.WidthMax {
		return " class=\"graph\""
	}
	if effectiveAlign(column) == tblx.AlignRight {
		return " class=\"numeric\""
	}
	return ""
}

func effectiveAlign(column tblx.Column) tblx.Align {
	if column.Align != tblx.AlignAuto {
		return column.Align
	}
	switch column.Kind {
	case tblx.KindNumber, tblx.KindBytes, tblx.KindPercent, tblx.KindDuration:
		return tblx.AlignRight
	default:
		return tblx.AlignLeft
	}
}
