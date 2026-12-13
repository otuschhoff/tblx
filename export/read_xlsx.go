package export

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	// minExcelSerial is 1900-01-01 in Excel's 1900 date system.
	minExcelSerial = 1
	// excelLotusLeapSerial is the nonexistent 1900-02-29 serial inherited from Lotus 1-2-3.
	excelLotusLeapSerial = 60
	// excelPostLeapSerial is 1900-03-01, the first serial after the leap-year discontinuity.
	excelPostLeapSerial = 61
	// maxExcelSerialExclusive is the exclusive upper bound (10000-01-01 00:00:00 UTC).
	maxExcelSerialExclusive = 2_958_466
)

// Workbook is the read-back representation of a workbook produced by EncodeXLSX.
type Workbook struct {
	Sheets []WorkbookSheet
}

// WorkbookSheet contains worksheet rows in order, including any header row.
type WorkbookSheet struct {
	Name string
	Rows [][]Value
}

// ReadXLSXBytes reads the typed XLSX format produced by EncodeXLSX. It is a
// bounded test helper, not a general XLSX reader; formulas, shared strings,
// and arbitrary worksheet layouts are not supported.
func ReadXLSXBytes(data []byte) (*Workbook, error) {
	return ReadXLSX(bytes.NewReader(data), int64(len(data)))
}

// ReadXLSX is the ReaderAt form of ReadXLSXBytes. It uses the default encoder
// limits for archive bytes, decompressed XML bytes, and cell count.
func ReadXLSX(reader io.ReaderAt, size int64) (*Workbook, error) {
	if size < 0 || size > defaultEncodeBytes {
		return nil, fmt.Errorf("XLSX archive bytes: %w", ErrLimit)
	}
	archive, err := zip.NewReader(reader, size)
	if err != nil {
		return nil, fmt.Errorf("open XLSX: %w", err)
	}
	parts, err := indexXLSXParts(archive.File)
	if err != nil {
		return nil, err
	}
	remainingBytes := int64(defaultEncodeBytes)
	names, err := readXLSXSheetNames(parts, &remainingBytes)
	if err != nil {
		return nil, err
	}
	sheets, err := readXLSXWorksheets(parts, names, &remainingBytes)
	if err != nil {
		return nil, err
	}
	return &Workbook{Sheets: sheets}, nil
}

func indexXLSXParts(files []*zip.File) (map[string]*zip.File, error) {
	parts := make(map[string]*zip.File, len(files))
	remaining := uint64(defaultEncodeBytes)
	for _, part := range files {
		if part.UncompressedSize64 > remaining {
			return nil, fmt.Errorf("XLSX uncompressed bytes: %w", ErrLimit)
		}
		remaining -= part.UncompressedSize64
		if _, exists := parts[part.Name]; exists {
			return nil, fmt.Errorf("duplicate XLSX part %q", part.Name)
		}
		parts[part.Name] = part
	}
	return parts, nil
}

func readXLSXSheetNames(parts map[string]*zip.File, remainingBytes *int64) ([]string, error) {
	var names []string
	err := readXLSXPart(parts["xl/workbook.xml"], "workbook", remainingBytes, func(_ *xml.Decoder, element xml.StartElement) error {
		if element.Name.Local != "sheet" {
			return nil
		}
		for _, attribute := range element.Attr {
			if attribute.Name.Local == "name" {
				if len(names) == len(parts) {
					return errors.New("more XLSX sheets than archive parts")
				}
				names = append(names, unescapeXLSXText(attribute.Value))
				return nil
			}
		}
		return errors.New("missing XLSX sheet name")
	})
	if err != nil {
		return nil, fmt.Errorf("read XLSX workbook: %w", err)
	}
	if len(names) == 0 {
		return nil, errors.New("XLSX workbook has no sheets")
	}
	return names, nil
}

