package tblx_test

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/otuschhoff/tblx"
	"github.com/otuschhoff/tblx/cli"
	"github.com/otuschhoff/tblx/export"
	"github.com/otuschhoff/tblx/guimodel"
)

func benchmarkTable(styled bool) tblx.Table {
	const rowCount = 1000
	model := tblx.Table{
		Columns: tblx.TextColumns("NAME", "USED", "COUNT", "STATE"),
		Rows:    make([]tblx.Row, rowCount),
	}
	for index := range model.Rows {
		count := (rowCount - index) ^ index/2
		var status any = "ready"
		if styled {
			status = tblx.Cell{Text: "ready", Tone: tblx.ToneSuccess, Link: "object://row"}
		}
		model.Rows[index] = tblx.Row{"row " + strconv.Itoa(index), strconv.Itoa(count) + " GB", count, status}
	}
	return model
}

func BenchmarkTableData(b *testing.B) {
	model := benchmarkTable(true)
	for b.Loop() {
		export.DataFor(model)
	}
}

func BenchmarkTablePayload(b *testing.B) {
	for _, variant := range []struct {
		name   string
		styled bool
	}{{name: "plain"}, {name: "styled", styled: true}} {
		b.Run(variant.name, func(b *testing.B) {
			model := benchmarkTable(variant.styled)
			for b.Loop() {
				guimodel.PayloadFor(model)
			}
		})
	}
}

type benchmarkStringer int

func (value benchmarkStringer) String() string { return strconv.Itoa(int(value)) }

func BenchmarkTablePayloadStringer(b *testing.B) {
	model := tblx.Table{Columns: tblx.TextColumns("COUNT"), Rows: make([]tblx.Row, 1000)}
	for index := range model.Rows {
		model.Rows[index] = tblx.Row{benchmarkStringer(index)}
	}
	for b.Loop() {
		guimodel.PayloadFor(model)
	}
}

func BenchmarkTableSort(b *testing.B) {
	model := benchmarkTable(false)
	options := tblx.ViewOptions{Sort: []string{"used:asc", "name:desc"}}
	for b.Loop() {
		if _, err := model.ApplyView(options); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTableRender(b *testing.B) {
	model := benchmarkTable(true)
	options := cli.Options{Color: true}
	for b.Loop() {
		cli.Render(model, options)
	}
}

func BenchmarkTableRenderPlain(b *testing.B) {
	model := benchmarkTable(false)
	for b.Loop() {
		cli.Render(model, cli.Options{})
	}
}

func BenchmarkFile(b *testing.B) {
	for _, count := range []int{1000, 10000} {
		model := tblx.Table{
			Title: "Capacity", Columns: tblx.TextColumns("NAME", "GROUP", "USED", "FREE"),
			Rows: make([]tblx.Row, count),
		}
		for index := range model.Rows {
			model.Rows[index] = tblx.Row{fmt.Sprintf("volume-%06d", index), "primary", index, count - index}
		}
		for _, format := range export.Formats {
			b.Run(fmt.Sprintf("%s/rows=%d", format, count), func(b *testing.B) {
				path := filepath.Join(b.TempDir(), "table."+string(format))
				var options export.Options
				switch format {
				case export.CSV:
					options.CSV = path
				case export.JSON:
					options.JSON = path
				case export.JSONL:
					options.JSONL = path
				case export.HTML:
					options.HTML = path
				case export.XLSX:
					options.XLSX = path
				}
				for b.Loop() {
					if err := export.WriteQuiet(model, options); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

func BenchmarkEncodeStreaming(b *testing.B) {
	const rowCount = 1000
	rows := make([][]export.Value, rowCount)
	stamp := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	for index := range rows {
		rows[index] = []export.Value{
			{Kind: export.KindText, Text: "volume-" + strconv.Itoa(index)},
			{Kind: export.KindNumber, Number: float64(index) * 1.5},
			{Kind: export.KindBool, Bool: index%2 == 0},
			{Kind: export.KindTimestamp, Time: stamp},
		}
	}
	sheet := export.Sheet{
		Name:    "Capacity",
		Headers: []string{"NAME", "USED", "ONLINE", "UPDATED"},
		Rows:    slices.Values(rows),
	}
	ctx := context.Background()
	b.Run("csv", func(b *testing.B) {
		for b.Loop() {
			if err := export.EncodeCSV(ctx, io.Discard, sheet, export.EncodeOptions{}); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("xlsx", func(b *testing.B) {
		sheets := []export.Sheet{sheet}
		for b.Loop() {
			if err := export.EncodeXLSX(ctx, io.Discard, sheets, export.EncodeOptions{}); err != nil {
				b.Fatal(err)
			}
		}
	})
}
