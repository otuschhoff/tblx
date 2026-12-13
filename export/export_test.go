package export

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"github.com/otuschhoff/tblx"
)

func testTable() tblx.Table {
	return tblx.Table{
		Title:   "Capacity",
		Columns: []tblx.Column{tblx.TextColumn("SVM"), tblx.RightColumn("USED"), tblx.FixedColumn("GRAPH", 6)},
		Rows:    []tblx.Row{{tblx.Grey("svm1"), "500 GB", tblx.MetricGraphCell(5, 10, 6)}, tblx.SeparatorRow(), {"svm2", "1 TB", ""}},
		Footer:  tblx.Row{"TOTAL", "1.5 TB", ""},
	}
}

func TestDataForNormalizesANSISeparatorsKeysAndHiddenColumns(t *testing.T) {
	model := testTable()
	model.Columns = append(model.Columns, tblx.Column{Header: "SECRET", Hidden: true})
	model.Rows[0] = append(model.Rows[0], "hidden")
	model.Footer = append(model.Footer, "secret total")
	data := DataFor(model)
	if data.Rows[0][0] != "svm1" || len(data.Rows) != 3 || data.Rows[2][0] != "TOTAL" {
		t.Fatalf("rows = %v", data.Rows)
	}
	if !strings.Contains(data.RawRows[0][0], "\033[") {
		t.Fatal("raw ANSI was lost")
	}
	if !reflect.DeepEqual(data.Headers, []string{"SVM", "USED", "GRAPH"}) {
		t.Fatalf("headers include hidden column: %v", data.Headers)
	}
	if got, want := Keys([]string{"GRAPH", "GRAPH", "%", ""}), []string{"graph", "graph_2", "column_3", "column_4"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("keys = %v", got)
	}
}

func TestDataForUsesCellDisplayText(t *testing.T) {
	model := tblx.Table{Columns: tblx.TextColumns("VALUE", "EXTRA"), Rows: []tblx.Row{
		{tblx.Cell{Value: 42, Text: "forty-two", Tone: tblx.ToneWarning}}, {nil}, nil,
	}}
	data := DataFor(model)
	if got := data.Rows; !reflect.DeepEqual(got, [][]string{{"forty-two", ""}, {"", ""}, {"", ""}}) {
		t.Fatalf("display rows = %#v", got)
	}
	if got := data.RawRows; !reflect.DeepEqual(got, [][]string{{tblx.Yellow("forty-two"), ""}, {"<nil>", ""}, {"", ""}}) {
		t.Fatalf("raw rows = %#v", got)
	}
	plain := dataFor(model, false)
	if plain.RawRows != nil || !reflect.DeepEqual(plain.Rows, data.Rows) {
		t.Fatalf("plain-only data = %#v", plain)
	}
}

func TestKeysAvoidsSuffixAndFallbackCollisions(t *testing.T) {
	headers := []string{"A", "A", "A_2", "column_5", "!", "A", "A_3"}
	want := []string{"a", "a_2", "a_2_2", "column_5", "column_5_2", "a_3", "a_3_2"}
	if got := Keys(headers); !slices.Equal(got, want) {
		t.Fatalf("Keys(%q) = %q, want %q", headers, got, want)
	}
}

func TestDataForReservesExplicitKeys(t *testing.T) {
	model := tblx.Table{Columns: []tblx.Column{
		{Header: "A"},
		{Key: "a", Header: "explicit"},
		{Key: "a", Header: "duplicate"},
		{Key: "a_2"},
		{Key: "a_3", Hidden: true},
		{Header: "A"},
		{Key: "A"},
		{Key: "bad\xff"},
		{Key: "bad\uFFFD"},
	}}
	want := []string{"a_4", "a", "a_3", "a_2", "a_5", "A", "bad\uFFFD", "bad\uFFFD_2"}
	if got := DataFor(model).Keys; !slices.Equal(got, want) {
		t.Fatalf("DataFor keys = %q, want %q", got, want)
	}
}

