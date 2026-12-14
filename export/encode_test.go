package export

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func TestEncodeCSVTypedAndNeutralized(t *testing.T) {
	values := []Value{
		{Kind: KindText, Text: "=SUM(A1)"},
		{Kind: KindText, Text: " @cmd"},
		{Kind: KindText, Text: "+1"},
		{Kind: KindText, Text: "-1"},
		{Kind: KindText, Text: " \t=1"},
		{Kind: KindText, Text: "\r=1"},
		{},
		{Kind: KindNumber, Number: -12.5},
		{Kind: KindBool, Bool: true},
		{Kind: KindTimestamp, Time: time.Date(2026, 12, 4, 12, 3, 4, 123000000, time.FixedZone("east", 3600))},
	}
	var output bytes.Buffer
	sheet := Sheet{Headers: []string{"=heading"}, Rows: slices.Values([][]Value{values})}
	if err := EncodeCSV(t.Context(), &output, sheet, EncodeOptions{}); err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(&output)
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	want := []string{"'=SUM(A1)", "' @cmd", "'+1", "'-1", "' \t=1", "'\r=1", "", "-12.5", "true", "2026-12-04T11:03:04.123Z"}
	if err != nil || len(rows) != 2 || !slices.Equal(rows[0], []string{"'=heading"}) || !slices.Equal(rows[1], want) {
		t.Fatalf("CSV = %q, %v; want header and %q", rows, err, want)
	}
}

func TestValueConstructors(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	if got := TextValue("abc"); got.Kind != KindText || got.Text != "abc" {
		t.Fatalf("TextValue = %+v", got)
	}
	if got := BoolValue(true); got.Kind != KindBool || !got.Bool {
		t.Fatalf("BoolValue = %+v", got)
	}
	if got := NumberValue(3.5); got.Kind != KindNumber || got.Number != 3.5 {
		t.Fatalf("NumberValue = %+v", got)
	}
	if got := IntValue(42); got.Kind != KindNumber || got.Number != 42 {
		t.Fatalf("IntValue = %+v", got)
	}
	if got := TimeValue(now); got.Kind != KindTimestamp || !got.Time.Equal(now) {
		t.Fatalf("TimeValue(now) = %+v", got)
	}
	if got := TimeValue(time.Time{}); got.Kind != KindBlank {
		t.Fatalf("TimeValue(zero) = %+v, want KindBlank", got)
	}
}

func TestEncodeMultiSectionCSVAndXLSX(t *testing.T) {
	sections := []Section{
		{
			RecordType: "summary",
			Sheet: Sheet{
				Name:    "Summary",
				Headers: []string{"field", "value"},
				Rows:    slices.Values([][]Value{{TextValue("status"), TextValue("ok")}}),
			},
		},
		{
			RecordType: "item",
			Sheet: Sheet{
				Name:    "Items",
				Headers: []string{"name", "value"},
				Rows:    slices.Values([][]Value{{TextValue("alpha"), IntValue(7)}}),
			},
		},
	}

	var csvBuf bytes.Buffer
	if err := EncodeMultiSectionCSV(t.Context(), &csvBuf, sections, EncodeOptions{}); err != nil {
		t.Fatalf("EncodeMultiSectionCSV: %v", err)
	}
	rows, err := csv.NewReader(&csvBuf).ReadAll()
	if err != nil {
		t.Fatalf("parse CSV: %v", err)
	}
	wantCSV := [][]string{
		{"record_type", "field", "value", "name"},
		{"summary", "status", "ok", ""},
		{"item", "", "7", "alpha"},
	}
	if len(rows) != len(wantCSV) {
		t.Fatalf("rows = %q, want %q", rows, wantCSV)
	}
	for i := range wantCSV {
		if !slices.Equal(rows[i], wantCSV[i]) {
			t.Fatalf("row[%d] = %q, want %q", i, rows[i], wantCSV[i])
		}
	}

	var xlsxBuf bytes.Buffer
	if err := EncodeSectionsXLSX(t.Context(), &xlsxBuf, sections, EncodeOptions{}); err != nil {
		t.Fatalf("EncodeSectionsXLSX: %v", err)
	}
	book, err := ReadXLSXBytes(xlsxBuf.Bytes())
	if err != nil || len(book.Sheets) != 2 || book.Sheets[0].Name != "Summary" || book.Sheets[1].Name != "Items" {
		t.Fatalf("book = %+v, err = %v", book, err)
	}
}

