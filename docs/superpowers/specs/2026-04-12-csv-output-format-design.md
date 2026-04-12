# CSV Output Format

## Overview

Add `csv` as a fourth output format alongside `text`, `markdown`, and `json`. The CSV format produces a multi-section file where each section starts with a `# Comment` line, followed by a CSV header and data rows. Sections are separated by blank lines.

## Output Structure

Sections appear in this order. Nil sections in `Report` are skipped entirely.

### Summary (always present)

```csv
# Summary
pass,total_coverage_%,total_lines,covered_lines
true,85.3,1200,1023
```

### File Coverage (if `FileCoverage != nil`)

```csv
# File Coverage
threshold,pass,name,coverage_%,total_lines,covered_lines,file_threshold
80,true,pkg/foo/bar.go,92.5,120,111,80
80,false,pkg/baz/qux.go,65.0,200,130,90
```

- `threshold` / `pass` — section-level threshold and status, repeated per row for easy filtering
- `file_threshold` — per-file override threshold from `Stats.Threshold`
- Only `BelowThreshold` entries are rendered (consistent with text/markdown)

### Package Coverage (if `PackageCoverage != nil`)

```csv
# Package Coverage
threshold,pass,name,coverage_%,total_lines,covered_lines,package_threshold
70,true,pkg/foo,88.0,500,440,70
```

Identical structure to File Coverage.

### Uncovered Lines (if `UncoveredLines != nil`)

```csv
# Uncovered Lines
name,coverage_%,uncovered_lines
pkg/foo/bar.go,72.5,"1-3 5 7-12"
```

- `uncovered_lines` uses compressed range format via `CompressUncoveredLines` (e.g., `1-3 5 7-12`)
- Quoted because it contains spaces

### Annotations (if `Annotations != nil`)

```csv
# Annotations
name,line_numbers
pkg/foo/bar.go,"10, 25, 42"
```

- Only files with `AnnotationsWithoutComments` are included

### Diff (if `Diff != nil`)

Two sub-sections:

```csv
# Diff
threshold,meets_threshold,percentage
0.50,true,0.25
```

```csv
# Diff Changes
name,current_coverage_%,current_total,current_covered,base_coverage_%,base_total,base_covered
pkg/foo/bar.go,85.0,200,170,80.0,180,144
pkg/new/file.go,50.0,100,50,,,
```

- For new files (`Base == nil`), base columns are empty
- Diff meta sub-section is always present when Diff section is shown
- If `Threshold` is nil, the `threshold` column is empty and `meets_threshold` is omitted (empty)
- Diff Changes sub-section is skipped if `len(Changes) == 0`

## Implementation Approach

Use `encoding/csv.Writer` for data rows (correct escaping of commas, quotes) and `fmt.Fprintf` for `# comment` lines (csv.Writer cannot write comments).

## Files Changed

### New files

| File | Purpose |
|------|---------|
| `internal/report/csv.go` | `CSVFormatter` implementing `Formatter` interface |
| `internal/report/csv_test.go` | Unit tests for CSV formatting |

### Modified files

| File | Change |
|------|--------|
| `internal/report/config.go` | Add `FormatCSV` constant; add to `validFormats` in `Validate()` |
| `internal/report/formatter.go` | Add `case "csv"` in `NewFormatter` |
| `cmd/go-test-coverage/check.go` | Update `--output-format` help text |
| `cmd/go-test-coverage/report.go` | Update `--output-format` help text |
| `cmd/go-test-coverage/diff.go` | Update `--output-format` help text |
| `.testcoverage.example.yml` | Mention `csv` in format comment |
| `cmd/go-test-coverage/integration_test.go` | Add CSV format integration test |

### Unchanged

`build.go`, `deliver.go`, `report.go`, `input.go` — the `Formatter` interface makes this a pure addition.

## CSVFormatter Design

```go
type CSVFormatter struct{}

func (f *CSVFormatter) Format(r Report) string
```

Private methods:
- `renderSummary(buf *bytes.Buffer, r Report)`
- `renderFileCoverage(buf *bytes.Buffer, s *CoverageSection)`
- `renderPackageCoverage(buf *bytes.Buffer, s *CoverageSection)`
- `renderUncoveredLines(buf *bytes.Buffer, stats []coverage.Stats)`
- `renderAnnotations(buf *bytes.Buffer, stats []coverage.Stats)`
- `renderDiff(buf *bytes.Buffer, d *DiffSection)`

Helper:
- `writeCSVSection(buf *bytes.Buffer, comment string, header []string, rows [][]string)` — writes `# comment`, header, and rows using `csv.Writer`

Reuses existing `CompressUncoveredLines` by writing to a `bytes.Buffer` and taking the string.

## Testing

### Unit tests (`csv_test.go`)

1. Full Report with all sections populated — verify all sections present with correct headers
2. Report with nil sections — verify only Summary appears
3. Escaping — values containing commas/quotes are properly escaped
4. Diff with `Base == nil` — base columns are empty
5. Empty `BelowThreshold` — section header present, no data rows

### Integration test

Add `TestCheckSubcommand_CSVFormat` — run check with `--output-format csv`, verify output contains `# Summary`.
