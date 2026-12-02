package export

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"github.com/otuschhoff/tblx"
	"github.com/xuri/excelize/v2"
)

type Format string

const (
	CSV   Format = "csv"
	JSON  Format = "json"
	JSONL Format = "jsonl"
	HTML  Format = "html"
	XLSX  Format = "xlsx"
)

// Formats controls the order of supported formats for exports and export flags.
// Unsupported entries are ignored. Do not modify Formats during concurrent use.
var Formats = []Format{CSV, JSON, JSONL, HTML, XLSX}

func (format Format) FlagName() string { return "output-" + string(format) }
func (format Format) Usage() string {
	switch format {
	case CSV:
		return "Write a CSV export, optionally to the specified path"
	case JSON:
		return "Write a JSON export, optionally to the specified path"
	case JSONL:
		return "Write a JSON Lines export, optionally to the specified path"
	case HTML:
		return "Write a styled standalone HTML export, optionally to the specified path"
	case XLSX:
		return "Write an XLSX export, optionally to the specified path"
	default:
		return "Write an export, optionally to the specified path"
	}
}

type Options struct {
	BaseName  string
	CSV       string
	JSON      string
	JSONL     string
	HTML      string
	XLSX      string
	HTMLTheme *HTMLTheme
}

type HTMLTheme struct{ CSS string }

var DefaultHTMLTheme = HTMLTheme{CSS: "body{margin:24px;background:#101317;color:#e6e9ee;font:14px ui-monospace,SFMono-Regular,Consolas,monospace}" + "h1{font-size:18px;margin:0 0 16px;white-space:pre}" + "table{border-collapse:collapse;white-space:pre}" + "th,td{border:1px solid #39414b;padding:5px 8px}" + "th{position:sticky;top:0;background:#212832;color:#eef2f6;text-align:left}" + "tbody tr:nth-child(even){background:#171d24}" + ".numeric{text-align:right}.graph{letter-spacing:0}" + ".ansi-grey{color:#777}.ansi-white{color:#f5f5f5}.ansi-yellow{color:#f0c674}" + ".ansi-red{color:#ef5350}.ansi-green{color:#66bb6a}.ansi-cyan{color:#4dd0e1}" + ".ansi-bold{font-weight:700}.ansi-underline{text-decoration:underline}"}

func (options Options) Requested() []Format {
	var formats []Format
	for _, request := range requestedExports(options) {
		formats = append(formats, request.format)
	}
	return formats
}

type Data struct {
	Title   string
	Headers []string
	Keys    []string
	Rows    [][]string
	RawRows [][]string
	Columns []tblx.Column
}

var keyPattern = regexp.MustCompile(`[^a-z0-9]+`)

func Keys(headers []string) []string { return columnKeys(headers, nil) }

type keyAllocator map[string]int

func (used keyAllocator) reserve(key string) bool {
	if used[key] != 0 {
		return false
	}
	used[key] = 2
	return true
}

func (used keyAllocator) claim(base string) string {
	if used.reserve(base) {
		return base
	}
	for suffix := used[base]; ; suffix++ {
		key := fmt.Sprintf("%s_%d", base, suffix)
		if used.reserve(key) {
			used[base] = suffix + 1
			return key
		}
	}
}

func columnKeys(headers []string, columns []tblx.Column, reserved ...string) []string {
	keys := make([]string, len(headers))
	used := make(keyAllocator, len(headers)+len(reserved))
	for _, key := range reserved {
		used.reserve(key)
	}
	for index, column := range columns {
		if key := strings.ToValidUTF8(column.Key, "\uFFFD"); key != "" && used.reserve(key) {
			keys[index] = key
		}
	}
	for index, column := range columns {
		if keys[index] == "" && column.Key != "" {
			keys[index] = used.claim(strings.ToValidUTF8(column.Key, "\uFFFD"))
		}
	}
	for index, header := range headers {
		if keys[index] != "" {
			continue
		}
		base := strings.Trim(keyPattern.ReplaceAllString(strings.ToLower(strings.TrimSpace(header)), "_"), "_")
		if base == "" {
			base = fmt.Sprintf("column_%d", index+1)
		}
		keys[index] = used.claim(base)
	}
	return keys
}

