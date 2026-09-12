package tabular

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type ExportFormat string

const (
	ExportCSV   ExportFormat = "csv"
	ExportJSON  ExportFormat = "json"
	ExportJSONL ExportFormat = "jsonl"
	ExportHTML  ExportFormat = "html"
	ExportXLSX  ExportFormat = "xlsx"
)

var ExportFormats = []ExportFormat{ExportCSV, ExportJSON, ExportJSONL, ExportHTML, ExportXLSX}

func (format ExportFormat) FlagName() string { return "output-" + string(format) }
func (format ExportFormat) usage() string {
	switch format {
	case ExportCSV:
		return "Write a CSV export, optionally to the specified path"
	case ExportJSON:
		return "Write a JSON export, optionally to the specified path"
	case ExportJSONL:
		return "Write a JSON Lines export, optionally to the specified path"
	case ExportHTML:
		return "Write a styled standalone HTML export, optionally to the specified path"
	case ExportXLSX:
		return "Write an XLSX export, optionally to the specified path"
	default:
		return "Write an export, optionally to the specified path"
	}
}
func (format ExportFormat) Usage() string { return format.usage() }

type ExportOptions struct {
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

func (options ExportOptions) htmlTheme() HTMLTheme {
	if options.HTMLTheme != nil {
		return *options.HTMLTheme
	}
	return DefaultHTMLTheme
}
func (options *ExportOptions) target(format ExportFormat) *string {
	switch format {
	case ExportCSV:
		return &options.CSV
	case ExportJSON:
		return &options.JSON
	case ExportJSONL:
		return &options.JSONL
	case ExportHTML:
		return &options.HTML
	case ExportXLSX:
		return &options.XLSX
	default:
		return nil
	}
}
func (options ExportOptions) Requested() []ExportFormat {
	var formats []ExportFormat
	for _, format := range ExportFormats {
		if strings.TrimSpace(*(&options).target(format)) != "" {
			formats = append(formats, format)
		}
	}
	return formats
}
func ResolveExportPath(value, name string, format ExportFormat) string {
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

var exportKeyPattern = regexp.MustCompile(`[^a-z0-9]+`)

func ExportKeys(headers []string) []string {
	keys := make([]string, len(headers))
	counts := make(map[string]int)
	for index, header := range headers {
		key := strings.Trim(exportKeyPattern.ReplaceAllString(strings.ToLower(strings.TrimSpace(header)), "_"), "_")
		if key == "" {
			key = fmt.Sprintf("column_%d", index+1)
		}
		counts[key]++
		if counts[key] > 1 {
			key = fmt.Sprintf("%s_%d", key, counts[key])
		}
		keys[index] = key
	}
	return keys
}

type ExportData struct {
	Title   string
	Headers []string
	Keys    []string
	Rows    [][]string
	RawRows [][]string
	Columns []Column
}

func (model Table) ExportData() ExportData {
	model = model.withoutHiddenColumns()
	headers := make([]string, 0, len(model.Columns))
	for _, column := range model.Columns {
		headers = append(headers, StripANSI(column.Header))
	}
	data := ExportData{Title: StripANSI(model.Title), Headers: headers, Keys: ExportKeys(headers), Columns: model.Columns}
	for index, column := range model.Columns {
		if column.Key != "" {
			data.Keys[index] = column.Key
		}
	}
	appendRow := func(row Row) {
		raw, clean := make([]string, 0, len(row)), make([]string, 0, len(row))
		for _, value := range row {
			rawValue := fmt.Sprint(displayCell(value))
			raw = append(raw, rawValue)
			clean = append(clean, StripANSI(cellText(value)))
		}
		data.RawRows = append(data.RawRows, raw)
		data.Rows = append(data.Rows, clean)
	}
	for _, row := range model.Rows {
		if !isSeparatorRow(row) {
			appendRow(row)
		}
	}
	if len(model.Footer) > 0 {
		appendRow(model.Footer)
	}
	return data
}
func (spec Spec) ExportData() ExportData { return FromSpec(spec).ExportData() }
func (data ExportData) cell(row []string, index int) string {
	if index < len(row) {
		return row[index]
	}
	return ""
}
func (data ExportData) objects() []map[string]string {
	values := make([]map[string]string, 0, len(data.Rows))
	for _, row := range data.Rows {
		object := make(map[string]string, len(data.Keys))
		for index, key := range data.Keys {
			object[key] = data.cell(row, index)
		}
		values = append(values, object)
	}
	return values
}
func (data ExportData) htmlCellClass(index int) string {
	if index >= len(data.Columns) {
		return ""
	}
	column := data.Columns[index]
	if column.CLI.WidthMin > 0 && column.CLI.WidthMin == column.CLI.WidthMax {
		return " class=\"graph\""
	}
	if effectiveAlign(column) == AlignRight {
		return " class=\"numeric\""
	}
	return ""
}
func Export(spec Spec, options ExportOptions) error { return ExportTables([]Spec{spec}, options) }
func ExportTable(model Table, options ExportOptions) error {
	return exportTableModels([]Table{model}, options, true)
}
func ExportTableModels(models []Table, options ExportOptions) error {
	return exportTableModels(models, options, true)
}
func ExportQuiet(spec Spec, options ExportOptions) error {
	return exportTables([]Spec{spec}, options, false)
}
func ExportTables(specs []Spec, options ExportOptions) error {
	return exportTables(specs, options, true)
}
func exportTables(specs []Spec, options ExportOptions, announce bool) error {
	models := make([]Table, len(specs))
	for index, spec := range specs {
		models[index] = FromSpec(spec)
	}
	return exportTableModels(models, options, announce)
}
func exportTableModels(models []Table, options ExportOptions, announce bool) error {
	formats := options.Requested()
	if len(formats) == 0 || len(models) == 0 {
		return nil
	}
	tables := make([]ExportData, 0, len(models))
	rows := 0
	for _, model := range models {
		data := model.ExportData()
		tables = append(tables, data)
		rows += len(data.Rows)
	}
	for _, format := range formats {
		path := ResolveExportPath(*(&options).target(format), options.BaseName, format)
		written, err := writeExport(path, format, tables, options)
		if err != nil {
			return err
		}
		if announce {
			fmt.Printf("wrote %d rows to %s\n", rows, strings.Join(written, ", "))
		}
	}
	return nil
}

type Collector struct{ specs []Spec }

func (collector *Collector) Print(spec Spec) {
	Print(spec)
	collector.specs = append(collector.specs, spec)
}
func (collector *Collector) Export(options ExportOptions) error {
	return ExportTables(collector.specs, options)
}
func writeExport(path string, format ExportFormat, tables []ExportData, options ExportOptions) ([]string, error) {
	if directory := filepath.Dir(path); directory != "" && directory != "." {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return nil, fmt.Errorf("create export dir for %s: %w", path, err)
		}
	}
	switch format {
	case ExportCSV:
		return writeCSV(path, tables)
	case ExportJSON:
		return []string{path}, writeJSON(path, tables)
	case ExportJSONL:
		return []string{path}, writeJSONL(path, tables)
	case ExportHTML:
		return []string{path}, writeHTML(path, tables, options.BaseName, options.htmlTheme())
	case ExportXLSX:
		return []string{path}, writeXLSX(path, tables)
	default:
		return nil, fmt.Errorf("unsupported table export format %q", format)
	}
}
func csvPath(path string, data ExportData, index, total int) string {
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
func writeCSV(path string, tables []ExportData) ([]string, error) {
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
		writer := csv.NewWriter(file)
		if len(data.Headers) > 0 {
			err = writer.Write(data.Headers)
		}
		for _, row := range data.Rows {
			if err != nil {
				break
			}
			record := make([]string, len(data.Headers))
			for index := range record {
				record[index] = data.cell(row, index)
			}
			err = writer.Write(record)
		}
		writer.Flush()
		if err == nil {
			err = writer.Error()
		}
		closeErr := file.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			return nil, fmt.Errorf("write CSV export %q: %w", tablePath, err)
		}
		written = append(written, tablePath)
	}
	if len(tables) > 1 {
		return []string{filepath.Dir(written[0])}, nil
	}
	return written, nil
}
func exportLabel(data ExportData, index int) string {
	if label := strings.TrimSpace(strings.SplitN(data.Title, "\n", 2)[0]); label != "" {
		return label
	}
	return fmt.Sprintf("table %d", index+1)
}
func writeJSON(path string, tables []ExportData) error {
	var payload any
	if len(tables) == 1 {
		payload = tables[0].objects()
	} else {
		grouped := make(map[string][]map[string]string, len(tables))
		for index, data := range tables {
			grouped[exportLabel(data, index)] = data.objects()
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
func writeJSONL(path string, tables []ExportData) error {
	var document strings.Builder
	for index, data := range tables {
		label := exportLabel(data, index)
		for _, object := range data.objects() {
			if len(tables) > 1 {
				object["_table"] = label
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
func writeHTML(path string, tables []ExportData, baseName string, theme HTMLTheme) error {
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
			document.WriteString("<th" + data.htmlCellClass(index) + ">" + html.EscapeString(header) + "</th>")
		}
		document.WriteString("</tr></thead><tbody>\n")
		for _, row := range data.RawRows {
			document.WriteString("<tr>")
			for index := range data.Headers {
				document.WriteString("<td" + data.htmlCellClass(index) + ">" + ANSIToHTML(data.cell(row, index)) + "</td>")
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
func SheetName(title string) string {
	name := strings.TrimSpace(strings.SplitN(title, "\n", 2)[0])
	for _, invalid := range []string{"\\", "/", "?", "*", "[", "]", ":"} {
		name = strings.ReplaceAll(name, invalid, " ")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Report"
	}
	if len(name) > 31 {
		name = strings.TrimSpace(name[:31])
	}
	return name
}
func uniqueSheetName(used map[string]int, data ExportData, index int) string {
	name := SheetName(data.Title)
	if name == "Report" {
		name = fmt.Sprintf("Table %d", index+1)
	}
	used[name]++
	if used[name] > 1 {
		suffix := fmt.Sprintf(" %d", used[name])
		if len(name)+len(suffix) > 31 {
			name = strings.TrimSpace(name[:31-len(suffix)])
		}
		name += suffix
	}
	return name
}
func writeXLSX(path string, tables []ExportData) error {
	file := excelize.NewFile()
	defer file.Close()
	headerStyle, err := file.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}, Fill: excelize.Fill{Type: "pattern", Color: []string{"#D9D9D9"}, Pattern: 1}, Alignment: &excelize.Alignment{Vertical: "center"}})
	if err != nil {
		return fmt.Errorf("create XLSX header style: %w", err)
	}
	used := make(map[string]int)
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
func writeXLSXSheet(file *excelize.File, sheet string, data ExportData, headerStyle int) error {
	for index, header := range data.Headers {
		cell, _ := excelize.CoordinatesToCellName(index+1, 1)
		if err := file.SetCellValue(sheet, cell, header); err != nil {
			return fmt.Errorf("write XLSX header: %w", err)
		}
		if err := file.SetCellStyle(sheet, cell, cell, headerStyle); err != nil {
			return fmt.Errorf("style XLSX header: %w", err)
		}
	}
	for rowIndex, row := range data.Rows {
		for index := range data.Headers {
			cell, _ := excelize.CoordinatesToCellName(index+1, rowIndex+2)
			if err := file.SetCellValue(sheet, cell, data.cell(row, index)); err != nil {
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
			if cellWidth := float64(len(data.cell(row, index))) + 2; cellWidth > width {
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
