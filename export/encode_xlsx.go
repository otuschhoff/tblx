package export

import (
	"archive/zip"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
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
	xlsxTimestampStyleID  = "1"
	xlsxEscapedUnderscore = "_x005F_"
	xlsxEscapeTokenLen    = 7
	xlsxEscapeHexStart    = 2
	xlsxEscapeHexEnd      = 6
	xlsxEscapeHexBits     = 16
	decimalRadix          = 10
	float64BitSize        = 64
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

type xlsxSheetEncoder struct {
	scratch [64]byte
}

func writeTypedWorksheet(ctx context.Context, writer io.Writer, sheet Sheet, budget *encodeBudget) error {
	if _, err := io.WriteString(writer, `<worksheet xmlns="`+spreadsheetNS+`"><sheetData>`); err != nil {
		return err
	}
	var encoder xlsxSheetEncoder
	if err := budget.rows(ctx, sheet, func(rowNumber int, row []Value) error {
		tag := append(encoder.scratch[:0], `<row r="`...)
		tag = strconv.AppendInt(tag, int64(rowNumber), decimalRadix)
		tag = append(tag, `">`...)
		if _, err := writer.Write(tag); err != nil {
			return err
		}
		for index, value := range row {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := encoder.writeValue(writer, value); err != nil {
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

func (encoder *xlsxSheetEncoder) writeValue(writer io.Writer, value Value) error {
	switch value.Kind {
	case KindBlank:
		_, err := io.WriteString(writer, `<c/>`)
		return err
	case KindText:
		return writeXLSXTextCell(writer, value.Text)
	case KindNumber:
		return encoder.writeNumberCell(writer, value.Number)
	case KindBool:
		if value.Bool {
			_, err := io.WriteString(writer, `<c t="b"><v>1</v></c>`)
			return err
		}
		_, err := io.WriteString(writer, `<c t="b"><v>0</v></c>`)
		return err
	case KindTimestamp:
		return encoder.writeTimestampCell(writer, value.Time)
	default:
		return fmt.Errorf("unknown cell kind %d", value.Kind)
	}
}

func writeXLSXTextCell(writer io.Writer, text string) error {
	units := 0
	for _, char := range text {
		units += utf16.RuneLen(char)
		if units > maxXLSXTextUnits {
			return fmt.Errorf("XLSX text exceeds %d UTF-16 units: %w", maxXLSXTextUnits, ErrLimit)
		}
	}
	if _, err := io.WriteString(writer, `<c t="inlineStr"><is><t xml:space="preserve">`); err != nil {
		return err
	}
	escaped := escapeXLSXText(text)
	if isPlainXMLASCII(escaped) {
		if _, err := io.WriteString(writer, escaped); err != nil {
			return err
		}
	} else if err := xml.EscapeText(writer, []byte(escaped)); err != nil {
		return err
	}
	_, err := io.WriteString(writer, `</t></is></c>`)
	return err
}

func isPlainXMLASCII(value string) bool {
	for index := range len(value) {
		ch := value[index]
		if ch < ' ' || ch >= 0x7f {
			return false
		}
		switch ch {
		case '<', '>', '&', '"', '\'':
			return false
		}
	}
	return true
}

func (encoder *xlsxSheetEncoder) writeNumberCell(writer io.Writer, number float64) error {
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return errors.New("spreadsheet number must be finite")
	}
	cell := append(encoder.scratch[:0], `<c><v>`...)
	cell = strconv.AppendFloat(cell, number, 'f', -1, float64BitSize)
	cell = append(cell, `</v></c>`...)
	_, err := writer.Write(cell)
	return err
}

func (encoder *xlsxSheetEncoder) writeTimestampCell(writer io.Writer, timestamp time.Time) error {
	date, err := spreadsheetTime(timestamp)
	if err != nil {
		return err
	}
	serial := float64(date.UnixMilli()-excelEpoch.UnixMilli()) / millisPerDay
	if !date.Before(excelLeapCutover) {
		serial++
	}
	cell := append(encoder.scratch[:0], `<c s="`+xlsxTimestampStyleID+`"><v>`...)
	cell = strconv.AppendFloat(cell, serial, 'f', -1, float64BitSize)
	cell = append(cell, `</v></c>`...)
	_, err = writer.Write(cell)
	return err
}

func escapeXLSXText(value string) string {
	var result strings.Builder
	start := 0
	for index := 0; index+xlsxEscapeTokenLen <= len(value); index++ {
		if value[index:index+xlsxEscapeHexStart] != "_x" || value[index+xlsxEscapeHexEnd] != '_' {
			continue
		}
		if _, err := strconv.ParseUint(value[index+xlsxEscapeHexStart:index+xlsxEscapeHexEnd], 16, xlsxEscapeHexBits); err != nil {
			continue
		}
		result.WriteString(value[start:index])
		result.WriteString(xlsxEscapedUnderscore)
		start = index + 1
	}
	if start == 0 {
		return value
	}
	result.WriteString(value[start:])
	return result.String()
}

func writeXLSXScaffold(part func(string, func(io.Writer) error) error, names []string) error {
	const rootRelationships = `<Relationships xmlns="` + packageRelationshipNS + `">` +
		`<Relationship Id="rId1" Type="` + relationshipNS + `/officeDocument" Target="xl/workbook.xml"/>` +
		`</Relationships>`
	for _, entry := range []struct{ name, content string }{
		{"_rels/.rels", rootRelationships},
		{"xl/styles.xml", xlsxStyles},
	} {
		if err := part(entry.name, func(output io.Writer) error {
			_, err := io.WriteString(output, entry.content)
			return err
		}); err != nil {
			return err
		}
	}
	const contentTypesHeader = `<Types xmlns="` + contentTypeNS + `">` +
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
		`<Override PartName="/xl/workbook.xml" ContentType="` + xlsxContentType + `sheet.main+xml"/>` +
		`<Override PartName="/xl/styles.xml" ContentType="` + xlsxContentType + `styles+xml"/>`
	if err := part("[Content_Types].xml", func(output io.Writer) error {
		return writeIndexedPart(output, contentTypesHeader, `</Types>`, names, func(index int, _ string) error {
			_, err := fmt.Fprintf(output, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="`+xlsxContentType+`worksheet+xml"/>`, index)
			return err
		})
	}); err != nil {
		return err
	}
	const workbookRelsHeader = `<Relationships xmlns="` + packageRelationshipNS + `">` +
		`<Relationship Id="styles" Type="` + relationshipNS + `/styles" Target="styles.xml"/>`
	if err := part("xl/_rels/workbook.xml.rels", func(output io.Writer) error {
		return writeIndexedPart(output, workbookRelsHeader, `</Relationships>`, names, func(index int, _ string) error {
			_, err := fmt.Fprintf(output, `<Relationship Id="rId%d" Type="`+relationshipNS+`/worksheet" Target="worksheets/sheet%d.xml"/>`, index, index)
			return err
		})
	}); err != nil {
		return err
	}
	const workbookHeader = `<workbook xmlns="` + spreadsheetNS + `" xmlns:r="` + relationshipNS + `"><sheets>`
	return part("xl/workbook.xml", func(output io.Writer) error {
		return writeIndexedPart(output, workbookHeader, `</sheets></workbook>`, names, func(index int, name string) error {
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