func DataFor(model tblx.Table) Data {
	visible := make([]int, 0, len(model.Columns))
	columns := make([]tblx.Column, 0, len(model.Columns))
	for index, column := range model.Columns {
		if !column.Hidden {
			visible = append(visible, index)
			columns = append(columns, column)
		}
	}
	headers := make([]string, len(columns))
	for index, column := range columns {
		headers[index] = tblx.StripANSI(column.Header)
	}
	data := Data{Title: tblx.StripANSI(model.Title), Headers: headers, Keys: columnKeys(headers, columns), Columns: columns}
	appendRow := func(row tblx.Row) {
		raw := make([]string, len(visible))
		clean := make([]string, len(visible))
		for index, source := range visible {
			if source >= len(row) {
				continue
			}
			raw[index] = fmt.Sprint(displayCell(row[source]))
			clean[index] = tblx.StripANSI(cellText(row[source]))
		}
		data.RawRows = append(data.RawRows, raw)
		data.Rows = append(data.Rows, clean)
	}
	for _, row := range model.Rows {
		if !tblx.IsSeparatorRow(row) {
			appendRow(row)
		}
	}
	if len(model.Footer) > 0 {
		appendRow(model.Footer)
	}
	return data
}

func cellText(value any) string {
	if cell, ok := value.(tblx.Cell); ok {
		return cell.TextValue()
	}
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func displayCell(value any) any {
	cell, ok := value.(tblx.Cell)
	if !ok {
		return value
	}
	textValue := cell.TextValue()
	if cell.Bold {
		textValue = tblx.Bold(textValue)
	}
	if cell.Underline {
		textValue = tblx.ANSIUnderline + textValue + tblx.ANSIReset
	}
	switch cell.Tone {
	case tblx.ToneMuted:
		return tblx.Grey(textValue)
	case tblx.ToneEmphasis:
		return tblx.Bold(textValue)
	case tblx.ToneInfo:
		return tblx.Cyan(textValue)
	case tblx.ToneSuccess:
		return tblx.Green(textValue)
	case tblx.ToneWarning:
		return tblx.Yellow(textValue)
	case tblx.ToneCritical:
		return tblx.Red(textValue)
	default:
		return textValue
	}
}

func Write(model tblx.Table, options Options) error {
	return WriteWithAnnouncements(model, options, os.Stdout)
}

func WriteQuiet(model tblx.Table, options Options) error {
	return WriteWithAnnouncements(model, options, nil)
}

func WriteAll(models []tblx.Table, options Options) error {
	return writeTableModels(models, options, os.Stdout)
}

// WriteWithAnnouncements writes exports and reports successful paths to announcements.
// A nil writer suppresses announcements. A write error stops subsequent exports;
// files already written remain in place.
func WriteWithAnnouncements(model tblx.Table, options Options, announcements io.Writer) error {
	return writeTableModels([]tblx.Table{model}, options, announcements)
}

func ResolvePath(value, name string, format Format) string {
	value = strings.TrimSpace(value)
	if value != "" && value != "auto" {
		return value
	}
	base := strings.TrimSpace(name)
	if base == "" {
		base = "table"
	}
	return fmt.Sprintf("%s %s.%s", base, time.Now().Format("2006-01-02 15-04-05"), format)
}

type exportRequest struct {
	format Format
	path   string
}

func requestedExports(options Options) []exportRequest {
	var requests []exportRequest
	for _, format := range Formats {
		if path := target(&options, format); path != nil && strings.TrimSpace(*path) != "" {
			requests = append(requests, exportRequest{format: format, path: *path})
		}
	}
	return requests
}

func target(options *Options, format Format) *string {
	switch format {
	case CSV:
		return &options.CSV
	case JSON:
		return &options.JSON
	case JSONL:
		return &options.JSONL
	case HTML:
		return &options.HTML
	case XLSX:
		return &options.XLSX
	default:
		return nil
	}
}

func htmlTheme(options Options) HTMLTheme {
	if options.HTMLTheme != nil {
		return *options.HTMLTheme
	}
	return DefaultHTMLTheme
}

func writeTableModels(models []tblx.Table, options Options, announcements io.Writer) error {
	requests := requestedExports(options)
	if len(requests) == 0 || len(models) == 0 {
		return nil
	}
	tables := make([]Data, 0, len(models))
	rows := 0
	for _, model := range models {
		data := DataFor(model)
		tables = append(tables, data)
		rows += len(data.Rows)
	}
	for _, request := range requests {
		path := ResolvePath(request.path, options.BaseName, request.format)
		written, err := writeExport(path, request.format, tables, options)
		if err != nil {
			return err
		}
		if announcements != nil {
			message := fmt.Sprintf("wrote %d rows to %s\n", rows, strings.Join(written, ", "))
			count, err := io.WriteString(announcements, message)
			if err != nil {
				return fmt.Errorf("write export announcement: %w", err)
			}
			if count != len(message) {
				return fmt.Errorf("write export announcement: %w", io.ErrShortWrite)
			}
		}
	}
	return nil
}

func writeExport(path string, format Format, tables []Data, options Options) ([]string, error) {
	if directory := filepath.Dir(path); directory != "" && directory != "." {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return nil, fmt.Errorf("create export dir for %s: %w", path, err)
		}
	}
	switch format {
	case CSV:
		return writeCSV(path, tables)
	case JSON:
		return []string{path}, writeJSON(path, tables)
	case JSONL:
		return []string{path}, writeJSONL(path, tables)
	case HTML:
		return []string{path}, writeHTML(path, tables, options.BaseName, htmlTheme(options))
	case XLSX:
		return []string{path}, writeXLSX(path, tables)
	default:
		return nil, fmt.Errorf("unsupported table export format %q", format)
	}
}

