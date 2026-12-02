# Tblx

`tblx` provides a renderer-neutral `Table` for terminal rendering, GUI projection, exports, and view operations.

## Packages

- `tblx` owns the model, view operations, and ANSI-compatible color helpers. Its dependency closure is standard-library-only.
- `cli` owns terminal rendering and column layout.
- `export` owns export options, normalized export data, and CSV, JSON, JSONL, HTML, and XLSX writers.
- `output` owns process-wide sink dispatch and multi-table collection.
- `guimodel` owns the versioned GUI payload.
- `cobraflags` owns shared view and export flag registration.
- `compat` contains temporary go-pretty migration adapters.

## Core Types

- `Table` contains a title, columns, rows, an optional footer, and table-level CLI, GUI, and export hints.
- `Column` gives each field a stable key, header, semantic `Kind`, alignment, visibility, and renderer-specific hints.
- `Row` is a sequence of ordinary values or `Cell` values. Separator rows are created with `SeparatorRow`.
- `Cell` separates the typed source `Value` from display `Text`, `Tone`, bold or underline styling, and a GUI link target.

`Kind` controls semantic behavior such as numeric alignment and GUI type selection. Empty kinds retain compatibility inference from formatted cells. `Hidden` removes a column from every renderer and export.

## Column Hints

- `CLI` controls header alignment and minimum or maximum terminal widths.
- `GUI` controls browser defaults such as initial visibility and filtering.
- `Export` carries spreadsheet number formats, data bars, and width overrides.
- `Graph` identifies the source column, scale, thresholds, and CLI graph width.

```go
columns := []tblx.Column{
    {Key: "name", Header: "NAME"},
    {Key: "used", Header: "USED", Kind: tblx.KindBytes},
    {Key: "used_graph", Header: "", Kind: tblx.KindGraph,
        CLI: tblx.CLIColumnHints{WidthMin: 6, WidthMax: 6},
        Graph: &tblx.GraphHints{Of: "used", Width: 6}},
}
```

## Styling And Compatibility

New styled cells should use `Cell{Tone: ...}` instead of embedding ANSI escape sequences. The CLI maps tones to the existing colors, exports use clean display text, and the GUI projection carries explicit cell tones. ANSI-bearing strings remain supported so callers can migrate incrementally.

The root API accepts native `Table` and `Row` values. Callers still using go-pretty can migrate rows with `compat.FromPrettyRows` and row painters with `compat.RowPainterAdapter`. The adapter maps go-pretty colors to the native `Tone` set.

## Code Quality

Run `golangci-lint run ./...` for the standard checks and `golangci-lint fmt --diff ./...` to preview formatting changes. See the [refactoring guide](docs/refactoring.md) for tool versions, the optional NilAway report, known findings, and the remediation order.