func TestEncodeCSVByteLimits(t *testing.T) {
	sheet := Sheet{Headers: []string{"=hello"}}
	for name, options := range map[string]EncodeOptions{"output": {MaxBytes: 7}, "prefix": {MaxCSVCellBytes: 6}} {
		t.Run(name, func(t *testing.T) {
			var output strings.Builder
			if err := EncodeCSV(t.Context(), &output, sheet, options); !errors.Is(err, ErrLimit) || output.Len() != 0 {
				t.Fatalf("limited CSV = %q, %v", output.String(), err)
			}
		})
	}
}

func TestEncodeXLSXReadBack(t *testing.T) {
	march := time.Date(1900, 3, 1, 0, 0, 0, 0, time.UTC)
	feb := march.AddDate(0, 0, -1)
	local := time.Date(2026, 12, 4, 12, 3, 4, 123000000, time.FixedZone("east", 3600))
	values := []Value{
		{},
		{Kind: KindText, Text: "=SUM(A1)"},
		{Kind: KindText, Text: "@cmd"},
		{Kind: KindText, Text: "+1"},
		{Kind: KindText, Text: "-1"},
		{Kind: KindText, Text: "\t=1"},
		{Kind: KindText, Text: "\r=1"},
		{Kind: KindNumber, Number: -12.5},
		{Kind: KindBool, Bool: true},
		{Kind: KindBool},
		{Kind: KindTimestamp, Time: feb},
		{Kind: KindTimestamp, Time: march},
		{Kind: KindTimestamp, Time: local},
		{Kind: KindText, Text: "a\x00\x01\xff<&\ufffe_x0041_"},
		{Kind: KindText},
	}
	sheets := []Sheet{
		{Name: "Data", Headers: []string{"=heading"}, Rows: slices.Values([][]Value{values})},
		{Name: "data", Headers: []string{"second"}},
		{Name: "History"},
	}
	var output bytes.Buffer
	if err := EncodeXLSX(t.Context(), &output, sheets, EncodeOptions{}); err != nil {
		t.Fatal(err)
	}
	workbook, err := ReadXLSXBytes(output.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(workbook.Sheets) != 3 || workbook.Sheets[0].Name != "Data" || workbook.Sheets[1].Name != "data 2" || workbook.Sheets[2].Name != "History 2" {
		t.Fatalf("sheets = %+v", workbook.Sheets)
	}
	values[12].Time = local.UTC()
	values[13].Text = "a\ufffd\ufffd\ufffd<&\ufffd_x0041_"
	rows := workbook.Sheets[0].Rows
	if len(rows) != 2 || !slices.Equal(rows[0], []Value{{Kind: KindText, Text: "=heading"}}) || !slices.Equal(rows[1], values) {
		t.Fatalf("first sheet rows = %+v; want header and %+v", rows, values)
	}
	file, err := excelize.OpenReader(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	})
	for cell, want := range map[string]string{"B2": "=SUM(A1)", "K2": "59", "L2": "61", "N2": values[13].Text} {
		if got, err := file.GetCellValue("Data", cell, excelize.Options{RawCellValue: true}); err != nil || got != want {
			t.Errorf("Excelize Data!%s = %q, %v; want %q", cell, got, err, want)
		}
	}
}