func csvPath(path string, data Data, index, total int) string {
	if total <= 1 {
		return path
	}
	directory := strings.TrimSuffix(path, filepath.Ext(path))
	label := SheetName(data.Title)
	if label == "Report" {
		label = fmt.Sprintf("table %d", index+1)
	}
	return filepath.Join(directory, fmt.Sprintf("%02d %s.csv", index+1, label))
}

func writeCSV(path string, tables []Data) ([]string, error) {
	var written []string
	for index, data := range tables {
		tablePath := csvPath(path, data, index, len(tables))
		if directory := filepath.Dir(tablePath); directory != "" && directory != "." {
			if err := os.MkdirAll(directory, 0o755); err != nil {
				return nil, fmt.Errorf("create CSV export dir %s: %w", directory, err)
			}
		}
		file, err := os.Create(tablePath)
		if err != nil {
			return nil, fmt.Errorf("write CSV export %q: %w", tablePath, err)
		}
		if err := writeCSVFile(file, data); err != nil {
			return nil, fmt.Errorf("write CSV export %q: %w", tablePath, err)
		}
		written = append(written, tablePath)
	}
	if len(tables) > 1 && len(written) > 0 {
		return []string{filepath.Dir(written[0])}, nil
	}
	return written, nil
}

func writeCSVFile(file io.WriteCloser, data Data) (err error) {
	defer closeExport(file, &err)
	writer := csv.NewWriter(file)
	if len(data.Headers) > 0 {
		if err := writer.Write(data.Headers); err != nil {
			return err
		}
	}
	for _, row := range data.Rows {
		record := make([]string, len(data.Headers))
		for index := range record {
			record[index] = cell(data, row, index)
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func closeExport(closer io.Closer, result *error) {
	if err := closer.Close(); err != nil {
		*result = errors.Join(*result, fmt.Errorf("close export: %w", err))
	}
}

func exportLabel(data Data, index int) string {
	if label := strings.TrimSpace(strings.SplitN(data.Title, "\n", 2)[0]); label != "" {
		return label
	}
	return fmt.Sprintf("table %d", index+1)
}

func objects(data Data) []map[string]string {
	values := make([]map[string]string, 0, len(data.Rows))
	for _, row := range data.Rows {
		object := make(map[string]string, len(data.Keys))
		for index, key := range data.Keys {
			object[key] = cell(data, row, index)
		}
		values = append(values, object)
	}
	return values
}

func writeJSON(path string, tables []Data) error {
	var payload any
	if len(tables) == 1 {
		payload = objects(tables[0])
	} else {
		grouped := make(map[string][]map[string]string, len(tables))
		for index, data := range tables {
			grouped[exportLabel(data, index)] = objects(data)
		}
		payload = grouped
	}
	encoded, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal JSON export: %w", err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		return fmt.Errorf("write JSON export %q: %w", path, err)
	}
	return nil
}

func writeJSONL(path string, tables []Data) error {
	var document strings.Builder
	const tableKey = "_table"
	for index, data := range tables {
		label := exportLabel(data, index)
		if len(tables) > 1 {
			data.Keys = columnKeys(data.Headers, data.Columns, tableKey)
		}
		for _, object := range objects(data) {
			if len(tables) > 1 {
				object[tableKey] = label
			}
			encoded, err := json.Marshal(object)
			if err != nil {
				return fmt.Errorf("marshal JSONL export: %w", err)
			}
			document.Write(encoded)
			document.WriteByte('\n')
		}
	}
	if err := os.WriteFile(path, []byte(document.String()), 0o644); err != nil {
		return fmt.Errorf("write JSONL export %q: %w", path, err)
	}
	return nil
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
				document.WriteString("<td" + htmlCellClass(data, index) + ">" + tblx.ANSIToHTML(cell(data, row, index)) + "</td>")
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

func cell(data Data, row []string, index int) string {
	if index < len(row) {
		return row[index]
	}
	return ""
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

func SheetName(title string) string {
	name, _, _ := strings.Cut(title, "\n")
	name = strings.Map(func(character rune) rune {
		if strings.ContainsRune(":\\/?*[]", character) || unicode.IsControl(character) || character == '\ufffe' || character == '\uffff' {
			return ' '
		}
		return character
	}, name)
	name = trimSheetName(limitSheetName(trimSheetName(name), excelize.MaxSheetNameLength))
	if name == "" {
		return "Report"
	}
	return name
}

func trimSheetName(name string) string {
	return strings.TrimFunc(name, func(character rune) bool {
		return character == '\'' || unicode.IsSpace(character)
	})
}

func limitSheetName(name string, units int) string {
	for index, character := range name {
		units -= utf16.RuneLen(character)
		if units < 0 {
			return name[:index]
		}
	}
	return name
}

func foldSheetName(name string) string {
	return strings.Map(func(character rune) rune {
		folded := character
		for next := unicode.SimpleFold(character); next != character; next = unicode.SimpleFold(next) {
			folded = min(folded, next)
		}
		return folded
	}, name)
}

func uniqueSheetName(used map[string]int, data Data, index int) string {
	name := SheetName(data.Title)
	if name == "Report" {
		name = fmt.Sprintf("Table %d", index+1)
	}
	base := foldSheetName(name)
	if used[base] == 0 {
		used[base] = 2
		return name
	}
	for number := used[base]; ; number++ {
		suffix := fmt.Sprintf(" %d", number)
		candidate := strings.TrimSpace(limitSheetName(name, excelize.MaxSheetNameLength-len(suffix))) + suffix
		key := foldSheetName(candidate)
		if used[key] == 0 {
			used[key] = 2
			used[base] = number + 1
			return candidate
		}
	}
}

func writeXLSX(path string, tables []Data) (err error) {
	file := excelize.NewFile()
	defer closeExport(file, &err)
	headerStyle, err := file.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}, Fill: excelize.Fill{Type: "pattern", Color: []string{"#D9D9D9"}, Pattern: 1}, Alignment: &excelize.Alignment{Vertical: "center"}})
	if err != nil {
		return fmt.Errorf("create XLSX header style: %w", err)
	}
	used := map[string]int{foldSheetName("History"): 2}
	for index, data := range tables {
		sheet := uniqueSheetName(used, data, index)
		if index == 0 {
			err = file.SetSheetName(file.GetSheetName(0), sheet)
		} else {
			_, err = file.NewSheet(sheet)
		}
		if err != nil {
			return fmt.Errorf("create XLSX sheet: %w", err)
		}
		if err := writeXLSXSheet(file, sheet, data, headerStyle); err != nil {
			return err
		}
	}
	if err := file.SaveAs(path); err != nil {
		return fmt.Errorf("save XLSX export %q: %w", path, err)
	}
	return nil
}

func writeXLSXSheet(file *excelize.File, sheet string, data Data, headerStyle int) error {
	for index, header := range data.Headers {
		cellName, _ := excelize.CoordinatesToCellName(index+1, 1)
		if err := file.SetCellValue(sheet, cellName, header); err != nil {
			return fmt.Errorf("write XLSX header: %w", err)
		}
		if err := file.SetCellStyle(sheet, cellName, cellName, headerStyle); err != nil {
			return fmt.Errorf("style XLSX header: %w", err)
		}
	}
	for rowIndex, row := range data.Rows {
		for index := range data.Headers {
			cellName, _ := excelize.CoordinatesToCellName(index+1, rowIndex+2)
			if err := file.SetCellValue(sheet, cellName, cell(data, row, index)); err != nil {
				return fmt.Errorf("write XLSX cell: %w", err)
			}
		}
	}
	if len(data.Headers) == 0 {
		return nil
	}
	lastCell, _ := excelize.CoordinatesToCellName(len(data.Headers), len(data.Rows)+1)
	if err := file.AutoFilter(sheet, "A1:"+lastCell, nil); err != nil {
		return fmt.Errorf("add XLSX filter: %w", err)
	}
	if err := file.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return fmt.Errorf("freeze XLSX header: %w", err)
	}
	for index, header := range data.Headers {
		column, _ := excelize.ColumnNumberToName(index + 1)
		width := float64(len(header)) + 4
		for _, row := range data.Rows {
			if cellWidth := float64(len(cell(data, row, index))) + 2; cellWidth > width {
				width = cellWidth
			}
		}
		if width > 60 {
			width = 60
		}
		if err := file.SetColWidth(sheet, column, column, width); err != nil {
			return fmt.Errorf("set XLSX column width: %w", err)
		}
	}
	return nil
}
