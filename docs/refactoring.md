# Tblx quality review and remediation plan

Reviewed 2026-12-02 at `bf67231` with the lint profiles in this change. Scope: the Go module and tests, its public adapters, CI, and the GUI v1 generator and artifacts. No source fixes or dependency upgrades are included in this review.

## Remediation status

**Phase 0 / S1 completed 2026-12-02.** Excelize is pinned to `v2.11.1-0.20260915055537-22f76f9acb94`, a patched upstream revision that preserves the Go 1.25 minimum. The stable `v2.11.1` and the later revisions that fix the remaining Excelize notices require Go 1.26. The selected revision also moved `x/text` to `v0.41.0` and `x/net` past the fix for `GO-2026-5026`.

On Go 1.26.11, the verbose scan found zero symbol-level vulnerabilities. All seven original symbol-level IDs listed below are absent, as are seven previously reported package-level notices and three module-level notices. The scan still lists the following notices without a call trace from tblx:

- Package-level: `GO-2026-6866`, `GO-2026-6860` (`x/net`); `GO-2026-6695`, `GO-2026-6687`, `GO-2026-6685` (Excelize).
- Module-level: `GO-2026-6617`, `GO-2026-6612`, `GO-2026-6611`, `GO-2026-6610`, `GO-2026-6603` (`x/net`); `GO-2026-6355`, `GO-2026-6354`, `GO-2026-5932` (`x/crypto`).

The listed fixes for those notices require Go 1.26. Recheck them when the Go floor changes or compatible fixes become available. Workbook round trips passed before and after the upgrade, including sheet order and contents; Go 1.25 vet and shuffled tests, the race suite, module verification, and the tidy check passed after the upgrade.

**Phase 1a / E1 completed 2026-12-02.** A shared allocator preserves visible explicit keys first and gives later collisions deterministic suffixes. JSON and JSONL retain each column value, and GUI graph references use the resolved keys. Multi-table JSONL reserves its `_table` metadata key. Regression tests compare repeated JSON and JSONL output and cover explicit/generated collisions, hidden columns, malformed UTF-8, and GUI graph sources. Grouped JSON uses a separate table-title namespace; repeated table titles can still overwrite a group and should be handled separately from column keys.

**Phase 1b / E2 completed 2026-12-02.** XLSX names are cleaned and truncated to 31 UTF-16 code units without splitting a character. The allocator checks final names with Unicode case folding and gives each collision a suffix that fits within the limit. Workbook round trips verify all sheets and their contents, including pre-suffixed titles, case variants, supplementary characters, truncation collisions, and cleaned or reserved names.

The Go minimum is now 1.26.0, and CI uses the Go 1.26 patch line. Stable Excelize `v2.11.1`, `x/net` `v0.62.0`, and `x/crypto` `v0.59.0` are selected. The follow-up scan on Go 1.26.11 reported no vulnerabilities at any level, closing the 13 notices deferred in Phase 0. Go 1.26.0 vet and shuffled tests, Go 1.26.11 race tests and changed-line lint, module verification, and GUI generation checks passed.

**Phase 1c / V1 completed 2026-12-02.** View sorting classifies each cell independently. Ascending keys order numbers, text, and missing cells in that order; descending keys reverse it. Tests cover the original comparison cycle, comparison properties, unit-bearing values, missing cells versus zero, stable multi-key ties, and the separator boundary. `ParseCellNumber` retains its existing treatment of blanks and dashes for callers outside sorting.

**Phase 1d / O1, E3 completed 2026-12-02.** `StdoutSink` returns checked render errors before exporting and sends announcements to its configured writer. Direct export entry points retain their default announcement destinations; a failed announcement leaves completed files in place and stops later exports. Export selection and Cobra registration skip unsupported `Formats` entries without changing the order or subset of supported entries. Regression tests cover injected-writer routing, render and announcement failures, short writes, and both registry consumers. The phase's `errcheck`, `forbidigo`, and NilAway findings are absent from the follow-up scans.

**Phase 2a / G1, T1 completed 2026-12-02.** GUI projection normalizes unknown kinds and tones, aligns inferred and explicit numeric kinds consistently, and validates graph sources against visible non-graph columns. Non-finite graph hints are omitted. Tests validate serialized payloads against the checked-in v1 schema and verify graph references, row counts, footer width, and cell metadata dimensions. The generator reports a missing or nil `version` property as an error instead of panicking. Regeneration leaves the schema and TypeScript artifacts unchanged.