func TestWritePreservesCollidingJSONKeys(t *testing.T) {
	directory := t.TempDir()
	options := Options{JSON: filepath.Join(directory, "rows.json"), JSONL: filepath.Join(directory, "rows.jsonl")}
	model := tblx.Table{
		Columns: []tblx.Column{{Header: "A"}, {Header: "A"}, {Header: "A_2"}, {Key: "a"}},
		Rows:    []tblx.Row{{"first", "second", "third", "explicit"}},
	}
	want := []map[string]string{{"a_2": "first", "a_3": "second", "a_2_2": "third", "a": "explicit"}}
	for _, test := range []struct {
		name string
		path string
	}{
		{name: "JSON", path: options.JSON},
		{name: "JSONL", path: options.JSONL},
	} {
		t.Run(test.name, func(t *testing.T) {
			first := writeAndReadExport(t, model, options, test.path)
			encoded := writeAndReadExport(t, model, options, test.path)
			if !bytes.Equal(encoded, first) {
				t.Fatalf("unstable output: first %s, then %s", first, encoded)
			}
			if test.name == "JSONL" {
				encoded = []byte("[" + string(encoded) + "]")
			}
			var got []map[string]string
			if err := json.Unmarshal(encoded, &got); err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("decoded rows = %v, want %v (err: %v)", got, want, err)
			}
		})
	}
}

func writeAndReadExport(t *testing.T, model tblx.Table, options Options, path string) []byte {
	t.Helper()
	if err := WriteQuiet(model, options); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func TestStreamedJSONMatchesMarshalIndent(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "rows.json")
	tables := []Data{
		{Title: "Z", Keys: []string{"unused"}, Rows: [][]string{{"discarded"}}},
		{Title: "Empty"},
		{Title: "Z\nignored", Keys: []string{"z", "a"}, Rows: [][]string{{"<&\n", "\u2028"}, {"ragged"}}},
	}
	for _, test := range []struct {
		name   string
		tables []Data
		want   any
	}{
		{
			name: "grouped", tables: tables,
			want: map[string][]map[string]string{"Empty": {}, "Z": {{"z": "<&\n", "a": "\u2028"}, {"z": "ragged", "a": ""}}},
		},
		{name: "empty", tables: tables[1:2], want: []map[string]string{}},
		{name: "single", tables: tables[:1], want: []map[string]string{{"unused": "discarded"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := writeJSON(path, test.tables); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			want, err := json.MarshalIndent(test.want, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, append(want, '\n')) {
				t.Errorf("JSON = %q, want %q followed by a newline", got, want)
			}
		})
	}
}

func TestWriteAllJSONLReservesTableMetadataKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rows.jsonl")
	columns := []tblx.Column{{Key: "_table"}, {Key: "_table_2"}}
	models := []tblx.Table{
		{Title: "Source", Columns: columns, Rows: []tblx.Row{{"source data", "second value"}}},
		{Title: "Target", Columns: columns, Rows: []tblx.Row{{"target data", "another value"}}},
	}
	if err := WriteAll(models, Options{JSONL: path}); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	wantRows := []map[string]string{
		{"_table": "Source", "_table_2": "second value", "_table_3": "source data"},
		{"_table": "Target", "_table_2": "another value", "_table_3": "target data"},
	}
	for _, want := range wantRows {
		var got map[string]string
		if err := decoder.Decode(&got); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("decoded row = %v, want %v (err: %v)", got, want, err)
		}
	}
}

type announcementWriter func([]byte) (int, error)

func (writer announcementWriter) Write(data []byte) (int, error) { return writer(data) }

