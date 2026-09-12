package tabular

import (
	"reflect"
	"strings"
	"testing"
)

func sharedViewTable() Table {
	return Table{Columns: []Column{TextColumn(Bold("EXEC HOST")), TextColumn("USER"), RightColumn("RAM USED"), FixedColumn("GRAPH", 6)}, Rows: []Row{{Grey("sneu03"), "carol", "1.5 TB", "..."}, {"sneu01", "alice", "900 GB", "..."}, {"sneu02", "bob", "2 GB", "..."}}}
}
func headers(model Table) []string {
	result := make([]string, len(model.Columns))
	for index, column := range model.Columns {
		result[index] = StripANSI(column.Header)
	}
	return result
}
func TestApplyViewOrdersHidesAndSorts(t *testing.T) {
	result, err := sharedViewTable().ApplyView(ViewOptions{OrderCols: []string{"ram_used"}, HideCols: []string{"graph"}, Sort: []string{"ram used:asc"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"RAM USED", "EXEC HOST", "USER"}; !reflect.DeepEqual(headers(result), want) {
		t.Fatalf("headers = %v, want %v", headers(result), want)
	}
	if got := StripANSI(result.Rows[0][1].(string)); got != "sneu02" {
		t.Fatalf("first host = %q", got)
	}
}
func TestApplyViewPreservesRowsAfterSeparator(t *testing.T) {
	model := Table{Columns: TextColumns("VALUE"), Rows: []Row{{"2"}, {"1"}, SeparatorRow(), {"TOTAL"}}}
	result, err := model.ApplyView(ViewOptions{Sort: []string{"value:asc"}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Rows[0][0] != "1" || !IsSeparatorRow(result.Rows[2]) || result.Rows[3][0] != "TOTAL" {
		t.Fatalf("rows = %v", result.Rows)
	}
}
func TestApplyViewPreservesRowToneColumnIndexes(t *testing.T) {
	model := Table{Columns: TextColumns("NAME", "STATE", "VALUE"), Rows: []Row{{"alpha", "off", "1"}}, RowTone: func(row Row) Tone {
		if len(row) > 1 && row[1] == "off" {
			return ToneMuted
		}
		return ToneDefault
	}}
	viewed, err := model.ApplyView(ViewOptions{OrderCols: []string{"value", "name"}})
	if err != nil {
		t.Fatal(err)
	}
	if tone := viewed.RowTone(viewed.Rows[0]); tone != ToneMuted {
		t.Fatalf("projected row tone = %q", tone)
	}
}
func TestApplyViewErrorsAndNumericParsing(t *testing.T) {
	if _, err := sharedViewTable().ApplyView(ViewOptions{HideCols: []string{"missing"}}); err == nil || !strings.Contains(err.Error(), "unknown column") {
		t.Fatalf("error = %v", err)
	}
	fixed := sharedViewTable()
	fixed.Columns[0].CLI = CLIColumnHints{WidthMin: 6, WidthMax: 6}
	viewed, err := fixed.ApplyView(ViewOptions{HideCols: []string{"user"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(viewed.Columns) != len(fixed.Columns)-1 {
		t.Fatalf("hidden fixed-layout columns = %d", len(viewed.Columns))
	}
	for input, want := range map[string]float64{"1,234": 1234, "50 %": 50, "1.5 TB": 1.5 * (1 << 40), "4 KiB": 4096} {
		got, ok := ParseCellNumber(input)
		if !ok || got != want {
			t.Errorf("ParseCellNumber(%q) = %v,%v", input, got, ok)
		}
	}
}
