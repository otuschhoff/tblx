package export

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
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
