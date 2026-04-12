# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`go-test-coverage` is a Go CLI tool and GitHub Action that checks test coverage against configurable thresholds. It parses Go coverage profiles, analyzes them against per-file/package/total thresholds, and generates reports in text/markdown/JSON/CSV formats. It also supports coverage diffing between branches via breakdown snapshot files.

Module: `github.com/chelout/go-coverage`

## Common Commands

```bash
# Build
task build

# Run tests with coverage profile
task test

# Run short tests (10x with race detector, flaky detection)
task test:short

# Run short + full tests (mirrors make test)
task test:all

# Run a single test
go test -run TestName ./internal/check/...

# Lint
task lint

# Tidy
task tidy

# Check coverage thresholds locally
task coverage:check

# Generate coverage report (text to stdout)
task coverage:report

# Generate markdown report to file
task coverage:report:file

# Coverage diff workflow: save baseline, make changes, compare
task diff:snapshot
# ... make changes ...
task diff:compare

# Full CI pipeline locally (tidy + lint + test + coverage check)
task ci
```

## Architecture

Data flows through a pipeline of five internal packages:

```
coverage (parse profiles) → pipeline (orchestrate I/O) → check (apply thresholds) → report (build & format) → render (terminal styling)
```

### Internal Packages

- **`internal/coverage`** — Core data layer. Parses Go coverage profiles via `golang.org/x/tools/cover`, correlates profile blocks with source files using AST parsing, handles `// coverage-ignore` annotations, and calculates per-file `Stats` (total lines, covered lines, uncovered line numbers). Also handles stats serialization for breakdown files.

- **`internal/config`** — Configuration struct (`Config`) loaded via Viper. Defines thresholds (file/package/total), per-path override rules (regex-based), exclude patterns, diff settings, and output config. Validation lives here.

- **`internal/check`** — Decision engine. `Analyze()` compares `[]Stats` against thresholds with per-path override support (compiled regexes). Produces `AnalyzeResult` (pass/fail, files below threshold, diffs). `BuildInput()` converts results into `report.BuildInput`.

- **`internal/pipeline`** — Orchestration glue. `GenerateStats()` wraps coverage parsing. `SaveBreakdown()`/`LoadBreakdown()` handle persistence of coverage snapshots. `CalculateDiff()` compares current vs baseline stats.

- **`internal/report`** — Report building and formatting. `BuildReport()` filters analysis results through `OutputConfig` visibility modes (always/never/threshold/on-fail/auto) to produce a `Report` view model. Pluggable `Formatter` interface with Text/Markdown/JSON/CSV implementations. `Deliver()` routes to stdout or file.

- **`internal/render`** — Terminal rendering. Pretty-prints markdown via Glamour library, replaces emoji shortcodes, colorizes diff tables. Only active when outputting markdown to a TTY.

### CLI Structure (cmd/go-test-coverage)

Cobra-based with four subcommands:

| Command | Purpose | Exit codes |
|---------|---------|------------|
| `check` | Validate coverage against thresholds | 0=pass, 1=fail, 2=error |
| `report` | Generate report without failing | Always 0 |
| `diff` | Compare coverage against baseline breakdown | 0=pass, 1=threshold not met |
| `breakdown` | Save coverage snapshot for later diff | Always 0 |

Shared persistent flags: `--config`, `--profile`, `--debug`, `--source-dir`, `--log-format`, `--no-color`.

### GitHub Action

- **`action.yml`** — Docker-based action wrapping the CLI. Runs the `check` subcommand.
- **`action/source/action.yml`** — Composite action variant that builds from source.

## Linting

Uses golangci-lint v2 with an extensive linter set (`.golangci.yml`). Key constraints:
- Line length: 100 chars
- `goimports` with local prefix `github.com/chelout/go-coverage`
- Forbidden patterns: `time.Sleep`, `panic`, `os.Exit`, `fmt.Print`
- YAML tags must be kebab-case
- Tests are excluded from `funlen`, `maintidx`, `wrapcheck`
- Formatters: `gofmt`, `gofumpt`, `goimports`

## Test Conventions

- Tests use `testify` (assert/require)
- Test files use `_test.go` suffix in separate test packages (`_test`)
- `export_test.go` files expose internals for testing
- Parallel tests enforced by `paralleltest` and `tparallel` linters
- Short tests (`-short` flag) run with `-count=10` for flaky detection
- Coverage profile: `cover.profile` (local config uses this name, not `cover.out`)

## Configuration

Config file: `.testcoverage.yml` (see `.testcoverage.example.yml` for all options).
Local dev config: `.github/.testcoverage-local.yml` (75% total threshold, excludes `main.go`).

## PR Checklist

Before requesting review, ensure `task ci` passes (runs tidy + lint + test + coverage check).
