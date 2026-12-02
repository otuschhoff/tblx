package export

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/xuri/excelize/v2"
)

// SheetName converts the title's first line to an Excel sheet name, using
// "Report" if empty. It does not check for collisions with other sheets.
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
			if err := file.SetCellValue(sheet, cellName, cell(row, index)); err != nil {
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
	return sizeXLSXColumns(file, sheet, data)
}

func sizeXLSXColumns(file *excelize.File, sheet string, data Data) error {
	for index, header := range data.Headers {
		column, _ := excelize.ColumnNumberToName(index + 1)
		width := float64(len(header)) + 4
		for _, row := range data.Rows {
			if cellWidth := float64(len(cell(row, index))) + 2; cellWidth > width {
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
