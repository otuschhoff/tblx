# Changelog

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
  without adding color to ordinary cell text.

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

[0.3.0]: https://github.com/otuschhoff/tblx/tree/v0.3.0
[0.2.1]: https://github.com/otuschhoff/tblx/tree/v0.2.1