func TestWriteWithAnnouncementsStopsAfterAnnouncementFailure(t *testing.T) {
	writeErr := errors.New("test announcement failed")
	for _, test := range []struct {
		name string
		err  error
		want error
	}{
		{name: "writer error", err: writeErr, want: writeErr},
		{name: "short write", want: io.ErrShortWrite},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			options := Options{CSV: filepath.Join(dir, "table.csv"), JSON: filepath.Join(dir, "table.json")}
			writer := announcementWriter(func([]byte) (int, error) { return 0, test.err })
			if err := WriteWithAnnouncements(testTable(), options, writer); !errors.Is(err, test.want) {
				t.Errorf("export error = %v, want %v", err, test.want)
			}
			if _, err := os.Stat(options.CSV); err != nil {
				t.Errorf("completed CSV should remain: %v", err)
			}
			if _, err := os.Stat(options.JSON); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("JSON export should not have started; stat error = %v", err)
			}
		})
	}
}

func TestRequestedAndWriteIgnoreUnsupportedFormats(t *testing.T) {
	if got := (Options{}).Requested(); got != nil {
		t.Fatalf("empty export options requested %v, want nil", got)
	}
	previous := Formats
	t.Cleanup(func() { Formats = previous })
	Formats = []Format{Format("unknown"), JSON, CSV}
	path := filepath.Join(t.TempDir(), "table.json")
	options := Options{JSON: path, CSV: " "}
	if got := options.Requested(); !slices.Equal(got, []Format{JSON}) {
		t.Fatalf("requested formats = %v, want [json]", got)
	}
	if err := WriteQuiet(testTable(), options); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestWriteSharedFormats(t *testing.T) {
	directory := t.TempDir()
	options := Options{
		CSV:   filepath.Join(directory, "out.csv"),
		JSON:  filepath.Join(directory, "out.json"),
		JSONL: filepath.Join(directory, "out.jsonl"),
		HTML:  filepath.Join(directory, "out.html"),
		XLSX:  filepath.Join(directory, "out.xlsx"),
	}
	for _, path := range []string{options.CSV, options.JSON, options.JSONL, options.HTML, options.XLSX} {
		if err := os.WriteFile(path, []byte("old content"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := Write(testTable(), options); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"out.csv", "out.json", "out.jsonl", "out.html", "out.xlsx"} {
		content, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil || len(content) == 0 || bytes.Equal(content, []byte("old content")) {
			t.Errorf("%s was not replaced: %v", name, err)
		}
	}
	raw, err := os.ReadFile(options.JSON)
	if err != nil {
		t.Fatal(err)
	}
	var objects []map[string]string
	if err := json.Unmarshal(raw, &objects); err != nil || len(objects) == 0 || objects[0]["svm"] != "svm1" {
		t.Fatalf("JSON = %s, err = %v", raw, err)
	}
	workbook := openTestWorkbook(t, options.XLSX)
	if got, want := workbook.GetSheetList(), []string{"Capacity"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sheets = %v, want %v", got, want)
	}
	rows, err := workbook.GetRows("Capacity")
	if err != nil {
		t.Fatal(err)
	}
	wantRows := [][]string{
		{"SVM", "USED", "GRAPH"},
		{"svm1", "500 GB", tblx.StripANSI(tblx.MetricGraphCell(5, 10, 6))},
		{"svm2", "1 TB"},
		{"TOTAL", "1.5 TB"},
	}
	if !reflect.DeepEqual(rows, wantRows) {
		t.Fatalf("Capacity rows = %q, want %q", rows, wantRows)
	}
}

func TestWriteRejectsDirectoryTargets(t *testing.T) {
	path := t.TempDir()
	workbookDir := filepath.Join(path, "blocked.xlsx")
	if err := os.Mkdir(workbookDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name    string
		options Options
	}{
		{name: "csv", options: Options{CSV: path}},
		{name: "json", options: Options{JSON: path}},
		{name: "jsonl", options: Options{JSONL: path}},
		{name: "html", options: Options{HTML: path}},
		{name: "xlsx", options: Options{XLSX: workbookDir}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := WriteQuiet(testTable(), test.options); err == nil {
				t.Fatal("expected an error for a directory destination")
			}
		})
	}
}

func TestWriteKeepsCompletedFilesWhenLaterFormatFails(t *testing.T) {
	directory := t.TempDir()
	options := Options{CSV: filepath.Join(directory, "table.csv"), JSON: directory, HTML: filepath.Join(directory, "table.html")}
	if err := WriteQuiet(testTable(), options); err == nil {
		t.Fatal("expected JSON destination error")
	}
	if _, err := os.Stat(options.CSV); err != nil {
		t.Errorf("completed CSV did not remain: %v", err)
	}
	if _, err := os.Stat(options.HTML); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("HTML export should not have started; stat error = %v", err)
	}
}

func TestWritePreservesLiteralCSVAndEscapesHTMLCells(t *testing.T) {
	directory := t.TempDir()
	options := Options{CSV: filepath.Join(directory, "table.csv"), HTML: filepath.Join(directory, "table.html")}
	model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{"=1+2"}, {"<b>literal</b>"}}}
	if err := WriteQuiet(model, options); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(options.CSV)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(bytes.NewReader(content)).ReadAll()
	if want := [][]string{{"VALUE"}, {"=1+2"}, {"<b>literal</b>"}}; err != nil || !reflect.DeepEqual(records, want) {
		t.Fatalf("CSV = %q, err = %v; want %q", records, err, want)
	}
	content, err = os.ReadFile(options.HTML)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(content, []byte("&lt;b&gt;literal&lt;/b&gt;")) || bytes.Contains(content, []byte("<b>literal</b>")) {
		t.Error("HTML cell markup was not escaped")
	}
}

