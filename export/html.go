package export

import (
	"bufio"
	"fmt"
	"html"
	"strings"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/internal/tabledata"
)

// HTMLTheme replaces the default stylesheet with trusted, unescaped CSS.
type HTMLTheme struct{ CSS string }

// DefaultHTMLTheme is used when Options.HTMLTheme is nil. Do not modify it
// concurrently with exports.
var DefaultHTMLTheme = HTMLTheme{
	CSS: "body{margin:24px;background:#101317;color:#e6e9ee;font:14px ui-monospace,SFMono-Regular,Consolas,monospace}" +
		"h1{font-size:18px;margin:0 0 16px;white-space:pre}" +
		"table{border-collapse:collapse;white-space:pre}" +
		"th,td{border:1px solid #39414b;padding:5px 8px}" +
		"th{position:sticky;top:0;background:#212832;color:#eef2f6;text-align:left}" +
		"tbody tr:nth-child(even){background:#171d24}" +
		".numeric{text-align:right}.graph{letter-spacing:0}" +
		".ansi-grey{color:#777}.ansi-white{color:#f5f5f5}.ansi-yellow{color:#f0c674}" +
		".ansi-red{color:#ef5350}.ansi-green{color:#66bb6a}.ansi-cyan{color:#4dd0e1}" +
		".ansi-bold{font-weight:700}.ansi-underline{text-decoration:underline}",
}

func htmlTheme(options Options) HTMLTheme {
	if options.HTMLTheme != nil {
		return *options.HTMLTheme
	}
	return DefaultHTMLTheme
}

func writeHTML(path string, tables []Data, baseName string, theme HTMLTheme) error {
	title := strings.TrimSpace(baseName)
	if title == "" {
		title = defaultExportName
	}
	if len(tables) > 0 && strings.TrimSpace(tables[0].Title) != "" {
		title = tables[0].Title
	}
	err := writeBufferedExport(path, func(writer *bufio.Writer) error {
		var writeErr error
		write := func(parts ...string) {
			for _, part := range parts {
				if writeErr != nil {
					return
				}
				_, writeErr = writer.WriteString(part)
			}
		}
		write("<!doctype html>\n<html lang=\"en\"><head><meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">\n")
		write("<title>", html.EscapeString(strings.ReplaceAll(title, "\n", " ")), "</title><style>", theme.CSS, "</style></head><body>\n")
		for _, data := range tables {
			if strings.TrimSpace(data.Title) != "" {
				write("<h1>", html.EscapeString(data.Title), "</h1>\n")
			}
			write("<table><thead><tr>")
			for index, header := range data.Headers {
				write("<th", htmlCellClass(data, index), ">", html.EscapeString(header), "</th>")
			}
			write("</tr></thead><tbody>\n")
			for _, row := range data.RawRows {
				write("<tr>")
				for index := range data.Headers {
					write("<td", htmlCellClass(data, index), ">", tblx.ANSIToHTML(cell(row, index)), "</td>")
				}
				if writeErr != nil {
					return writeErr
				}
				write("</tr>\n")
			}
			write("</tbody></table>\n")
		}
		write("</body></html>\n")
		return writeErr
	})
	if err != nil {
		return fmt.Errorf("write HTML export %q: %w", path, err)
	}
	return nil
}

func htmlCellClass(data Data, index int) string {
	if index >= len(data.Columns) {
		return ""
	}
	column := data.Columns[index]
	isLegacyFixedGraph := column.Kind == tblx.KindText && column.CLI.WidthMin > 0 && column.CLI.WidthMin == column.CLI.WidthMax
	if column.Kind == tblx.KindGraph || column.Graph != nil || isLegacyFixedGraph {
		return " class=\"graph\""
	}
	if tabledata.EffectiveAlign(column) == tblx.AlignRight {
		return " class=\"numeric\""
	}
	return ""
}
