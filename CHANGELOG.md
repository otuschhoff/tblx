# Changelog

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

[0.2.1]: https://github.com/otuschhoff/tblx/tree/v0.2.1