func openTestWorkbook(t *testing.T, path string) *excelize.File {
	t.Helper()
	workbook, err := excelize.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := workbook.Close(); err != nil {
			t.Errorf("close workbook: %v", err)
		}
	})
	return workbook
}

func TestWriteUsesNeutralDefaultsAndCustomHTMLTheme(t *testing.T) {
	if path := ResolvePath("auto", "", CSV); !strings.HasPrefix(path, "table ") || !strings.HasSuffix(path, ".csv") {
		t.Fatalf("default export path = %q", path)
	}
	directory := t.TempDir()
	defaultPath := filepath.Join(directory, "default.html")
	customPath := filepath.Join(directory, "custom.html")
	model := tblx.Table{Columns: tblx.TextColumns("NAME"), Rows: []tblx.Row{{"demo"}}}
	if err := WriteQuiet(model, Options{HTML: defaultPath}); err != nil {
		t.Fatal(err)
	}
	customTheme := HTMLTheme{CSS: "body{color:chartreuse}"}
	if err := WriteQuiet(model, Options{BaseName: "custom report", HTML: customPath, HTMLTheme: &customTheme}); err != nil {
		t.Fatal(err)
	}
	defaultHTML, err := os.ReadFile(defaultPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(defaultHTML), "<title>table</title><style>"+DefaultHTMLTheme.CSS+"</style>") {
		t.Fatal("default HTML title or theme changed")
	}
	customHTML, err := os.ReadFile(customPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(customHTML), "<title>custom report</title><style>"+customTheme.CSS+"</style>") {
		t.Fatal("custom HTML title or theme was not applied")
	}
}

type failingCSVFile struct {
	writeErr error
	closeErr error
	closed   int
}

func (file *failingCSVFile) Write(data []byte) (int, error) {
	if file.writeErr != nil {
		return 0, file.writeErr
	}
	return len(data), nil
}

func (file *failingCSVFile) Close() error {
	file.closed++
	return file.closeErr
}

