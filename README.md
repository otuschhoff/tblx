# Tabular

`tabular` provides a renderer-neutral `Table` for terminal rendering, GUI projection, exports, and view operations.

## Core Types

- `Table` contains a title, columns, rows, an optional footer, and table-level CLI, GUI, and export hints.
- `Column` gives each field a stable key, header, semantic `Kind`, alignment, visibility, and renderer-specific hints.
- `Row` is a sequence of ordinary values or `Cell` values. Separator rows are created with `SeparatorRow` while legacy `Spec` callers are being migrated.
- `Cell` separates the typed source `Value` from display `Text`, `Tone`, bold or underline styling, and a GUI link target.

`Kind` controls semantic behavior such as numeric alignment and GUI type selection. Empty kinds retain compatibility inference from formatted cells. `Hidden` removes a column from every renderer and export.

## Column Hints

- `CLI` controls header alignment and minimum or maximum terminal widths.
- `GUI` controls browser defaults such as initial visibility and filtering.
- `Export` carries spreadsheet number formats, data bars, and width overrides.
- `Graph` identifies the source column, scale, thresholds, and CLI graph width.

```go
columns := []tabular.Column{
    {Key: "name", Header: "NAME"},
    {Key: "used", Header: "USED", Kind: tabular.KindBytes},
    {Key: "used_graph", Header: "", Kind: tabular.KindGraph,
        CLI: tabular.CLIColumnHints{WidthMin: 6, WidthMax: 6},
        Graph: &tabular.GraphHints{Of: "used", Width: 6}},
}
```

## Styling And Compatibility

New styled cells should use `Cell{Tone: ...}` instead of embedding ANSI escape sequences. The CLI maps tones to the existing colors, exports use clean display text, and the GUI projection carries explicit cell tones. ANSI-bearing strings remain supported so callers can migrate incrementally.

`Spec` is the legacy go-pretty adapter. `FromSpec` converts it to `Table`, and all `Spec` rendering, export, GUI, and view methods delegate to the neutral model. Legacy row-painter colors, including unmapped colors, remain unchanged.
