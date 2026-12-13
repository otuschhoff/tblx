package tblx

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func compareCells(left, right string) int {
	return compareSortCells(classifySortCell(left), classifySortCell(right))
}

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
	if value, ok := result.Rows[0][1].(string); !ok || StripANSI(value) != "sneu02" {
		t.Fatalf("first host = %T(%v), want sneu02", result.Rows[0][1], result.Rows[0][1])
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

func TestCompareCellsDefinesConsistentOrder(t *testing.T) {
	if compareCells("2", "10") >= 0 || compareCells("10", "1a") >= 0 || compareCells("2", "1a") >= 0 {
		t.Fatal("expected 2 < 10 < 1a")
	}
	values := []string{"-1", "0", "2", "10", "1a", "02", "1 KiB", "1024 B", " a ", "A", "z", "", "  ", " - "}
	for _, left := range values {
		for _, middle := range values {
			comparison := compareCells(left, middle)
			if comparison != -compareCells(middle, left) {
				t.Fatalf("comparison is asymmetric for %q and %q", left, middle)
			}
			for _, right := range values {
				if comparison <= 0 && compareCells(middle, right) <= 0 && compareCells(left, right) > 0 {
					t.Fatalf("ordering is not transitive for %q, %q, %q", left, middle, right)
				}
			}
		}
	}
}

func TestApplyViewSortsMixedCellsWithStableMultikeyTies(t *testing.T) {
	model := Table{
		Columns: TextColumns("ID", "PRIORITY", "VALUE"),
		Rows: []Row{
			{"ragged", 2},
			{"text-z", 1, "Z"},
			{"unit", 1, "1 KiB"},
			{"two-first", 2, Cell{Value: 2, Text: "two"}},
			{"text-1a", 1, "1a"},
			{"dash", 1, " - "},
			{"ten", 1, "10"},
			{"two-priority", 1, "2"},
			{"two-second", 2, Grey("02")},
			{"zero", 1, 0},
			{"nil", 2, nil},
			{"blank", 1, "  "},
			SeparatorRow(),
			{"after-first", 1, 3},
			{"after-second", 1, 1},
		},
		Footer: Row{"TOTAL"},
	}
	for _, test := range []struct {
		direction string
		want      []string
	}{
		{direction: "asc", want: []string{
			"zero", "two-priority", "two-first", "two-second", "ten", "unit", "text-1a", "text-z", "dash", "blank", "ragged", "nil",
		}},
		{direction: "desc", want: []string{
			"dash", "blank", "ragged", "nil", "text-z", "text-1a", "unit", "ten", "two-priority", "two-first", "two-second", "zero",
		}},
	} {
		t.Run(test.direction, func(t *testing.T) {
			got, err := model.ApplyView(ViewOptions{Sort: []string{"value:" + test.direction, "priority:asc"}})
			if err != nil {
				t.Fatal(err)
			}
			ids := make([]string, 0, len(test.want))
			for _, row := range got.Rows[:len(test.want)] {
				ids = append(ids, cellText(row[0]))
			}
			if !slices.Equal(ids, test.want) {
				t.Errorf("sorted IDs = %v, want %v", ids, test.want)
			}
			if !reflect.DeepEqual(got.Rows[len(test.want):], model.Rows[len(test.want):]) {
				t.Errorf("separator and trailing rows changed: %v", got.Rows[len(test.want):])
			}
			if got.Footer[0] != "TOTAL" || model.Rows[0][0] != "ragged" {
				t.Fatalf("footer or input changed: %v / %v", got.Footer, model.Rows[0])
			}
		})
	}
}

func TestApplyViewOwnsSortedRowsAndAppendCapacity(t *testing.T) {
	model := Table{Columns: TextColumns("VALUE"), Rows: []Row{{"c"}, {"a"}, {"b"}, SeparatorRow(), {"tail"}}}
	result, err := model.ApplyView(ViewOptions{Sort: []string{"value:asc"}})
	if err != nil {
		t.Fatal(err)
	}
	result.Rows[0] = append(result.Rows[0], "extra")
	result.Rows[2][0] = "changed"
	if result.Rows[1][0] != "b" || !IsSeparatorRow(result.Rows[3]) || result.Rows[4][0] != "tail" {
		t.Fatalf("view rows = %#v", result.Rows)
	}
	if want := []Row{{"c"}, {"a"}, {"b"}, SeparatorRow(), {"tail"}}; !reflect.DeepEqual(model.Rows, want) {
		t.Fatalf("source rows = %#v, want %#v", model.Rows, want)
	}
}

func TestApplyViewTextSortPreservesNormalizedTies(t *testing.T) {
	model := Table{Columns: TextColumns("VALUE"), Rows: []Row{{" beta "}, {"ALPHA"}, {" alpha "}, {"z"}}}
	got, err := model.ApplyView(ViewOptions{Sort: []string{"value:asc"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []Row{{"ALPHA"}, {" alpha "}, {" beta "}, {"z"}}
	if !reflect.DeepEqual(got.Rows, want) {
		t.Fatalf("rows = %v, want %v", got.Rows, want)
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

func TestApplyViewRowToneReceivesReconstructedRows(t *testing.T) {
	calls := 0
	model := Table{
		Columns: TextColumns("A", "HIDDEN", "B"),
		Rows:    []Row{{"first", "private", "second"}, SeparatorRow()},
		RowTone: func(row Row) Tone {
			calls++
			if want := (Row{"first", nil, "changed"}); !reflect.DeepEqual(row, want) {
				t.Errorf("callback row = %v, want %v", row, want)
			}
			row[0] = "callback mutation"
			return ToneMuted
		},
	}
	viewed, err := model.ApplyView(ViewOptions{HideCols: []string{"hidden"}, OrderCols: []string{"b"}})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatal("view evaluated the row tone eagerly")
	}
	viewed.Rows[0][0] = "changed"
	if tone := viewed.RowTone(viewed.Rows[0]); tone != ToneMuted || calls != 1 || viewed.Rows[0][1] != "first" || model.Rows[0][2] != "second" {
		t.Fatalf("callback did not honor projected row ownership: %q, %d, %v, %v", tone, calls, viewed.Rows[0], model.Rows[0])
	}
	viewed.Rows[1][0] = "not a separator"
	if !IsSeparatorRow(model.Rows[1]) {
		t.Error("view and source share separator storage")
	}
}

func TestApplyViewErrorsAndNumericParsing(t *testing.T) {
	if _, err := sharedViewTable().ApplyView(ViewOptions{HideCols: []string{"missing"}}); !errors.Is(err, ErrUnknownColumn) || !strings.Contains(err.Error(), "unknown column") {
		t.Fatalf("error = %v, want ErrUnknownColumn", err)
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
	for input, want := range map[string]float64{"1,234": 1234, "50 %": 50, "1.5 TB": 1.5 * (1 << 40), "4 KiB": 4096, " ": 0, " - ": 0} {
		got, ok := ParseCellNumber(input)
		if !ok || got != want {
			t.Errorf("ParseCellNumber(%q) = %v,%v", input, got, ok)
		}
	}
}
