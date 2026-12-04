package export

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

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
	var err error
	switch value.Kind {
	case KindBlank:
	case KindText:
		field = value.Text
		if len(field) > options.MaxCSVCellBytes {
			return "", fmt.Errorf("CSV field bytes: %w", ErrLimit)
		}
		if !utf8.ValidString(field) {
			return "", fmt.Errorf("invalid UTF-8 in CSV text")
		}
		if !options.AllowCSVFormulas && needsCSVQuote(field) {
			if len(field) == options.MaxCSVCellBytes {
				return "", fmt.Errorf("CSV field bytes with formula protection: %w", ErrLimit)
			}
			field = "'" + field
		}
	case KindNumber:
		field, err = finiteDecimal(value.Number)
	case KindBool:
		field = strconv.FormatBool(value.Bool)
	case KindTimestamp:
		var date time.Time
		date, err = spreadsheetTime(value.Time)
		field = date.Format(time.RFC3339Nano)
	default:
		return "", fmt.Errorf("unknown cell kind %d", value.Kind)
	}
	if len(field) > options.MaxCSVCellBytes {
		return "", fmt.Errorf("CSV field bytes: %w", ErrLimit)
	}
	return field, err
}

func needsCSVQuote(value string) bool {
	remainder := strings.TrimLeftFunc(value, func(char rune) bool {
		return char != '\t' && char != '\r' && unicode.IsSpace(char)
	})
	first, _ := utf8.DecodeRuneInString(remainder)
	return strings.ContainsRune("=+-@\t\r", first)
}
