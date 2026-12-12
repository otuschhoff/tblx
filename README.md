# Tblx

`tblx` provides renderer-neutral tables for terminal rendering, GUI projection, exports, and view operations, and a tree model for terminal hierarchies.

Requires Go 1.26 or later.

## Packages

- `tblx` owns the model, view operations, and ANSI-compatible color helpers. It has no third-party dependencies and shares a standard-library-only implementation with `ansi`.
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

`Kind` controls semantic behavior such as numeric alignment and GUI type selection. Empty kinds retain compatibility inference from formatted cells. For recurring GUI tables with a known schema, set the appropriate kind (for example, `KindBytes`, `KindPercent`, or `KindStatus`) to skip inference for that column. `Hidden` removes a column from every renderer and export.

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

## View Sorting

For each ascending sort key, `ApplyView` puts numbers first (including recognized units and percentages), then text, then missing cells. Text is compared after trimming spaces and ignoring case. Absent cells, nil row entries, blank text, and a lone `-` count as missing; numeric zero does not. Sorting uses `Cell.Value` when present and ignores ANSI styling.

Descending reverses the order for that key. Later keys break ties, and rows tied on every key retain their input order. The first separator and all rows after it stay in place; the footer is not sorted.

A nonempty view copies column, row, separator, and footer slices. Values referenced by cells or column hints are still shared. An empty view returns the original table value with its slices shared. A view's `RowTone` runs on demand with a fresh row in source-column order: visible values come from the supplied projected row, and hidden positions are `nil`. Compute any styles that depend on hidden values before applying the view, for example by setting cell tones.

## Styling And Compatibility

New styled cells should use `Cell{Tone: ...}` instead of embedding ANSI escape sequences. The CLI maps tones to the existing colors, exports use clean display text, and the GUI projection carries explicit cell tones. ANSI-bearing strings remain supported so callers can migrate incrementally.

Rounded tables use grey borders and separators when `cli.Options.Color` is enabled and ANSI color is supported. Normal cell text is unaffected. With color disabled, bordered tables strip SGR sequences matched by `ansi.Pattern`, including pre-styled cell text. They do not strip arbitrary terminal control sequences and are not a sanitizer for untrusted terminal text.

Set `table.CLI.HideHeader = true` to suppress the terminal header without changing column alignment, width hints, or export and GUI metadata. Titles are treated literally and reserve enough display width for their longest line. `cli.Options{Plain: true}` writes tab-separated display values without ANSI, borders, or separator rows. It honors hidden columns and headers, and replaces tabs and line breaks inside a field with spaces. Use the export package for data interchange rather than relying on this display format.

Use `cli.RenderTree` or `cli.RenderTreeTo` for a terminal hierarchy without importing go-pretty:

```go
tree := tblx.Tree{Roots: []tblx.TreeNode{{
    Label: "accounts",
    Children: []tblx.TreeNode{
        {Label: "primary"},
        {Label: "mirror (reference)", Muted: true},
    },
}}}
err := cli.RenderTreeTo(os.Stdout, tree, cli.Options{Color: true})
```

Trees use Unicode branches by default. `Plain: true` selects ASCII branches without changing label characters and overrides `Color`. Tree labels, titles, and notes are flattened to single lines and stripped of terminal control characters before styling.

The root API accepts native `Table` and `Row` values. Callers still using go-pretty can migrate rows with `compat.FromPrettyRows` and row painters with `compat.RowPainterAdapter`. The adapter maps go-pretty colors to the native `Tone` set.

## Output And Exports

`output.StdoutSink` writes the rendered table and export announcements to `Out`, or to stdout when `Out` is nil. A render write failure is returned before any export starts. An announcement failure is returned after its file has been written; already-written files remain and subsequent exports are skipped.

Use `cli.RenderToChecked` to handle write errors when rendering directly. `cli.RenderTo` remains best effort. Direct `export.Write` and `export.WriteAll` calls announce to stdout; use `export.WriteWithAnnouncements` to choose another writer or `export.WriteQuiet` to suppress announcements.

`export.Formats` can still select and order the built-in formats. Export selection and Cobra flag registration ignore unsupported entries. Do not modify the slice while exports or flag registration are running.

`output.SetDefaultSink` selects the newest active registration. A restore is idempotent and can run out of order without displacing a newer sink. A nil registration temporarily selects stdout. Restoration does not wait for calls already dispatched; sinks must synchronize their own state when called concurrently.

