package export

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Section pairs a logical record-type discriminator (emitted in the leading
// "record_type" column by [EncodeMultiSectionCSV]) with a [Sheet] (written as
// an individual worksheet by [EncodeSectionsXLSX]).
type Section struct {
	RecordType string
	Sheet      Sheet
}

// EncodeMultiSectionCSV merges multiple [Section]s into a single flat CSV
// stream with a leading "record_type" column followed by the deduplicated
// union of all section headers in first-seen order.
func EncodeMultiSectionCSV(ctx context.Context, writer io.Writer, sections []Section, options EncodeOptions) error {
	headers, index := multiSectionCSVColumns(sections)
	sheet := Sheet{
		Headers: headers,
		Rows: func(yield func([]Value) bool) {
			row := make([]Value, len(headers))
			for _, section := range sections {
				if section.Sheet.Rows == nil {
					continue
				}
				for cells := range section.Sheet.Rows {
					clear(row)
					row[0] = TextValue(section.RecordType)
					for i, cell := range cells {
						if i < len(section.Sheet.Headers) {
							row[index[section.Sheet.Headers[i]]] = cell
						}
					}
					if !yield(row) {
						return
					}
				}
			}
		},
	}
	return EncodeCSV(ctx, writer, sheet, options)
}

func multiSectionCSVColumns(sections []Section) ([]string, map[string]int) {
	total := 0
	for _, section := range sections {
		total += len(section.Sheet.Headers)
	}
	headers := make([]string, 1, 1+total)
	headers[0] = "record_type"
	index := make(map[string]int, total)
	for _, section := range sections {
		for _, header := range section.Sheet.Headers {
			if _, found := index[header]; !found {
				index[header] = len(headers)
				headers = append(headers, header)
			}
		}
	}
	return headers, index
}

// EncodeSectionsXLSX writes each [Section.Sheet] as a separate worksheet via
// [EncodeXLSX].
func EncodeSectionsXLSX(ctx context.Context, writer io.Writer, sections []Section, options EncodeOptions) error {
	sheets := make([]Sheet, len(sections))
	for i, section := range sections {
		sheets[i] = section.Sheet
	}
	return EncodeXLSX(ctx, writer, sheets, options)
}

// EncodeCSV writes a sheet to writer without closing it. Text and headers are
// formula-neutralized by default. Rows are consumed only as needed; a writer
// error or cancellation may leave partial CSV output.
func EncodeCSV(ctx context.Context, writer io.Writer, sheet Sheet, options EncodeOptions) error {
	options = options.defaults()
	bounded := encodeWriter{writer: writer, remaining: options.MaxBytes}
	sink := encodeWriteFunc(func(data []byte) (int, error) { return bounded.write(ctx, data) })
	output := csv.NewWriter(sink)
	budget := encodeBudget{options: options}
	var record []string
	err := budget.rows(ctx, sheet, func(rowNumber int, row []Value) error {
		record = slices.Grow(record[:0], len(row))[:len(row)]
		remaining := bounded.remaining
		for index, value := range row {
			if err := ctx.Err(); err != nil {
				return err
			}
			field, err := csvValue(value, options)
			if err != nil {
				return fmt.Errorf("CSV row %d column %d: %w", rowNumber, index+1, err)
			}
			remaining -= int64(len(field))
			if remaining < 0 {
				return fmt.Errorf("CSV row %d bytes: %w", rowNumber, ErrLimit)
			}
			record[index] = field
		}
		if len(record) == 1 && record[0] == "" {
			output.Flush()
			if err := output.Error(); err != nil {
				return err
			}
			_, err := io.WriteString(sink, "\"\"\n")
			return err
		}
		return output.Write(record)
	})
	if err != nil {
		return fmt.Errorf("encode CSV: %w", err)
	}
	output.Flush()
	if err := output.Error(); err != nil {
		return fmt.Errorf("write CSV: %w", err)
	}
	return ctx.Err()
}

func csvValue(value Value, options EncodeOptions) (string, error) {
	var field string
	switch value.Kind {
	case KindBlank:
	case KindText:
		var err error
		field, err = csvTextValue(value.Text, options)
		if err != nil {
			return "", err
		}
	case KindNumber:
		var err error
		field, err = finiteDecimal(value.Number)
		if err != nil {
			return "", err
		}
	case KindBool:
		field = strconv.FormatBool(value.Bool)
	case KindTimestamp:
		date, err := spreadsheetTime(value.Time)
		if err != nil {
			return "", err
		}
		field = date.Format(time.RFC3339Nano)
	default:
		return "", fmt.Errorf("unknown cell kind %d", value.Kind)
	}
	if len(field) > options.MaxCSVCellBytes {
		return "", fmt.Errorf("CSV field bytes: %w", ErrLimit)
	}
	return field, nil
}

func csvTextValue(field string, options EncodeOptions) (string, error) {
	if len(field) > options.MaxCSVCellBytes {
		return "", fmt.Errorf("CSV field bytes: %w", ErrLimit)
	}
	if !utf8.ValidString(field) {
		return "", errors.New("invalid UTF-8 in CSV text")
	}
	if !options.AllowCSVFormulas && needsCSVQuote(field) {
		if len(field) == options.MaxCSVCellBytes {
			return "", fmt.Errorf("CSV field bytes with formula protection: %w", ErrLimit)
		}
		field = "'" + field
	}
	return field, nil
}

func needsCSVQuote(value string) bool {
	remainder := strings.TrimLeftFunc(value, func(char rune) bool {
		return char != '\t' && char != '\r' && unicode.IsSpace(char)
	})
	first, _ := utf8.DecodeRuneInString(remainder)
	return strings.ContainsRune("=+-@\t\r", first)
}