**Phase 2b / O2, V2, E4 completed 2026-12-02.** Sink restores remove only their own registrations, even out of order or concurrently. Views keep lazy row-tone callbacks with hidden positions unset and copy separator storage. Collectors snapshot table slices before calling the sink and continue to borrow reference-backed values. CSV and XLSX report cleanup failures without losing preceding write errors. Tests cover filesystem failures, retained output, overwrite compatibility, literal CSV, and escaped HTML cells. The README documents the trusted path and CSS boundaries and the existing permission and non-atomic write policies. No file or format defaults changed.

**Phase 3 / A1, M1 completed 2026-12-02.** The root and ANSI adapter share a standard-library-only SGR implementation while keeping their public wrappers and independent regex settings. CLI and export share typed-cell ANSI decoration but keep distinct row and layout policies. Export orchestration, data projection, and format writers now live in separate files within `export`; GUI inference and generator rendering are separated by responsibility. Dependency tests still enforce each closure and no longer issue a separate `go list` to identify the current package. Parity and characterization tests cover graph bounds, SGR stripping, nil and ragged rows, and typed display values. Terminal goldens and generated GUI artifacts are unchanged.

**Phase 4 / M2, C1 completed 2026-12-02.** The formatting-only baseline is
`bdb46d0`. Public godoc covers zero values, ownership, failure behavior, and
lossy GUI conversion. Tests report type and read failures directly and keep the
schema, workbook, and export parity checks. CI runs full stock lint, a pinned
vulnerability scan, shuffled race tests on Go 1.26.x, and vet and shuffled tests
on exactly Go 1.26.0. The optional profile remains outside required CI.

**Roadmap complete.** The findings below describe the original audit. The
phase records and final verification describe the remediated state.

### Phase 4 verification

| Check | Local result |
| --- | --- |
| Go 1.26.0 and Go 1.26.11 | `go vet ./...` and `go test -count=1 -shuffle=on ./...` passed on both. |
| Go 1.26.11 race | `go test -race -count=1 -shuffle=on ./...` passed. |
| golangci-lint v2.15.0 | Both configurations verified with their respective binaries; stock full lint reported zero issues and the formatter reported no diff. |
| Custom v2.15.0 with pinned NilAway | Only the 18 `gosec` warnings below remain. No other analyzer, including NilAway, reported a result. |
| govulncheck v1.1.4 | `-show verbose ./...` on Go 1.26.11 reported no vulnerabilities. |
| Generated files and goldens | `go generate ./guimodel` left the schema and TypeScript byte-identical; terminal fixtures and module files were also unchanged. |
| CI workflow | actionlint v1.7.7 passed. These are local results; GitHub-hosted CI was not run. |

### Retained optional diagnostics

The optional report intentionally keeps these warnings visible. Revisit the
rationale if the cited input sources or the public export policy change.