func readXLSXWorksheets(parts map[string]*zip.File, names []string, remainingBytes *int64) ([]WorkbookSheet, error) {
	sheets := make([]WorkbookSheet, 0, len(names))
	cells := (EncodeOptions{}).defaults().MaxCells
	for index, name := range names {
		sheet := WorkbookSheet{Name: name}
		partName := fmt.Sprintf("xl/worksheets/sheet%d.xml", index+1)
		err := readXLSXPart(parts[partName], "worksheet", remainingBytes, func(decoder *xml.Decoder, element xml.StartElement) error {
			if element.Name.Local != "row" {
				return nil
			}
			if len(sheet.Rows) == maxSheetRows {
				return fmt.Errorf("XLSX rows: %w", ErrLimit)
			}
			row, err := readXLSXRow(decoder, &cells)
			if err != nil {
				return err
			}
			sheet.Rows = append(sheet.Rows, row)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("read XLSX sheet %q: %w", name, err)
		}
		sheets = append(sheets, sheet)
	}
	return sheets, nil
}

type byteBudgetReader struct {
	reader    io.Reader
	remaining *int64
}

func (bounded *byteBudgetReader) Read(data []byte) (int, error) {
	if *bounded.remaining < 0 {
		return 0, fmt.Errorf("XLSX uncompressed bytes: %w", ErrLimit)
	}
	limit := *bounded.remaining + 1
	if int64(len(data)) > limit {
		data = data[:limit]
	}
	readBytes, err := bounded.reader.Read(data)
	*bounded.remaining -= int64(readBytes)
	if *bounded.remaining < 0 {
		return readBytes, fmt.Errorf("XLSX uncompressed bytes: %w", ErrLimit)
	}
	return readBytes, err
}

func readXLSXPart(part *zip.File, root string, remainingBytes *int64, visit func(*xml.Decoder, xml.StartElement) error) (err error) {
	if part == nil {
		return fmt.Errorf("missing XLSX %s part", root)
	}
	reader, err := part.Open()
	if err != nil {
		return err
	}
	defer closeExport(reader, &err)
	decoder := xml.NewDecoder(&byteBudgetReader{reader: reader, remaining: remainingBytes})
	seenRoot := false
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) && seenRoot {
			return nil
		}
		if err != nil {
			return err
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if !seenRoot {
			if element.Name != (xml.Name{Space: spreadsheetNS, Local: root}) {
				return fmt.Errorf("invalid XLSX %s XML root", root)
			}
			seenRoot = true
			continue
		}
		if err := visit(decoder, element); err != nil {
			return err
		}
	}
}

func readXLSXRow(decoder *xml.Decoder, cells *int) ([]Value, error) {
	var row []Value
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch element := token.(type) {
		case xml.StartElement:
			if element.Name.Local != "c" {
				return nil, fmt.Errorf("unexpected XLSX row element %q", element.Name.Local)
			}
			if *cells == 0 || len(row) == maxSheetColumns {
				return nil, fmt.Errorf("XLSX cells: %w", ErrLimit)
			}
			var cell xlsxReadCell
			if err := decoder.DecodeElement(&cell, &element); err != nil {
				return nil, err
			}
			value, err := cell.value()
			if err != nil {
				return nil, err
			}
			row = append(row, value)
			*cells--
		case xml.EndElement:
			return row, nil
		}
	}
}

type xlsxReadCell struct {
	Type    string  `xml:"t,attr"`
	Style   string  `xml:"s,attr"`
	Text    string  `xml:"is>t"`
	Raw     string  `xml:"v"`
	Formula *string `xml:"f"`
}

func (cell xlsxReadCell) value() (Value, error) {
	if cell.Formula != nil {
		return Value{}, errors.New("XLSX formula cells are unsupported")
	}
	switch cell.Type {
	case "inlineStr":
		return Value{Kind: KindText, Text: unescapeXLSXText(cell.Text)}, nil
	case "b":
		if cell.Raw != "0" && cell.Raw != "1" {
			return Value{}, errors.New("invalid XLSX boolean")
		}
		return Value{Kind: KindBool, Bool: cell.Raw == "1"}, nil
	case "", "n":
		if cell.Raw == "" {
			return Value{}, nil
		}
		number, err := strconv.ParseFloat(cell.Raw, 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return Value{}, fmt.Errorf("invalid XLSX number %q", cell.Raw)
		}
		if cell.Style == xlsxTimestampStyleID {
			return readXLSXTimestamp(number)
		}
		return Value{Kind: KindNumber, Number: number}, nil
	default:
		return Value{}, fmt.Errorf("unsupported XLSX cell type %q", cell.Type)
	}
}

func readXLSXTimestamp(serial float64) (Value, error) {
	if serial < minExcelSerial || (serial >= excelLotusLeapSerial && serial < excelPostLeapSerial) || serial >= maxExcelSerialExclusive {
		return Value{}, errors.New("invalid XLSX timestamp serial")
	}
	if serial >= excelPostLeapSerial {
		serial--
	}
	date, err := spreadsheetTime(time.UnixMilli(excelEpoch.UnixMilli() + int64(math.Round(serial*millisPerDay))))
	return Value{Kind: KindTimestamp, Time: date}, err
}

func unescapeXLSXText(value string) string {
	return strings.ReplaceAll(value, xlsxEscapedUnderscore, "_")
}
