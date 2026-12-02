package export

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/otuschhoff/tblx"
	"github.com/xuri/excelize/v2"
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
	model := tblx.Table{Columns: tblx.TextColumns("VALUE"), Rows: []tblx.Row{{tblx.Cell{Value: 42, Text: "forty-two"}}, {nil}}}
	data := DataFor(model)
	if got := data.Rows; !reflect.DeepEqual(got, [][]string{{"forty-two"}, {""}}) {
		t.Fatalf("display rows = %#v", got)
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
		{Header: "A"}, {Key: "a", Header: "explicit"}, {Key: "a", Header: "duplicate"},
		{Key: "a_2"}, {Key: "a_3", Hidden: true}, {Header: "A"}, {Key: "A"},
		{Key: "bad\xff"}, {Key: "bad\uFFFD"},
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
			var first []byte
			for range 2 {
				if err := WriteQuiet(model, options); err != nil {
					t.Fatal(err)
				}
				encoded, err := os.ReadFile(test.path)
				if err != nil {
					t.Fatal(err)
				}
				if first != nil && !bytes.Equal(encoded, first) {
					t.Fatalf("unstable output: first %s, then %s", first, encoded)
				}
				first = encoded
				if test.name == "JSONL" {
					encoded = []byte("[" + string(encoded) + "]")
				}
				var got []map[string]string
				if err := json.Unmarshal(encoded, &got); err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("decoded rows = %v, want %v (err: %v)", got, want, err)
				}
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
	if err := Write(testTable(), options); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"out.csv", "out.json", "out.jsonl", "out.html", "out.xlsx"} {
		if _, err := os.Stat(filepath.Join(directory, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	raw, _ := os.ReadFile(options.JSON)
	var objects []map[string]string
	if err := json.Unmarshal(raw, &objects); err != nil || objects[0]["svm"] != "svm1" {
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
	defaultHTML, _ := os.ReadFile(defaultPath)
	if !strings.Contains(string(defaultHTML), "<title>table</title><style>"+DefaultHTMLTheme.CSS+"</style>") {
		t.Fatal("default HTML title or theme changed")
	}
	customHTML, _ := os.ReadFile(customPath)
	if !strings.Contains(string(customHTML), "<title>custom report</title><style>"+customTheme.CSS+"</style>") {
		t.Fatal("custom HTML title or theme was not applied")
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
