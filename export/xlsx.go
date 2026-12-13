package export

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/xuri/excelize/v2"
)

const (
	defaultSheetName          = "Report"
	reservedSheetName         = "History"
	firstSheetCollisionSuffix = 2
	sheetHeaderRow            = 1
	sheetHeaderPadding        = 4
	sheetCellPadding          = 2
	maxSheetColumnWidth       = 60
)

// SheetName converts the title's first line to an Excel sheet name, using
// "Report" if empty. It does not check for collisions with other sheets.
func SheetName(title string) string {
	name := firstTitleLine(title)
	name = strings.Map(func(character rune) rune {
		if strings.ContainsRune(":\\/?*[]", character) || unicode.IsControl(character) || character == '\ufffe' || character == '\uffff' {
			return ' '
		}
		return character
	}, name)
	name = trimSheetName(limitSheetName(trimSheetName(name), excelize.MaxSheetNameLength))
	if name == "" {
		return defaultSheetName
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
	source := data.Title
	if strings.TrimSpace(data.SheetName) != "" {
		source = data.SheetName
	}
	name := SheetName(source)
	if name == defaultSheetName {
		name = fmt.Sprintf("Table %d", index+1)
	}
	base := foldSheetName(name)
	if used[base] == 0 {
		used[base] = firstSheetCollisionSuffix
		return name
	}
	for number := used[base]; ; number++ {
		suffix := fmt.Sprintf(" %d", number)
		candidate := strings.TrimSpace(limitSheetName(name, excelize.MaxSheetNameLength-len(suffix))) + suffix
		key := foldSheetName(candidate)
		if used[key] == 0 {
			used[key] = firstSheetCollisionSuffix
			used[base] = number + 1
			return candidate
		}
	}
}

func writeXLSX(path string, tables []Data) (err error) {
	file := excelize.NewFile()
	defer closeExport(file, &err)
	headerStyle, err := file.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#D9D9D9"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		return fmt.Errorf("create XLSX header style: %w", err)
	}
	used := map[string]int{foldSheetName(reservedSheetName): firstSheetCollisionSuffix}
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
	if len(data.Headers) == 0 {
		return nil
	}
	lastCell, err := excelize.CoordinatesToCellName(len(data.Headers), len(data.Rows)+sheetHeaderRow)
	if err != nil {
		return fmt.Errorf("locate XLSX filter range: %w", err)
	}
	if err := file.AutoFilter(sheet, "A1:"+lastCell, nil); err != nil {
		return fmt.Errorf("add XLSX filter: %w", err)
	}
	stream, err := file.NewStreamWriter(sheet)
	if err != nil {
		return fmt.Errorf("create XLSX stream: %w", err)
	}
	if err := stream.SetPanes(&excelize.Panes{Freeze: true, YSplit: sheetHeaderRow, TopLeftCell: "A2", ActivePane: "bottomLeft"}); err != nil {
		return fmt.Errorf("freeze XLSX header: %w", err)
	}
	if err := sizeXLSXColumns(stream, data); err != nil {
		return err
	}
	values := make([]any, len(data.Headers))
	for index, header := range data.Headers {
		values[index] = excelize.Cell{StyleID: headerStyle, Value: header}
	}
	if err := stream.SetRow("A1", values); err != nil {
		return fmt.Errorf("write XLSX header: %w", err)
	}
	for rowIndex, row := range data.Rows {
		for index := range values {
			values[index] = cell(row, index)
		}
		cellName, err := excelize.CoordinatesToCellName(1, rowIndex+sheetHeaderRow+1)
		if err != nil {
			return fmt.Errorf("locate XLSX row: %w", err)
		}
		if err := stream.SetRow(cellName, values); err != nil {
			return fmt.Errorf("write XLSX row: %w", err)
		}
	}
	if err := stream.Flush(); err != nil {
		return fmt.Errorf("flush XLSX stream: %w", err)
	}
	return nil
}

func sizeXLSXColumns(stream *excelize.StreamWriter, data Data) error {
	for index, header := range data.Headers {
		width := columnExportWidth(data, index, header)
		if err := stream.SetColWidth(index+1, index+1, width); err != nil {
			return fmt.Errorf("set XLSX column width: %w", err)
		}
	}
	return nil
}

func columnExportWidth(data Data, index int, header string) float64 {
	if index < len(data.Columns) && data.Columns[index].Export.Width > 0 {
		return min(data.Columns[index].Export.Width, maxSheetColumnWidth)
	}
	width := float64(len(header) + sheetHeaderPadding)
	for _, row := range data.Rows {
		if cellWidth := float64(len(cell(row, index)) + sheetCellPadding); cellWidth > width {
			width = cellWidth
		}
	}
	return min(width, maxSheetColumnWidth)
}