`output.Collector` copies column, row, and footer slices before printing. Later changes to slice entries do not affect retained exports, but pointed-to values and other reference-backed cell values are still borrowed and read at export time. Do not call methods on the same collector concurrently.

Exports accept trusted paths and auto-name base names. They can create parent directories and overwrite files; they do not restrict writes to a caller-supplied root or protect against symlinks. Permissions depend on the format, existing destination, and process umask. Use a private, trusted directory for sensitive exports. Writes are not atomic: an error can leave a partial file, completed files remain, and later formats are not attempted. Neither a single file nor a batch is rolled back.

CSV preserves literal cell text, including values spreadsheet software may interpret as formulas. Sanitize untrusted data before opening CSV in a spreadsheet, or use an importer that treats fields as text. HTML escapes cell text but embeds `HTMLTheme.CSS` as-is; only supply trusted CSS.

### Writer-Based CSV And XLSX

Use `export.EncodeCSV(ctx, writer, sheet, options)` or
`export.EncodeXLSX(ctx, writer, sheets, options)` when the caller owns the
destination. Neither encoder opens, closes, or publishes a file. The zero-value
`EncodeOptions` limits output to 64 MiB (also applied independently to total
uncompressed XLSX parts), 1,048,576 rows per sheet including headers, 16,384
columns, one million cells per export, and 1 MiB per CSV field before quoting.
XLSX text is additionally limited to 32,767 UTF-16 code units per cell. Use
`errors.Is(err, export.ErrLimit)` to identify a limit failure.

```go
sheet := export.Sheet{
    Name:    "Accounts",
    Headers: []string{"Account", "Active"},
    Rows: func(yield func([]export.Value) bool) {
        for _, name := range names {
            if !yield([]export.Value{
                {Kind: export.KindText, Text: name},
                {Kind: export.KindBool, Bool: true},
            }) {
                return
            }
        }
    },
}
err := export.EncodeXLSX(ctx, writer, []export.Sheet{sheet}, export.EncodeOptions{})
```

These APIs write XLSX text as literal text cells and, unlike the legacy file
API, protect CSV text and headers against spreadsheet formula interpretation
by default. Set `AllowCSVFormulas` only for trusted input. Timestamps use UTC
and require years 1900 through 9999; XLSX stores them at millisecond precision.
Cancellation or a write failure can leave partial output. Publish the result
only after a successful return. `export.ReadXLSXBytes` and `export.ReadXLSX`
read typed cells from workbooks generated by `EncodeXLSX` for test assertions.

## Export And GUI Keys

JSON, JSONL, and GUI payloads assign one unique, case-sensitive key to each visible column. Explicit keys are reserved first. If several columns specify the same key, the first keeps it and later columns receive the first available suffix (`_2`, `_3`, and so on). Generated keys are assigned afterward, from left to right, using the normalized header or `column_N` for an empty result. Invalid UTF-8 in explicit keys is replaced before allocating suffixes. Hidden columns do not reserve keys.

Multi-table JSONL reserves `_table` for the table label and gives a column using that key an available suffixed key; single-table JSONL, JSON, and GUI payloads do not reserve it.

An explicit GUI graph source must name the resolved key of a visible column without a graph. An invalid explicit reference is omitted, not redirected. An implicit source uses the nearest preceding visible column without a graph, if one exists. Non-finite graph limits and thresholds are omitted.

GUI v1 projection treats unknown kinds as text and unknown tones as unset. A supported cell tone overrides the row tone. Automatic alignment uses the projected kind, so inferred and explicit numbers, byte counts, percentages, and durations are right-aligned unless the column specifies an alignment.

XLSX exports keep one worksheet per table, in input order. Sheet names use the first line of the title, are cleaned and limited to 31 UTF-16 code units, and receive a numeric suffix when the final name would collide case-insensitively or use the reserved name `History`. The resulting name is always within the same limit, including its suffix.

## Code Quality

Run `golangci-lint run ./...` with v2.15.0 for the standard checks and `golangci-lint fmt --diff ./...` to preview formatting changes. CI also runs shuffled race tests on Go 1.26.x, vet and shuffled tests on Go 1.26.0, and `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...`. See the [refactoring guide](docs/refactoring.md) for the optional NilAway profile and the final verification and advisory record.
