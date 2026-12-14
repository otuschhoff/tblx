# Changelog

## [0.7.0] - 2026-12-14

### Added

- Add `export.Section`, `export.EncodeMultiSectionCSV`, and
  `export.EncodeSectionsXLSX` for multi-section tabular reports that flatten
  into a single `record_type`-discriminated CSV or multi-worksheet XLSX
  workbook.

## [0.6.0] - 2026-12-14

### Added

- Export default spreadsheet encoder limit constants in `export`
  (`DefaultMaxBytes`, `MaxSheetRows`, `MaxSheetColumns`, `DefaultMaxCells`,
  `DefaultMaxCSVCellBytes`, `MaxXLSXCellUTF16Units`).
- Add typed `export.Value` constructors: `TextValue`, `BoolValue`,
  `NumberValue`, `IntValue`, and `TimeValue`.

## [0.5.3] - 2026-12-13

### Added

- Add `tblx.SanitizeANSI`, `ansi.Sanitize`, and `cli.Options.Sanitize` to strip
  non-SGR CSI/OSC escape sequences, C0/C1 control characters, and Unicode Bidi
  controls while preserving numeric SGR styling and newlines.
- Add `export.Options.NeutralizeCSVFormulas` for opt-in formula neutralization
  in file-based CSV exports, and honor `Table.Export.BaseName`,
  `Table.Export.SheetName`, and `Column.Export.Width` fallbacks in exports.
- Add sentinel errors `tblx.ErrUnknownColumn` (`view.ErrUnknownColumn`) and
  `export.ErrUnsupportedFormat`, plus `output.Collector.PrintChecked`.

### Changed

- Reduce heap allocations across `export.DataFor` (`-61%` allocs/op), JSON and
  JSONL file exports (`-85%` and `-83%` allocs/op, `-75%` bytes/op at 10,000
  rows), CSV and HTML file exports (`-34%` and `-50%` allocs/op), `StyledCell`
  SGR composition, `EncodeXLSX` cell encoding, `cli.Render` row painting, and
  `cli.RenderTree` indentation.

### Fixed

- Bound actual decompressed XML stream bytes in `export.ReadXLSX` against
  archives with spoofed `UncompressedSize64` headers.
- Strip executable browser URI schemes (`javascript:`, `vbscript:`, `data:`) in
  `guimodel.PayloadFor` and `guimodel.Payload.Table()`, and preserve `nil`
  `Footer` slices across GUI round-trips.
- Validate true-color RGB channels (`0..255`) and guard `nil` regexp patterns in
  `StripANSI` / `ANSIToHTML`.
- Return timestamp/number validation errors before `MaxCSVCellBytes` checks in
  `export.EncodeCSV`, check worksheet filter coordinate errors in XLSX exports,
  and align CSV file creation permissions with `exportFileMode` (`0644`).
- Format raw `time.Time` and `time.Duration` values consistently across CLI,
  view, export, and GUI adapters, and classify explicit `KindGraph` columns in
  HTML exports without misclassifying non-graph fixed-width columns.

## [0.5.2] - 2026-12-12

### Fixed

- Update `golang.org/x/net` (and transitive `golang.org/x/*` dependencies) to
  resolve security advisories `GO-2026-7051` and `GO-2026-7052` while keeping
  the `go 1.26.0` minimum.
- Refresh CI to resolve the latest `1.26.x` Go patch (`check-latest: true`),
  upgrade `govulncheck` to `v1.11.0`, and move GitHub Actions to Node 24 majors.

## [0.5.1] - 2026-12-12

### Added

- Add `SoftWrap bool` to `tblx.CLIColumnHints` so `cli.ColumnLayout` enables
  word-boundary soft wrapping (`text.WrapSoft`) when `WidthMax` is set.

### Fixed

- Compose `Bold`, `Underline`, and `Tone` SGR prefixes cleanly in
  `internal/tabledata.StyledCell` so `Bold: true` combined with a semantic
  `Tone` (for example, bold `ToneSuccess`) emits bold + tone color with a single
  reset instead of overriding foreground color with legacy `sgr.Emphasize`.
  `ToneEmphasis` retains the legacy bold/underline/white styling.