| Rule | Sites | Rationale |
| --- | --- | --- |
| `G301` (2) | [CSV output](../export/csv.go#L29), [shared export dispatch](../export/export.go#L183) | The documented compatibility policy creates `0755` directories subject to umask. Callers handling private output select and protect the destination. |
| `G306` (3) | [HTML](../export/html.go#L56), [JSON](../export/json.go#L44), [JSONL](../export/json.go#L70) | The documented `0644` file defaults are subject to umask; changing the modes would change observed export behavior. |
| `G304` (1) | [CSV destination](../export/csv.go#L33) | The export API takes trusted caller-selected paths. A multi-table CSV name is derived inside the chosen directory. The API does not enforce a path boundary or protect existing files from overwrite. |
| `G304` (8) | [CLI golden](../cli/render_test.go#L121), [root golden](../golden_styles_test.go#L21), export test reads [1](../export/export_test.go#L127), [2](../export/export_test.go#L144), [3](../export/export_test.go#L230), [4](../export/export_test.go#L353), [5](../export/export_test.go#L360), and [output test](../output/output_test.go#L180) | Test-only reads of named repository fixtures or files beneath `t.TempDir()`. The paths do not come from user input. |
| `G304`, `G301`, `G306` (3) | GUI generator [read](../guimodel/internal/generate/main.go#L74), [directory](../guimodel/internal/generate/main.go#L83), [write](../guimodel/internal/generate/main.go#L86) | A fixed artifact map selects two paths in a trusted checkout. Generated source and schema are intended to be readable; directory and file modes are subject to umask. |
| `G204` (1) | [Dependency test](../internal/deptest/deptest.go#L61) | Tests run `go list -deps -json` directly, without a shell, with package patterns defined in test code and a trusted Go toolchain on `PATH`. |

## Findings in priority order

| ID | Priority | Evidence and recommendation |
| --- | --- | --- |
| S1 | P1 | [Excelize v2.11.0](../go.mod#L9): `govulncheck` reported seven symbol-level advisories. Upgrade to a release verified to cover all seven, confirm its Go floor, rerun the scan and test workbook output. The library writes fresh workbooks; the scan is a remediation signal, not proof that each advisory can be triggered through tblx. |
| E1 | P1 | **Resolved in Phase 1a.** [Export key generation](../export/data.go) reserves explicit keys before generating keys and allocates against all emitted keys, preserving JSON/JSONL values and GUI references. |
| E2 | P1 | **Resolved in Phase 1b.** [Workbook names](../export/xlsx.go) use UTF-16 limits and check final names for collisions, including case variants. Round-trip tests verify that every original table is present. |
| V1 | P1 | **Resolved in Phase 1c.** The previous view comparator only compared numerically when both values parsed, allowing `2 < 10 < 1a < 2`. The replacement assigns each cell a fixed class and retains stable ties, multi-key order, and the separator boundary. |
| O1 | P1 | **Resolved in Phase 1d.** The sink uses checked rendering and explicitly routes export announcements through the same writer. `RenderTo` remains available as a best-effort wrapper. |
| G1 | P2 | **Resolved in Phase 2a.** GUI projection emits supported enums and uses the projected kind for automatic alignment. Graph sources are validated separately from the schema so hidden, missing, self, and graph targets cannot leave invalid references. |
| O2 | P2 | **Resolved in Phase 2b.** The newest active sink wins independently of restore order. Registry operations are synchronized; sinks remain responsible for concurrent calls to their methods. |
| E3 | P2 | **Resolved in Phase 1d.** Export selection validates entries before dereferencing their targets, and Cobra flag registration ignores unsupported formats. The exported `Formats` slice remains available and must not be modified concurrently. |
| E4 | P2 | **Resolved in Phase 2b.** CSV and XLSX report close failures, including when a write also fails. Trusted paths and CSS, overwrite, umask-dependent permissions, non-atomic writes, and literal CSV are documented compatibility policies. Private or atomic output and spreadsheet-safe rewriting are not defaults. |
| V2 | P2 | **Resolved in Phase 2b.** Nonempty views and collectors copy table slices, not referenced cell values. Projected row-tone callbacks remain lazy and receive projected values in source order with hidden slots unset. |
| A1 | P2 | **Resolved in Phase 3.** [Shared SGR code](../internal/sgr/sgr.go) owns graph formatting, HTML conversion, and typed-cell ANSI decoration. Public wrappers and renderer-specific row and layout decisions are preserved. `Color: false` strips the supported SGR subset, not arbitrary terminal control sequences. |
| T1 | P2 | **Resolved in Phase 2a.** The generator checks the `version` property before setting its constant and reports a descriptive error if it is missing or nil. The artifact and payload tests verify the unchanged v1 contract. |
| M1 | P3 | **Resolved in Phase 3.** Export orchestration is separate from projection and format writers; GUI kind inference is separate from payload assembly. The unused `cell` argument and redundant dependency query are gone. Existing dependency-closure gates remain in place. |
| M2 | P3 | Public package comments and API contracts are sparse; [README](../README.md) already documents intended ownership. Add godoc for zero values, errors, mutation/ownership, lossy GUI conversion, and the [view forwarding API](../view/view.go). Avoid API removals just to eliminate duplication. Convert unchecked assertions to explicit test failures and prioritize behavioral coverage over global percentages. |
| C1 | P3 | [CI](../.github/workflows/ci.yml#L15) uses `latest` for lint and scanning. Pin compatible analyzer versions and keep the optional report out of the required checks. The original audit had stock lint and dependency findings; do not make those checks silently pass by dropping rules or advisories. |

## Tooling baseline

| Check | Result |
| --- | --- |
| `golangci-lint config verify -c` for both profiles | Passed with v2.15.0. |
| `golangci-lint run ./...` | 35 diagnostics: 3 `errcheck`, 1 `errorlint`, 1 `forbidigo`, 14 `gci`, 16 `gofumpt`. Formatter diff touches 21 files; `gofmt -l .` is clean. |
| Custom lint with NilAway | Built successfully. 177 diagnostics: 5 `cyclop`, 2 `exhaustive`, 7 `forcetypeassert`, 5 `gocognit`, 1 `gocritic`, 14 `gosec`, 11 `modernize`, 3 `nilaway`, 128 `revive`, 1 `unparam`. Other enabled rules reported none. |
| `go vet ./...`; `go test -count=1 -shuffle=on -race -cover ./...` | Passed on Go 1.27.1. Statement coverage: root 54.4%, ANSI 0%, CLI 76.7%, Cobra 90.9%, compat 94.1%, export 79.6%, GUI 94.3%, output 92%, view adapter 25%; generator and dependency helper have no direct tests. |
| `GOTOOLCHAIN=go1.25.0 go test ./...`; `go mod tidy -diff` | Passed at the declared Go floor; no module tidy diff on Go 1.26.11. |
| `govulncheck -show verbose ./...` | DB updated 2026-11-24. 7 symbol-level results, 12 additional package-level notices, 11 additional module-level notices. See IDs below. |

### Analyzer triage

- **Stock diagnostics:** terminal write errors and implicit stdout were addressed in O1, workbook cleanup in E4, and dependency test error inspection in M1. Apply remaining formatter changes in one isolated pass.
- **NilAway:** the original unchecked export target, CSV path lookup, and generator version property were addressed in E3, E4, and T1.
- **Gosec:** six production export findings cover directory/file modes and user-selected paths (E4). Four fixture/temp-file reads and three generator path/mode findings are intentional under the current usage model; verify their scope before deciding on precise suppression. The remaining G204 reports the test helper invoking a fixed `go` command with package arguments (M1); retain the no-shell invocation and test-controlled arguments.
- **Complexity and maintainability:** `cyclop` and `gocognit` identify the duplicated ANSI style handlers, GUI projection/kind inference, and dependency helper. Follow A1/T1/M1 rather than extracting arbitrary functions to hit thresholds. `gocritic` suggests a switch for the suffix classification chain in [kind inference](../guimodel/payload.go#L323); preserve branch precedence if adopting it. `unparam` flags `cell` as noted in M1.
- **Type and enum checks:** the seven unchecked assertion diagnostics are in tests and include nested assertions; use comma-ok checks that print actual types. `exhaustive` flags the compatibility color mapping and a core kind switch. Make intentional fallbacks explicit where useful; do not turn every upstream color into a core tone or reject forward-compatible values just to satisfy lint.
- **Modernization and docs:** eight `min`/`max` suggestions in duplicate graph code and three `reflect.TypeFor` suggestions in the generator. Check public behavior for non-finite graph inputs before changing clamps. `revive` is primarily public/package documentation; batch by package. Performance hints, if reported later, need measurements before optimization.

### Dependency advisories

- Symbol-level, all in Excelize: `GO-2026-6688`, `GO-2026-6684`, `GO-2026-6680`, `GO-2026-6678`, `GO-2026-6677`, `GO-2026-6676`, `GO-2026-6674`. The scanner lists distinct fixed pseudo-versions; verify a single candidate against the entire set instead of selecting the first suggestion.
- Additional package-level: `GO-2026-6866`, `GO-2026-6860`, `GO-2026-6695`, `GO-2026-6689`, `GO-2026-6687`, `GO-2026-6685`, `GO-2026-6682`, `GO-2026-6681`, `GO-2026-6679`, `GO-2026-6675`, `GO-2026-6452`, `GO-2026-5970`.
- Additional module-level: `GO-2026-6629`, `GO-2026-6617`, `GO-2026-6612`, `GO-2026-6611`, `GO-2026-6610`, `GO-2026-6603`, `GO-2026-6355`, `GO-2026-6354`, `GO-2026-6303`, `GO-2026-5932`, `GO-2026-5026`. Package/module notices are not confirmed callable; track fixes or document applicability after the rescan.

## Reproduce the review

Use the stock [v2 configuration](../.golangci.yml) for fast correctness and formatting checks, and the [audit profile](../.golangci-report.yml) for design/security/nil-flow diagnostics. The [custom build](../.custom-gcl.yml) pins both the base version and NilAway plugin. Do not run the audit profile with the stock binary: stock does not register NilAway.

The installed stock tool was built with Go 1.26.11. It and the installed `govulncheck` failed to load packages when invoked with local Go 1.27.1; select a matching or otherwise compatible Go toolchain for analysis. This does not change the module floor or imply the application fails under Go 1.27.1.

```sh
golangci-lint config verify -c .golangci.yml
golangci-lint config verify -c .golangci-report.yml
GOTOOLCHAIN=go1.26.11 golangci-lint run ./...
golangci-lint fmt --diff ./...
audit_dir=$(mktemp -d)
GOTOOLCHAIN=go1.26.11 golangci-lint custom --destination "$audit_dir"
GOTOOLCHAIN=go1.26.11 "$audit_dir/golangci-lint-report" run -c .golangci-report.yml ./...
GOTOOLCHAIN=go1.26.11 govulncheck -show verbose ./...
go vet ./...
go test -count=1 -shuffle=on -race -cover ./...
GOTOOLCHAIN=go1.26.0 go test ./...
go mod tidy -diff
```

For line-by-line inventories, append `--output.text.path= --output.json.path=/tmp/tblx-lint.json` to the stock `run` command and use a different JSON path for the audit run. A findings exit is expected until the relevant phase is complete. Do not run `--fix` or `fmt` as part of evidence collection.

## Execution phases for an LLM

Start each task from a known baseline. Work on one task ID at a time and specify intended files before editing. Add a focused regression or characterization test first; record whether it fails for the expected reason. Separate behavior fixes, API decisions, dependency changes, formatting, and code moves. At handoff report the task ID, touched files, commands/results, and any remaining baseline findings. Stop for maintainer approval before changing public signatures or observable defaults, or changing the v1 schema or supported Go floor. Do not regenerate golden files to hide a regression.

| Phase / task | Scope and first action | Exit check |
| --- | --- | --- |
| 0 / S1 | Start with `go.mod`, `go.sum`, and XLSX tests. Compare candidate patched versions, add workbook round-trip assertions as needed, and choose a version covering all symbol-level advisories. If only a prerelease works or the Go floor would rise, present the tradeoff before updating. | `go test ./export`; Go 1.25 full suite; `go mod tidy -diff`; repeat the verbose scanner and account for every previous symbol-level ID. |
| 1a / E1 | In `export` and then `guimodel`, first test same/suffixed headers, explicit/generated collisions, and JSON/JSONL value retention. Decide precedence and suffix rules before editing `Keys` and `DataFor`; reuse the mapping for GUI references. | `go test ./export ./guimodel`; repeat serialization twice to prove key stability. |
| 1b / E2 | Stay in XLSX naming and tests. Test repeated titles, pre-suffixed names, case variants, and long Unicode titles. Reopen the generated workbook and assert the name and contents of every sheet. | `go test ./export`; workbook round trip passes without silent sheet reuse. |
| 1c / V1 | Stay in view sorting. Add the mixed comparison triple, transitivity/property tests, unit-bearing values, missing cells, and multi-key ties. Classify keys independently of their comparison partner. | `go test . ./view`; numeric-only, text-only, and separator behavior remain stable. |
| 1d / O1, E3 | Separate patches. First use a deliberately failing `io.Writer` to pin error handling and an injected output buffer to pin destination. Then test the unsupported-format path without parallel mutation of the global registry. Preserve existing compatibility entry points. | `go test ./cli ./output ./export ./cobraflags`; corresponding `errcheck`/`forbidigo`/NilAway findings disappear. |
| 2a / G1, T1 | In `guimodel`, add table-driven schema checks for zero rows/columns, unknown enums, hidden/reordered graph sources, row tone and link matrices, and explicit versus inferred alignment. Add a generator guard in a separate patch. Agree on v1 fallbacks before implementation. | `go test ./guimodel/...`; run generation and verify both tracked artifacts are unchanged unless a contract change was explicitly approved. |
| 2b / O2, V2, E4 | Three independent contract tasks. Start with nested/out-of-order sink registration, then retained-row ownership/callback cases, then filesystem, writer/close, and trusted input policies. Decide contracts before changing defaults. Use temp directories and injected writers in tests. | `go test -race . ./view ./output ./export`; confirm unchanged CSV/HTML/XLSX behavior for existing default options and document any approved changes. |
| 3 / A1, M1 | Characterize ANSI parity, formatting of nil/ragged/typed cells, and graph bounds. Consolidate pure implementation behind existing public wrappers only where parity is demonstrated. Then extract export orchestration from format-specific code inside `export`, and simplify generator/dependency-test helpers separately. | `go test ./...`; golden output and dependency closures unchanged; use a focused benchmark only if a hot path or allocation strategy changes. |
| 4 / M2, C1 | Separate formatting-only (`golangci-lint fmt ./...`), test/error cleanup, public docs, and CI pinning. Recheck advisory diagnostics after earlier fixes; leave evidence for justified exceptions. If earlier adoption is needed, use explicit diff-only lint in CI temporarily, with a removal condition when the stock profile reaches zero. Keep security scan visible. | Stock lint zero; optional profile has no unexplained remaining warnings; minimum Go version and normal CI toolchain pass vet/tests; race, generator and scan results recorded. |

For any phase that touches the GUI contract, run `go generate ./guimodel` followed by `git diff --exit-code -- guimodel/schema/payload.v1.schema.json guimodel/ts/types.ts` separately. For any phase that changes production behavior, run focused tests first, then `go vet ./...`, `go test -count=1 -shuffle=on ./...`, and `git diff --check`. Compare lint with the baseline until the full gate is green; don't conflate an existing warning with a new regression.