func TestEncodeRowColumnAndCellLimits(t *testing.T) {
	sheet := Sheet{Headers: []string{"A", "B"}, Rows: slices.Values([][]Value{{{}, {}}, {{}}})}
	for name, options := range map[string]EncodeOptions{"rows": {MaxRows: 2}, "columns": {MaxColumns: 1}, "cells": {MaxCells: 4}} {
		t.Run(name, func(t *testing.T) {
			if err := EncodeCSV(t.Context(), io.Discard, sheet, options); !errors.Is(err, ErrLimit) {
				t.Errorf("CSV error = %v, want ErrLimit", err)
			}
			var output bytes.Buffer
			if err := EncodeXLSX(t.Context(), &output, []Sheet{sheet}, options); !errors.Is(err, ErrLimit) {
				t.Errorf("XLSX error = %v, want ErrLimit", err)
			}
			assertUnfinishedXLSX(t, output.Bytes())
		})
	}
	header := Sheet{Headers: []string{"one"}}
	if err := EncodeXLSX(t.Context(), io.Discard, []Sheet{header, header}, EncodeOptions{MaxCells: 1}); !errors.Is(err, ErrLimit) {
		t.Errorf("workbook cell limit error = %v", err)
	}
}

func TestEncodeXLSXTextAndArchiveLimits(t *testing.T) {
	// Each non-BMP rune occupies two UTF-16 code units.
	text := strings.Repeat("\U0001f600", 16_383) + "x"
	sheet := Sheet{Headers: []string{text}}
	var output bytes.Buffer
	if err := EncodeXLSX(t.Context(), &output, []Sheet{sheet}, EncodeOptions{}); err != nil {
		t.Fatal(err)
	}
	workbook, err := ReadXLSXBytes(output.Bytes())
	if err != nil || workbook.Sheets[0].Rows[0][0].Text != text {
		t.Fatalf("read UTF-16 boundary: %v", err)
	}
	// The compressible fixture fits the ZIP byte budget but not the XML budget.
	compressedSize := int64(output.Len())
	output.Reset()
	if err := EncodeXLSX(t.Context(), &output, []Sheet{sheet}, EncodeOptions{MaxBytes: compressedSize}); !errors.Is(err, ErrLimit) {
		t.Errorf("uncompressed XLSX byte limit error = %v", err)
	}
	assertUnfinishedXLSX(t, output.Bytes())
	sheet.Headers[0] += "x"
	output.Reset()
	if err := EncodeXLSX(t.Context(), &output, []Sheet{sheet}, EncodeOptions{}); !errors.Is(err, ErrLimit) {
		t.Errorf("UTF-16 overflow error = %v", err)
	}
	assertUnfinishedXLSX(t, output.Bytes())
}

func TestEncodeTimestampOutsideExcelRange(t *testing.T) {
	for _, year := range []int{1899, 10000} {
		t.Run(strconv.Itoa(year), func(t *testing.T) {
			date := Value{Kind: KindTimestamp, Time: time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)}
			sheet := Sheet{Rows: slices.Values([][]Value{{date}})}
			if err := EncodeCSV(t.Context(), io.Discard, sheet, EncodeOptions{}); err == nil {
				t.Error("CSV accepted an out-of-range timestamp")
			}
			// A small MaxCSVCellBytes must still surface the invalid timestamp error rather than ErrLimit.
			if err := EncodeCSV(t.Context(), io.Discard, sheet, EncodeOptions{MaxCSVCellBytes: 8}); err == nil || errors.Is(err, ErrLimit) {
				t.Errorf("CSV invalid timestamp with tight cell limit = %v, want range error", err)
			}
			if err := EncodeXLSX(t.Context(), io.Discard, []Sheet{sheet}, EncodeOptions{}); err == nil {
				t.Error("XLSX accepted an out-of-range timestamp")
			}
		})
	}
}