## [0.5.0] - 2026-12-12

### Added

- Support descriptive inline cell styling via `tblx.Span`, `tblx.Cell.Spans`,
  `tblx.StyledCell`, and `tblx.SpanCell`. Terminal and HTML renderers style
  each span according to its semantic `Tone` / `Bold` / `Underline` (inheriting
  enclosing cell styling when unset), while plain terminal and tabular exports
  concatenate span text without ANSI sequences.

## [0.4.0] - 2026-12-04

### Added

- Stream typed CSV rows and multi-sheet XLSX workbooks to an `io.Writer` using
  `export.EncodeCSV` and `export.EncodeXLSX`. Both accept a context and leave
  file creation and publication to the caller. The file-based APIs are unchanged.
- Protect CSV text and headers from formula interpretation by default. XLSX
  writes literal text, sanitizes invalid XML characters, and supports numbers,
  booleans, blank cells, and UTC timestamps.
- Bound output bytes, rows, columns, and cells, with `export.ErrLimit` for
  limit failures. XLSX also bounds uncompressed archive contents independently.
- Verify workbooks produced by `EncodeXLSX` with `export.ReadXLSX` or
  `export.ReadXLSXBytes`, without importing Excelize directly.

## [0.3.0] - 2026-12-04

### Added

- Render hierarchies with `tblx.Tree`, `tblx.TreeNode`, `cli.RenderTree`, and
  `cli.RenderTreeTo` without importing go-pretty. Trees use Unicode branches by
  default, support grey connectors and muted labels, and remove terminal control
  characters from labels, titles, and notes before rendering.
- Set `CLITableHints.HideHeader` to hide terminal headers without changing
  column layout hints or export and GUI metadata.
- Set `cli.Options.Plain` for borderless tab-separated tables or ASCII tree
  branches. Plain output takes precedence over color.

### Changed

- Rounded tables use grey borders and separators when ANSI color is enabled,
  wit3]: https://github.com/otuschhoff/tblx/tree/v0.5.3
[0.5.hout adding color to ordinary cell text.

### Fixed

- Render table titles literally, including `%`, and reserve enough display width
  for the longest title line even when rows are narrow or headers are hidden.
- Make ANSI golden tests independent of whether Windows CI provides a console.

## [0.2.1] - 2026-12-02

### Changed

- The module is now `github.com/otuschhoff/tblx` (formerly `tabular`). Update
  imports when upgrading. The minimum supported Go version is 1.26.0.
- Split the core table model from the CLI, export, view, GUI, and compatibility
  adapters. The core package uses only the standard library.
- Reduced allocations in table sorting, view projection, and GUI payloads. On
  the 1,000-row integer-heavy fixture, the final inference optimization reduced
  plain GUI payload allocations from 3,000 to 1,014 per operation and runtime
  from about 890 to 558 microseconds per operation. Custom formatting and ANSI
  stripping behavior are preserved.
- Reduced allocation and processing costs for color-disabled CLI tables with
  the default ANSI pattern. Color-enabled rendering is unchanged.
- Stream file exports for JSON, JSONL, HTML, and XLSX, and reuse CSV row scratch
  space to reduce peak memory use.

### Fixed

- Made mixed-type sorting use a consistent ordering and prevented duplicate
  column keys in exports and GUI payloads.
- Preserved unique XLSX worksheet names and made generated CSV filenames
  Windows-safe.
- Propagated table output errors and rejected unsupported export formats.
- Normalized GUI v1 payloads and added checks for generated schema and
  TypeScript drift.
- Updated Excelize to address dependency security advisories.

[0.5.3]: https://github.com/otuschhoff/tblx/tree/v0.5.3
[0.5.2]: https://github.com/otuschhoff/tblx/tree/v0.5.2
[0.5.1]: https://github.com/otuschhoff/tblx/tree/v0.5.1
[0.5.0]: https://github.com/otuschhoff/tblx/tree/v0.5.0
[0.4.0]: https://github.com/otuschhoff/tblx/tree/v0.4.0
[0.3.0]: https://github.com/otuschhoff/tblx/tree/v0.3.0
[0.2.1]: https://github.com/otuschhoff/tblx/tree/v0.2.1
