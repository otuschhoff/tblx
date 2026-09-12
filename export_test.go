package tabular

import (
	"encoding/json"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/xuri/excelize/v2"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func exportSpec() Spec {
	return Spec{Title: "Capacity", Columns: []Column{TextColumn("SVM"), RightColumn("USED"), FixedColumn("GRAPH", 6)}, Rows: []table.Row{{Grey("svm1"), "500 GB", MetricGraphCell(5, 10, 6)}, SeparatorRow(), {"svm2", "1 TB", ""}}, Footer: table.Row{"TOTAL", "1.5 TB", ""}}
}
func TestExportDataNormalizesANSISeparatorsAndKeys(t *testing.T) {
	data := exportSpec().ExportData()
	if data.Rows[0][0] != "svm1" || len(data.Rows) != 3 || data.Rows[2][0] != "TOTAL" {
		t.Fatalf("rows = %v", data.Rows)
	}
	if !strings.Contains(data.RawRows[0][0], "\033[") {
		t.Fatal("raw ANSI was lost")
	}
	if got, want := ExportKeys([]string{"GRAPH", "GRAPH", "%", ""}), []string{"graph", "graph_2", "column_3", "column_4"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("keys = %v", got)
	}
}
func TestExportWritesSharedFormats(t *testing.T) {
	directory := t.TempDir()
	options := ExportOptions{CSV: filepath.Join(directory, "out.csv"), JSON: filepath.Join(directory, "out.json"), JSONL: filepath.Join(directory, "out.jsonl"), HTML: filepath.Join(directory, "out.html"), XLSX: filepath.Join(directory, "out.xlsx")}
	if err := Export(exportSpec(), options); err != nil {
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
	workbook, err := excelize.OpenFile(options.XLSX)
	if err != nil {
		t.Fatal(err)
	}
	defer workbook.Close()
	if workbook.GetSheetName(0) != "Capacity" {
		t.Fatalf("sheet = %q", workbook.GetSheetName(0))
	}
}
func TestExportUsesNeutralDefaultsAndCustomHTMLTheme(t *testing.T) {
	if path := ResolveExportPath("auto", "", ExportCSV); !strings.HasPrefix(path, "table ") || !strings.HasSuffix(path, ".csv") {
		t.Fatalf("default export path = %q", path)
	}
	directory := t.TempDir()
	defaultPath := filepath.Join(directory, "default.html")
	customPath := filepath.Join(directory, "custom.html")
	spec := Spec{Columns: TextColumns("NAME"), Rows: []table.Row{{"demo"}}}
	if err := ExportQuiet(spec, ExportOptions{HTML: defaultPath}); err != nil {
		t.Fatal(err)
	}
	customTheme := HTMLTheme{CSS: "body{color:chartreuse}"}
	if err := ExportQuiet(spec, ExportOptions{BaseName: "custom report", HTML: customPath, HTMLTheme: &customTheme}); err != nil {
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
func TestExportTablesAndCollector(t *testing.T) {
	specs := []Spec{exportSpec(), {Title: "Targets", Columns: TextColumns("NAME"), Rows: []table.Row{{"remote"}}}}
	directory := t.TempDir()
	path := filepath.Join(directory, "multi.csv")
	if err := ExportTables(specs, ExportOptions{CSV: path}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"01 Capacity.csv", "02 Targets.csv"} {
		if _, err := os.Stat(filepath.Join(directory, "multi", name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	var collector Collector
	collector.Print(specs[0])
	collector.Print(specs[1])
	if err := collector.Export(ExportOptions{JSON: filepath.Join(directory, "collector.json")}); err != nil {
		t.Fatal(err)
	}
}