func TestReadXLSXRejectsSpoofedUncompressedSizeAndStreamOverflow(t *testing.T) {
	remaining := int64(16)
	bounded := &byteBudgetReader{
		reader:    strings.NewReader(strings.Repeat("x", 32)),
		remaining: &remaining,
	}
	if _, err := io.ReadAll(bounded); !errors.Is(err, ErrLimit) {
		t.Fatalf("byteBudgetReader overflow error = %v, want ErrLimit", err)
	}

	var deflated bytes.Buffer
	compressor, err := flate.NewWriter(&deflated, flate.BestSpeed)
	if err != nil {
		t.Fatal(err)
	}
	payload := `<worksheet xmlns="` + spreadsheetNS + `"><sheetData>` + strings.Repeat(" ", 4096) + `</sheetData></worksheet>`
	if _, err := io.WriteString(compressor, payload); err != nil {
		t.Fatal(err)
	}
	if err := compressor.Close(); err != nil {
		t.Fatal(err)
	}

	var archiveBuf bytes.Buffer
	writer := zip.NewWriter(&archiveBuf)
	workbookEntry, err := writer.Create("xl/workbook.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(workbookEntry, `<workbook xmlns="`+spreadsheetNS+`"><sheets><sheet name="Bomb" sheetId="1" r:id="rId1"/></sheets></workbook>`); err != nil {
		t.Fatal(err)
	}
	rawSheet, err := writer.CreateRaw(&zip.FileHeader{
		Name:               "xl/worksheets/sheet1.xml",
		Method:             zip.Deflate,
		CompressedSize64:   uint64(deflated.Len()),
		UncompressedSize64: 16,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rawSheet.Write(deflated.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadXLSXBytes(archiveBuf.Bytes()); err == nil {
		t.Fatal("ReadXLSXBytes accepted an archive with a spoofed UncompressedSize64 header")
	}
}

func TestEncodeXLSXCancellationDoesNotFinalize(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var output bytes.Buffer
	var yielded int
	sheet := Sheet{Rows: func(yield func([]Value) bool) {
		for index := range 12_000 {
			if output.Len() > 0 {
				cancel()
			}
			label := fmt.Sprintf("%x", sha256.Sum256([]byte(strconv.Itoa(index))))
			yielded++
			if !yield([]Value{{Kind: KindText, Text: label}}) {
				return
			}
		}
	}}
	if err := EncodeXLSX(ctx, &output, []Sheet{sheet}, EncodeOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled XLSX error = %v, consumed %d rows", err, yielded)
	}
	if output.Len() == 0 || yielded >= 12_000 {
		t.Fatalf("expected partial streamed output; %d bytes and %d rows", output.Len(), yielded)
	}
	assertUnfinishedXLSX(t, output.Bytes())
}

func TestEncodeCSVBlankAndTrustedText(t *testing.T) {
	sheet := Sheet{Rows: slices.Values([][]Value{{{}}, {{Kind: KindText, Text: "=trusted"}}})}
	var output strings.Builder
	if err := EncodeCSV(t.Context(), &output, sheet, EncodeOptions{AllowCSVFormulas: true}); err != nil || output.String() != "\"\"\n=trusted\n" {
		t.Fatalf("trusted CSV = %q, %v", output.String(), err)
	}
}

func TestEncodeCSVStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var output bytes.Buffer
	sheet := Sheet{Rows: func(yield func([]Value) bool) {
		if !yield([]Value{{Kind: KindText, Text: strings.Repeat("a", 8192)}}) {
			return
		}
		cancel()
		if yield([]Value{{Kind: KindText, Text: "not written"}}) {
			t.Error("CSV iterator did not stop on cancellation")
		}
	}}
	if err := EncodeCSV(ctx, &output, sheet, EncodeOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled CSV error = %v", err)
	}
	if output.Len() == 0 || bytes.Contains(output.Bytes(), []byte("not written")) {
		t.Errorf("unexpected partial CSV output (%d bytes)", output.Len())
	}
}

func TestEncodeShortWriter(t *testing.T) {
	sink := encodeWriteFunc(func(data []byte) (int, error) { return len(data) - 1, nil })
	sheet := Sheet{Headers: []string{"header"}}
	if err := EncodeCSV(t.Context(), sink, sheet, EncodeOptions{}); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("short CSV write error = %v", err)
	}
	if err := EncodeXLSX(t.Context(), sink, []Sheet{sheet}, EncodeOptions{}); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("short XLSX write error = %v", err)
	}
}

func assertUnfinishedXLSX(t *testing.T, data []byte) {
	t.Helper()
	if _, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err == nil {
		t.Fatal("partial output is a finalized ZIP archive")
	}
}