func TestWriteCSVFileReportsWriteAndCloseErrors(t *testing.T) {
	writeErr := errors.New("test write failed")
	closeErr := errors.New("test close failed")
	for _, test := range []struct {
		name     string
		text     string
		writeErr error
		closeErr error
	}{
		{name: "flush error", text: "small", writeErr: writeErr},
		{name: "close error", text: "small", closeErr: closeErr},
		{name: "record and close errors", text: strings.Repeat("x", 8192), writeErr: writeErr, closeErr: closeErr},
	} {
		t.Run(test.name, func(t *testing.T) {
			file := &failingCSVFile{writeErr: test.writeErr, closeErr: test.closeErr}
			data := Data{Headers: []string{"VALUE"}, Rows: [][]string{{test.text}}}
			err := writeCSVFile(file, data)
			if file.closed != 1 || errors.Is(err, writeErr) != (test.writeErr != nil) || errors.Is(err, closeErr) != (test.closeErr != nil) {
				t.Errorf("close calls = %d, error = %v", file.closed, err)
			}
		})
	}
}

func TestBufferedExportReportsFlushAndCloseErrors(t *testing.T) {
	t.Parallel()
	writeErr := errors.New("flush failed")
	closeErr := errors.New("close failed")
	file := &failingCSVFile{writeErr: writeErr, closeErr: closeErr}
	err := writeBufferedFile(file, func(writer *bufio.Writer) error {
		_, err := writer.WriteString("small enough to buffer")
		return err
	})
	if file.closed != 1 || !errors.Is(err, writeErr) || !errors.Is(err, closeErr) {
		t.Errorf("close calls = %d, error = %v", file.closed, err)
	}
}

