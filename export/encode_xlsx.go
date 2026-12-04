package export

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	spreadsheetNS         = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
	relationshipNS        = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	packageRelationshipNS = "http://schemas.openxmlformats.org/package/2006/relationships"
	contentTypeNS         = "http://schemas.openxmlformats.org/package/2006/content-types"
	xlsxContentType       = "application/vnd.openxmlformats-officedocument.spreadsheetml."
	timestampFormat       = "yyyy-mm-dd hh:mm:ss.000"
	maxXLSXTextUnits      = 32_767
	millisPerDay          = 86_400_000
)

var (
	excelEpoch       = time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC)
	excelLeapCutover = time.Date(1900, 3, 1, 0, 0, 0, 0, time.UTC)
)

// EncodeXLSX streams an XLSX workbook without closing writer or using the file
// system. Both ZIP output bytes and aggregate uncompressed member bytes are
// independently limited by MaxBytes. Errors abort without intentionally
// finalizing the archive; callers should publish output only on success.
// An empty sheet list produces one empty worksheet.
func EncodeXLSX(ctx context.Context, writer io.Writer, sheets []Sheet, options EncodeOptions) error {
	options = options.defaults()
	compressed := encodeWriter{writer: writer, remaining: options.MaxBytes}
	archive := zip.NewWriter(encodeWriteFunc(func(data []byte) (int, error) { return compressed.write(ctx, data) }))
	uncompressed := encodeWriter{remaining: options.MaxBytes}
	part := func(name string, write func(io.Writer) error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		entry, err := archive.Create(name)
		if err != nil {
			return fmt.Errorf("create XLSX part %s: %w", name, err)
		}
		uncompressed.writer = entry
		if err := write(encodeWriteFunc(func(data []byte) (int, error) { return uncompressed.write(ctx, data) })); err != nil {
			return fmt.Errorf("write XLSX part %s: %w", name, err)
		}
		return nil
	}
	if len(sheets) == 0 {
		sheets = []Sheet{{}}
	}
	budget := encodeBudget{options: options}
	usedNames := map[string]int{foldSheetName(reservedSheetName): firstSheetCollisionSuffix}
	var names []string
	for index, sheet := range sheets {
		if int64(len(sheet.Name)) > options.MaxBytes {
			return fmt.Errorf("XLSX sheet name input bytes: %w", ErrLimit)
		}
		if err := part(fmt.Sprintf("xl/worksheets/sheet%d.xml", index+1), func(output io.Writer) error {
			return writeTypedWorksheet(ctx, output, sheet, &budget)
		}); err != nil {
			return err
		}
		names = append(names, uniqueSheetName(usedNames, Data{Title: sheet.Name}, index))
	}
	if err := writeXLSXScaffold(part, names); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("finalize XLSX: %w", err)
	}
	return nil
}

func writeTypedWorksheet(ctx context.Context, writer io.Writer, sheet Sheet, budget *encodeBudget) error {
	if _, err := io.WriteString(writer, `<worksheet xmlns="`+spreadsheetNS+`"><sheetData>`); err != nil {
		return err
	}
	if err := budget.rows(ctx, sheet, func(rowNumber int, row []Value) error {
		if _, err := fmt.Fprintf(writer, `<row r="%d">`, rowNumber); err != nil {
			return err
		}
		for index, value := range row {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := writeXLSXValue(writer, value); err != nil {
				return fmt.Errorf("row %d column %d: %w", rowNumber, index+1, err)
			}
		}
		_, err := io.WriteString(writer, `</row>`)
		return err
	}); err != nil {
		return err
	}
	_, err := io.WriteString(writer, `</sheetData></worksheet>`)
	return err
}

func writeXLSXValue(writer io.Writer, value Value) error {
	switch value.Kind {
	case KindBlank:
		_, err := io.WriteString(writer, `<c/>`)
		return err
	case KindText:
		units := 0
		for _, char := range value.Text {
			units += utf16.RuneLen(char)
			if units > maxXLSXTextUnits {
				return fmt.Errorf("XLSX text exceeds %d UTF-16 units: %w", maxXLSXTextUnits, ErrLimit)
			}
		}
		if _, err := io.WriteString(writer, `<c t="inlineStr"><is><t xml:space="preserve">`); err != nil {
			return err
		}
		if err := xml.EscapeText(writer, []byte(escapeXLSXText(value.Text))); err != nil {
			return err
		}
		_, err := io.WriteString(writer, `</t></is></c>`)
		return err
	case KindNumber:
		decimal, err := finiteDecimal(value.Number)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(writer, `<c><v>%s</v></c>`, decimal)
		return err
	case KindBool:
		numeric := 0
		if value.Bool {
			numeric = 1
		}
		_, err := fmt.Fprintf(writer, `<c t="b"><v>%d</v></c>`, numeric)
		return err
	case KindTimestamp:
		date, err := spreadsheetTime(value.Time)
		if err != nil {
			return err
		}
		serial := float64(date.UnixMilli()-excelEpoch.UnixMilli()) / millisPerDay
		if !date.Before(excelLeapCutover) {
			serial++
		}
		_, err = fmt.Fprintf(writer, `<c s="1"><v>%s</v></c>`, strconv.FormatFloat(serial, 'f', -1, 64))
		return err
	default:
		return fmt.Errorf("unknown cell kind %d", value.Kind)
	}
}

