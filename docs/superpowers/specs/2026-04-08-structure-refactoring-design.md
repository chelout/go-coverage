# Structure Refactoring Design Spec

## Problem

The project's file structure has accumulated several issues during the output pipeline refactoring: duplicated types, misplaced functions, dead re-exports, IDE files in git, and non-standard binary layout. These create confusion when navigating the codebase and unnecessary boilerplate in the mapping code.

## Scope

Six targeted improvements, ordered by impact. No behavioral changes — all refactoring preserves existing functionality and test coverage.

## Changes

### 1. Consolidate `FileCoverageDiff` into `coverage/`

**Current state:** Three structurally identical types exist:
- `testcoverage.FileCoverageDiff` in `types.go`
- `report.InputFileCoverageDiff` in `report/input.go`
- `report.FileCoverageDiff` in `report/report.go`

Two manual mapping steps convert between them: `check.go:buildInput()` and `build.go:34-36`.

**Change:** Define a single canonical `coverage.FileCoverageDiff` in `pkg/testcoverage/coverage/types.go`. Both `testcoverage` and `report` already import `coverage`, so no new dependencies. Remove `InputFileCoverageDiff` from `report/input.go`. Remove `FileCoverageDiff` from `testcoverage/types.go`. Update `report/report.go` to use `coverage.FileCoverageDiff`. Remove the type conversion loop in `build.go:34-36` and the per-field mapping in `check.go:buildInput()` for the `Diff` field.

**Files affected:**
- `pkg/testcoverage/coverage/types.go` — add `FileCoverageDiff`
- `pkg/testcoverage/types.go` — remove `FileCoverageDiff`
- `pkg/testcoverage/report/input.go` — remove `InputFileCoverageDiff`, use `coverage.FileCoverageDiff`
- `pkg/testcoverage/report/report.go` — replace `FileCoverageDiff` with `coverage.FileCoverageDiff`
- `pkg/testcoverage/report/build.go` — remove type conversion loop, use `input.Diff` directly
- `pkg/testcoverage/check.go` — simplify `buildInput()`, pass `Diff` without per-element mapping

### 2. Move `SetGithubActionOutput` into `report/`

**Current state:** `pkg/testcoverage/report.go` contains `SetGithubActionOutput(result AnalyzeResult, report string) error` plus helpers (`openGitHubOutput`, `setOutputValue`, `marshalReportValue`). It depends on `AnalyzeResult` but only uses `result.TotalStats.CoveredPercentage()` — a single int.

**Change:** Move all functions to `pkg/testcoverage/report/github_output.go` with a simplified signature:

```go
func SetGithubActionOutput(totalCoveragePercent int, bestReport string) error
```

Move tests to `pkg/testcoverage/report/github_output_test.go`. Update `check.go` call site:

```go
err = report.SetGithubActionOutput(result.TotalStats.CoveredPercentage(), bestReport)
```

Remove re-exported symbols from `export_test.go` (`GaOutputFileEnv`, `GaOutputTotalCoverage`, `GaOutputReport`, `SetOutputValue`).

**Files affected:**
- `pkg/testcoverage/report.go` — delete
- `pkg/testcoverage/report_test.go` — delete
- `pkg/testcoverage/export_test.go` — remove 4 symbols
- `pkg/testcoverage/report/github_output.go` — create
- `pkg/testcoverage/report/github_output_test.go` — create
- `pkg/testcoverage/check.go` — update call site

### 3. Remove re-export aliases from `config.go`

**Current state:** `config.go` contains 3 type aliases and 8 const re-exports for `report.ShowMode`, `report.Format`, `report.OutputConfig`, and their constants. The only Go code consumer is `main_config.go:48-50` using `testcoverage.Format`.

**Change:** Delete all type aliases and const re-exports from `config.go`. Update `main_config.go` to import `report` package directly and use `report.Format`.

**Files affected:**
- `pkg/testcoverage/config.go` — remove type aliases and const re-exports
- `main_config.go` (or `cmd/go-test-coverage/main_config.go` after change #5) — add `report` import, use `report.Format`

### 4. Remove `.idea/` from git tracking

**Current state:** `.gitignore` has `/.idea` but 7 `.idea/` files were committed before the ignore rule was added.

**Change:** `git rm -r --cached .idea/` to remove from index while preserving local files.

### 5. Move binary to `cmd/go-test-coverage/`

**Current state:** `main.go` and `main_config.go` live in the project root. This is non-standard for Go projects.

**Change:** Create `cmd/go-test-coverage/` and move `main.go`, `main_config.go`, `main_config_test.go` there. Update build/run references:

| File | Current | Updated |
|---|---|---|
| `Dockerfile:15` | `go build -o go-test-coverage .` | `go build -o go-test-coverage ./cmd/go-test-coverage` |
| `Makefile:30` | `go run ./` | `go run ./cmd/go-test-coverage` |
| `action/source/action.yml:115` | `go run github.com/vladopajic/go-test-coverage/v2@...` | `go run github.com/vladopajic/go-test-coverage/v2/cmd/go-test-coverage@...` |

**Files affected:**
- `main.go` → `cmd/go-test-coverage/main.go`
- `main_config.go` → `cmd/go-test-coverage/main_config.go`
- `main_config_test.go` → `cmd/go-test-coverage/main_config_test.go`
- `Dockerfile` — update build path
- `Makefile` — update run path
- `action/source/action.yml` — update `go run` path

### 6. Simplify `BuildInput.Diff` (automatic from #1)

No additional work needed. After change #1, `BuildInput.Diff` becomes `[]coverage.FileCoverageDiff`, matching `AnalyzeResult.Diff`. The `buildInput()` function passes the slice directly instead of element-by-element conversion.

## Execution Order

Changes should be applied in this order to minimize intermediate breakage:

1. **#1** (consolidate `FileCoverageDiff`) — foundational, unblocks #6
2. **#2** (move `SetGithubActionOutput`) — independent
3. **#3** (remove re-exports) — independent, but cleaner after #2 shrinks `export_test.go`
4. **#4** (remove `.idea/`) — independent, trivial
5. **#5** (move to `cmd/`) — do last, as it changes import paths in `main_config.go` which is also touched by #3

## Testing

All existing tests must pass after each change. No new tests required — this is a restructuring with no behavioral changes. Run `make test` and `make lint` after each step.