func TestWriteAllCreatesSeparateCSVFiles(t *testing.T) {
	tables := []tblx.Table{testTable(), {Title: "Targets", Columns: tblx.TextColumns("NAME"), Rows: []tblx.Row{{"remote"}}}}
	directory := t.TempDir()
	path := filepath.Join(directory, "multi.csv")
	if err := WriteAll(tables, Options{CSV: path}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"01 Capacity.csv", "02 Targets.csv"} {
		if _, err := os.Stat(filepath.Join(directory, "multi", name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestWriteAllCreatesPortableCSVFilenames(t *testing.T) {
	cases := []struct {
		title string
		name  string
	}{
		{title: `North <West>|"A"`, name: "01 North  West   A.csv"},
		{title: `"<>|`, name: "02 table 2.csv"},
		{title: "CON", name: "03 CON.csv"},
	}
	tables := make([]tblx.Table, 0, len(cases))
	for _, test := range cases {
		tables = append(tables, tblx.Table{
			Title: test.title, Columns: tblx.TextColumns("NAME"), Rows: []tblx.Row{{"remote"}},
		})
	}
	directory := t.TempDir()
	if err := WriteAll(tables, Options{CSV: filepath.Join(directory, "report.csv")}); err != nil {
		t.Fatal(err)
	}
	for _, test := range cases {
		if _, err := os.Stat(filepath.Join(directory, "report", test.name)); err != nil {
			t.Errorf("%s: %v", test.name, err)
		}
	}
}

func TestWriteAllPreservesMultiTableLayout(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "tables.csv")
	models := []tblx.Table{{Title: "First", Columns: tblx.TextColumns("A"), Rows: []tblx.Row{{"1"}}}, {Title: "Second", Columns: tblx.TextColumns("B"), Rows: []tblx.Row{{"2"}}}}
	options := Options{CSV: path}
	if formats := options.Requested(); len(formats) != 1 || formats[0] != CSV {
		t.Fatalf("requested formats = %#v", formats)
	}
	if err := WriteAll(models, options); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"01 First.csv", "02 Second.csv"} {
		if _, err := os.Stat(filepath.Join(directory, "tables", name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestWriteAllXLSXPreservesSheetOrderAndContents(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "tables.xlsx")
	models := []tblx.Table{
		{Title: "Source", Columns: tblx.TextColumns("NAME", "COUNT"), Rows: []tblx.Row{{"local", 2}}},
		{Title: "Target", Columns: tblx.TextColumns("STATUS"), Rows: []tblx.Row{{"ready"}}},
	}
	if err := WriteAll(models, Options{XLSX: path}); err != nil {
		t.Fatal(err)
	}
	workbook := openTestWorkbook(t, path)
	if got, want := workbook.GetSheetList(), []string{"Source", "Target"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sheets = %v, want %v", got, want)
	}
	wantRows := [][][]string{{{"NAME", "COUNT"}, {"local", "2"}}, {{"STATUS"}, {"ready"}}}
	for index, model := range models {
		rows, err := workbook.GetRows(model.Title)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(rows, wantRows[index]) {
			t.Errorf("%s rows = %q, want %q", model.Title, rows, wantRows[index])
		}
	}
}

func TestStreamedXLSXPreservesWorksheetFormatting(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "table.xlsx")
	model := tblx.Table{
		Title: "Data", Columns: tblx.TextColumns("NAME", "VALUE"),
		Rows: []tblx.Row{{"  a very wide value  ", "=1+2"}},
	}
	if err := WriteQuiet(model, Options{XLSX: path}); err != nil {
		t.Fatal(err)
	}
	workbook := openTestWorkbook(t, path)
	if style, err := workbook.GetCellStyle("Data", "A1"); err != nil || style == 0 {
		t.Errorf("header style = %d, err = %v", style, err)
	}
	if panes, err := workbook.GetPanes("Data"); err != nil || !panes.Freeze || panes.YSplit != 1 || panes.TopLeftCell != "A2" {
		t.Errorf("panes = %+v, err = %v", panes, err)
	}
	if width, err := workbook.GetColWidth("Data", "A"); err != nil || width != float64(len("  a very wide value  ")+sheetCellPadding) {
		t.Errorf("column width = %v, err = %v", width, err)
	}
	if value, err := workbook.GetCellValue("Data", "B2"); err != nil || value != "=1+2" {
		t.Errorf("literal cell = %q, err = %v", value, err)
	}
	assertWorksheetContainsAutoFilter(t, path, `$A$1:$B$2`)
}

func assertWorksheetContainsAutoFilter(t *testing.T, path, filterRange string) {
	t.Helper()
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := archive.Close(); err != nil {
			t.Error(err)
		}
	})
	sheet, err := fs.ReadFile(archive, "xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(sheet, []byte(`<autoFilter ref="`+filterRange+`"`)) {
		t.Errorf("worksheet is missing its %s auto-filter", filterRange)
	}
}

func TestWriteNeutralizeCSVFormulasAndExportHints(t *testing.T) {
	t.Parallel()
	directory := t.TempDir()
	csvOut := filepath.Join(directory, "safe.csv")
	xlsxOut := filepath.Join(directory, "hinted.xlsx")
	htmlOut := filepath.Join(directory, "hinted.html")
	model := tblx.Table{
		Columns: []tblx.Column{
			{Header: "=NAME", Export: tblx.ExportColumnHints{Width: 42}},
			{Header: "GRAPH", Kind: tblx.KindGraph},
			{Header: "FIXED STATUS", Kind: tblx.KindStatus, CLI: tblx.CLIColumnHints{WidthMin: 6, WidthMax: 6}},
		},
		Rows:   []tblx.Row{{"=SUM(A1)", "###", "OK"}},
		Export: tblx.ExportTableHints{BaseName: "cluster-summary", SheetName: "CustomSheet"},
	}
	err := WriteQuiet(model, Options{
		CSV:                   csvOut,
		XLSX:                  xlsxOut,
		HTML:                  htmlOut,
		NeutralizeCSVFormulas: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	csvBytes, err := os.ReadFile(csvOut)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(bytes.NewReader(csvBytes)).ReadAll()
	if want := [][]string{{"'=NAME", "GRAPH", "FIXED STATUS"}, {"'=SUM(A1)", "###", "OK"}}; err != nil || !reflect.DeepEqual(records, want) {
		t.Fatalf("neutralized CSV = %q, %v; want %q", records, err, want)
	}
	workbook := openTestWorkbook(t, xlsxOut)
	if got := workbook.GetSheetList(); !slices.Equal(got, []string{"CustomSheet"}) {
		t.Fatalf("XLSX sheet names = %q, want [CustomSheet]", got)
	}
	if width, err := workbook.GetColWidth("CustomSheet", "A"); err != nil || width != 42 {
		t.Fatalf("XLSX col A width = %v, %v; want 42", width, err)
	}
	htmlBytes, err := os.ReadFile(htmlOut)
	if err != nil {
		t.Fatal(err)
	}
	htmlText := string(htmlBytes)
	if !strings.Contains(htmlText, "<title>cluster-summary</title>") {
		t.Errorf("HTML did not use Table.Export.BaseName fallback: %s", htmlText)
	}
	if !strings.Contains(htmlText, `<th class="graph">GRAPH</th>`) {
		t.Errorf("explicit KindGraph column missing graph class: %s", htmlText)
	}
	if strings.Contains(htmlText, `<th class="graph">FIXED STATUS</th>`) {
		t.Errorf("explicit KindStatus fixed-width column misclassified as graph: %s", htmlText)
	}
	if _, err := writeExport(filepath.Join(directory, "bad.out"), Format("bogus"), nil, "", Options{}); !errors.Is(err, ErrUnsupportedFormat) {
		t.Errorf("unsupported format err = %v, want ErrUnsupportedFormat", err)
	}
}

func TestWriteAllXLSXDisambiguatesWorksheetNames(t *testing.T) {
	t.Parallel()
	longBMP := strings.Repeat("\u754c", 31)
	emoji := "\U0001F600"
	longSupplementary := strings.Repeat(emoji, 15)
	for _, test := range []struct {
		name   string
		titles []string
		sheets []string
	}{
		{
			name:   "suffix and case collisions",
			titles: []string{"Data", "Data 2", "Data", "DATA", "Data 3"},
			sheets: []string{"Data", "Data 2", "Data 3", "DATA 4", "Data 3 2"},
		},
		{
			name:   "Unicode folding",
			titles: []string{"\u03a3", "\u03c2", "\u03c3"},
			sheets: []string{"\u03a3", "\u03c2 2", "\u03c3 3"},
		},
		{
			name:   "BMP truncation and suffix collision",
			titles: []string{longBMP + "left", strings.Repeat("\u754c", 29) + " 2", longBMP + "right"},
			sheets: []string{longBMP, strings.Repeat("\u754c", 29) + " 2", strings.Repeat("\u754c", 29) + " 3"},
		},
		{
			name:   "supplementary characters use two units",
			titles: []string{longSupplementary + "AB", longSupplementary + "AC"},
			sheets: []string{longSupplementary + "A", strings.Repeat(emoji, 14) + " 2"},
		},
		{
			name:   "sanitized and fallback names",
			titles: []string{"Table 2", "[]", "'Area/Zone'\nignored", "area zone", "a\x00b", "History"},
			sheets: []string{"Table 2", "Table 2 2", "Area Zone", "area zone 2", "a b", "History 2"},
		},
		{
			name:   "truncation exposes an edge apostrophe",
			titles: []string{strings.Repeat("a", 30) + "'z"},
			sheets: []string{strings.Repeat("a", 30)},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "tables.xlsx")
			models := make([]tblx.Table, len(test.titles))
			for index, title := range test.titles {
				models[index] = tblx.Table{
					Title: title, Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{index}},
				}
			}
			if err := WriteAll(models, Options{XLSX: path}); err != nil {
				t.Fatal(err)
			}
			workbook := openTestWorkbook(t, path)
			if got := workbook.GetSheetList(); !slices.Equal(got, test.sheets) {
				t.Fatalf("sheets = %q, want %q", got, test.sheets)
			}
			for index, sheet := range test.sheets {
				rows, err := workbook.GetRows(sheet)
				want := [][]string{{"VALUE"}, {strconv.Itoa(index)}}
				if err != nil || !reflect.DeepEqual(rows, want) {
					t.Errorf("sheet %q rows = %q, want %q (err: %v)", sheet, rows, want, err)
				}
			}
		})
	}
}