func escapeXLSXText(value string) string {
	var result strings.Builder
	start := 0
	for index := 0; index+6 < len(value); index++ {
		if value[index:index+2] != "_x" || value[index+6] != '_' {
			continue
		}
		if _, err := strconv.ParseUint(value[index+2:index+6], 16, 16); err != nil {
			continue
		}
		result.WriteString(value[start:index])
		result.WriteString("_x005F_")
		start = index + 1
	}
	if start == 0 {
		return value
	}
	result.WriteString(value[start:])
	return result.String()
}

func writeXLSXScaffold(part func(string, func(io.Writer) error) error, names []string) error {
	for _, entry := range []struct{ name, content string }{
		{"_rels/.rels", `<Relationships xmlns="` + packageRelationshipNS + `"><Relationship Id="rId1" Type="` + relationshipNS + `/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/styles.xml", xlsxStyles},
	} {
		if err := part(entry.name, func(output io.Writer) error {
			_, err := io.WriteString(output, entry.content)
			return err
		}); err != nil {
			return err
		}
	}
	if err := part("[Content_Types].xml", func(output io.Writer) error {
		return writeIndexedPart(output, `<Types xmlns="`+contentTypeNS+`"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Override PartName="/xl/workbook.xml" ContentType="`+xlsxContentType+`sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="`+xlsxContentType+`styles+xml"/>`, `</Types>`, names, func(index int, _ string) error {
			_, err := fmt.Fprintf(output, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="`+xlsxContentType+`worksheet+xml"/>`, index)
			return err
		})
	}); err != nil {
		return err
	}
	if err := part("xl/_rels/workbook.xml.rels", func(output io.Writer) error {
		return writeIndexedPart(output, `<Relationships xmlns="`+packageRelationshipNS+`"><Relationship Id="styles" Type="`+relationshipNS+`/styles" Target="styles.xml"/>`, `</Relationships>`, names, func(index int, _ string) error {
			_, err := fmt.Fprintf(output, `<Relationship Id="rId%d" Type="`+relationshipNS+`/worksheet" Target="worksheets/sheet%d.xml"/>`, index, index)
			return err
		})
	}); err != nil {
		return err
	}
	return part("xl/workbook.xml", func(output io.Writer) error {
		return writeIndexedPart(output, `<workbook xmlns="`+spreadsheetNS+`" xmlns:r="`+relationshipNS+`"><sheets>`, `</sheets></workbook>`, names, func(index int, name string) error {
			if _, err := io.WriteString(output, `<sheet name="`); err != nil {
				return err
			}
			if err := xml.EscapeText(output, []byte(escapeXLSXText(name))); err != nil {
				return err
			}
			_, err := fmt.Fprintf(output, `" sheetId="%d" r:id="rId%d"/>`, index, index)
			return err
		})
	})
}

func writeIndexedPart(output io.Writer, opening, closing string, names []string, write func(int, string) error) error {
	if _, err := io.WriteString(output, opening); err != nil {
		return err
	}
	for index, name := range names {
		if err := write(index+1, name); err != nil {
			return err
		}
	}
	_, err := io.WriteString(output, closing)
	return err
}

const xlsxStyles = `<styleSheet xmlns="` + spreadsheetNS + `">` +
	`<numFmts count="1"><numFmt numFmtId="164" formatCode="` + timestampFormat + `"/></numFmts>` +
	`<fonts count="1"><font><sz val="11"/><name val="Calibri"/></font></fonts>` +
	`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>` +
	`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
	`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
	`<cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/>` +
	`<xf numFmtId="164" fontId="0" fillId="0" borderId="0" xfId="0" applyNumberFormat="1"/></cellXfs>` +
	`<cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`
