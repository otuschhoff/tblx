package export

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"math"
	"strconv"
	"time"
)

// Default and spreadsheet format limits applied by [EncodeCSV], [EncodeXLSX], and [ReadXLSX].
const (
	// DefaultMaxBytes limits CSV bytes, XLSX archive bytes, and total uncompressed XLSX bytes.
	DefaultMaxBytes = 64 << 20
	// MaxSheetRows is Excel's maximum worksheet row count, including headers.
	MaxSheetRows = 1_048_576
	// MaxSheetColumns is Excel's maximum worksheet column count.
	MaxSheetColumns = 16_384
	// DefaultMaxCells limits cells across the entire CSV file or workbook.
	DefaultMaxCells = 1_000_000
	// DefaultMaxCSVCellBytes limits UTF-8 bytes per CSV cell before quoting, including formula protection.
	DefaultMaxCSVCellBytes = 1 << 20
	// MaxXLSXCellUTF16Units limits XLSX text cells to Excel's maximum UTF-16 code-unit length.
	MaxXLSXCellUTF16Units = 32_767
)

const (
	minSpreadsheetYear = 1900
	maxSpreadsheetYear = 9999
)

// ErrLimit indicates that a configured or spreadsheet format limit was exceeded.
var ErrLimit = errors.New("spreadsheet export limit exceeded")

// ValueKind identifies the active field of a Value. Its zero value is blank.
type ValueKind uint8

// Supported spreadsheet cell value kinds.
const (
	KindBlank ValueKind = iota
	KindText
	KindNumber
	KindBool
	KindTimestamp
)

// Value is a typed spreadsheet cell. Number uses finite float64 values.
type Value struct {
	Kind   ValueKind
	Text   string
	Number float64
	Bool   bool
	Time   time.Time
}

// TextValue returns a [KindText] spreadsheet cell value.
func TextValue(value string) Value { return Value{Kind: KindText, Text: value} }

// BoolValue returns a [KindBool] spreadsheet cell value.
func BoolValue(value bool) Value { return Value{Kind: KindBool, Bool: value} }

// NumberValue returns a [KindNumber] spreadsheet cell value.
func NumberValue(value float64) Value { return Value{Kind: KindNumber, Number: value} }

// IntValue returns a [KindNumber] spreadsheet cell value from an integer.
func IntValue(value int) Value { return Value{Kind: KindNumber, Number: float64(value)} }

// TimeValue returns a [KindTimestamp] spreadsheet cell value, or a blank
// [Value] when t is zero.
func TimeValue(t time.Time) Value {
	if t.IsZero() {
		return Value{}
	}
	return Value{Kind: KindTimestamp, Time: t}
}

// Sheet supplies optional text headers and a synchronous row iterator. Rows may
// be ragged and the iterator may reuse its row slice after yield returns.
type Sheet struct {
	Name    string
	Headers []string
	Rows    iter.Seq[[]Value]
}

// EncodeOptions bounds writer-based exports. Nonpositive limits use defaults:
// 64 MiB bytes, 1,048,576 rows per sheet, 16,384 columns, 1,000,000 cells
// across the export, and 1 MiB per CSV field before quoting. Row and column
// limits cannot exceed Excel's limits. Blank values count toward the cell limit.
type EncodeOptions struct {
	MaxBytes        int64
	MaxRows         int
	MaxColumns      int
	MaxCells        int
	MaxCSVCellBytes int
	// AllowCSVFormulas disables neutralization for trusted CSV text and headers.
	AllowCSVFormulas bool
}

func (options EncodeOptions) defaults() EncodeOptions {
	if options.MaxBytes <= 0 {
		options.MaxBytes = DefaultMaxBytes
	}
	if options.MaxRows <= 0 || options.MaxRows > MaxSheetRows {
		options.MaxRows = MaxSheetRows
	}
	if options.MaxColumns <= 0 || options.MaxColumns > MaxSheetColumns {
		options.MaxColumns = MaxSheetColumns
	}
	if options.MaxCells <= 0 {
		options.MaxCells = DefaultMaxCells
	}
	if options.MaxCSVCellBytes <= 0 {
		options.MaxCSVCellBytes = DefaultMaxCSVCellBytes
	}
	return options
}

type encodeBudget struct {
	options EncodeOptions
	cells   int
}

func (budget *encodeBudget) rows(ctx context.Context, sheet Sheet, emit func(int, []Value) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	rowNumber := 0
	reserve := func(columns int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if rowNumber == budget.options.MaxRows || columns > budget.options.MaxColumns || columns > budget.options.MaxCells-budget.cells {
			return fmt.Errorf("row %d (%d columns): %w", rowNumber+1, columns, ErrLimit)
		}
		rowNumber++
		budget.cells += columns
		return nil
	}
	if len(sheet.Headers) != 0 {
		if err := reserve(len(sheet.Headers)); err != nil {
			return err
		}
		header := make([]Value, len(sheet.Headers))
		for index, text := range sheet.Headers {
			header[index] = Value{Kind: KindText, Text: text}
		}
		if err := emit(rowNumber, header); err != nil {
			return err
		}
	}
	if sheet.Rows != nil {
		for row := range sheet.Rows {
			if err := reserve(len(row)); err != nil {
				return err
			}
			if err := emit(rowNumber, row); err != nil {
				return err
			}
		}
	}
	return ctx.Err()
}

type encodeWriter struct {
	writer    io.Writer
	remaining int64
}

func (writer *encodeWriter) write(ctx context.Context, data []byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if int64(len(data)) > writer.remaining {
		return 0, fmt.Errorf("output bytes: %w", ErrLimit)
	}
	written, err := writer.writer.Write(data)
	writer.remaining -= int64(written)
	if err == nil && written != len(data) {
		err = io.ErrShortWrite
	}
	return written, err
}

type encodeWriteFunc func([]byte) (int, error)

func (write encodeWriteFunc) Write(data []byte) (int, error) { return write(data) }

func finiteDecimal(value float64) (string, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "", errors.New("spreadsheet number must be finite")
	}
	return strconv.FormatFloat(value, 'f', -1, 64), nil
}

func spreadsheetTime(value time.Time) (time.Time, error) {
	value = value.UTC()
	if value.Year() < minSpreadsheetYear || value.Year() > maxSpreadsheetYear {
		return time.Time{}, errors.New("spreadsheet timestamp UTC year must be within 1900-9999")
	}
	return value, nil
}
