# Subcommands Design Spec

**Date:** 2026-04-09
**Status:** Draft
**Approach:** B — Shared pipeline with command-specific stages

## Goal

Decompose the monolithic root command into four focused subcommands (`check`, `report`, `diff`, `breakdown`). Introduce `internal/pipeline` package as the shared building-block layer between `internal/coverage` (parsing) and the CLI commands.

### Motivation

- **CI flexibility:** separate CI steps for generating breakdowns, comparing diffs, and checking thresholds.
- **Local developer experience:** quickly view a report or diff without configuring full threshold checks.
- **Architectural clarity:** break the god function `check.Check()` into composable operations, each doing one thing well.

## Decision: root command behavior

Root command (`go-test-coverage` without subcommand) shows help. All operations require an explicit subcommand. This is a **breaking change**.

## Package Architecture

### New package: `internal/pipeline`

Atomic operations over coverage data. Does not depend on `check` or `report`.

```
internal/pipeline/
├── stats.go         ← GenerateStats(log, cfg) → []coverage.Stats
├── breakdown.go     ← SaveBreakdown(path, stats) / LoadBreakdown(path) → []coverage.Stats
└── diff.go          ← CalculateDiff(current, base) / TotalPercentageDiff(current, base)
```

### What moves where

| Function | From | To |
|---|---|---|
| `GenerateCoverageStats` (wrapper with config mapping) | `internal/check/check.go` | `internal/pipeline/stats.go` |
| `saveCoverageBreakdown` | `internal/check/check.go` | `internal/pipeline/breakdown.go` (exported) |
| `loadBaseCoverageBreakdown` | `internal/check/check.go` | `internal/pipeline/breakdown.go` (exported) |
| `calculateStatsDiff` | `internal/check/analyze.go` | `internal/pipeline/diff.go` (exported) |
| `TotalPercentageDiff` | `internal/check/analyze.go` | `internal/pipeline/diff.go` |

### What stays in place

- **`internal/coverage`** — profile parsing, types (`Stats`, `FileCoverageDiff`), serialization. No changes.
- **`internal/check`** — `Analyze()`, `AnalyzeResult`, threshold logic, override logic. Becomes thinner (remove I/O and diff calculations). No longer imports `report`.
- **`internal/report`** — `BuildReport`, formatters, `Deliver`. No changes.
- **`internal/config`** — No changes (except composable validation, see below).

### Dependency graph

```
cmd/go-test-coverage/
    └── imports: pipeline, check, report, config

internal/pipeline/
    └── imports: coverage, config

internal/check/
    └── imports: coverage, config   ← no longer imports report

internal/report/
    └── imports: coverage

internal/coverage/
    └── imports: (external only)

internal/config/
    └── imports: report             ← (OutputConfig type only)
```

Key improvement: breaks the `check → report` dependency. `check` is now purely about analysis (thresholds, overrides); report orchestration moves to the cmd layer.

## CLI Layer

### File structure

```
cmd/go-test-coverage/
├── main.go           ← unchanged
├── root.go           ← PersistentFlags, PersistentPreRunE (config load), NO RunE
├── check.go          ← check subcommand
├── report.go         ← report subcommand
├── diff.go           ← diff subcommand
├── breakdown.go      ← breakdown subcommand
├── errors.go         ← CheckFailedError type
└── logger.go         ← unchanged
```

### PersistentFlags (inherited by all subcommands)

| Flag | Short | Description |
|---|---|---|
| `--config` | `-c` | Path to config file |
| `--profile` | `-p` | Coverage profile path |
| `--source-dir` | `-s` | Source directory |
| `--debug` | `-d` | Debug output |
| `--log-format` | | auto / console / json |
| `--no-color` | | Disable colored output |

### Subcommand: `check`

Full pipeline: thresholds + report + exit code. Primary CI scenario.

```
go-test-coverage check --config=.testcoverage.yml
go-test-coverage check -p cover.out -t 80 -f 70
```

**Own flags:** `--threshold-file` / `-f`, `--threshold-package` / `-k`, `--threshold-total` / `-t`, `--github-action-output` / `-o`, `--breakdown-file-name`, `--diff-base-breakdown-file-name`, `--output-format`, `--output-file-name`, all `--show-*` flags.

**Pipeline:**
```
pipeline.GenerateStats → pipeline.SaveBreakdown? → pipeline.LoadBreakdown?
    → check.Analyze → report.BuildReport → report.Format → report.Deliver
    → exit 1 if !pass
```

### Subcommand: `report`

Report generation without threshold checking. Always exit 0.

```
go-test-coverage report -p cover.out --output-format=markdown
go-test-coverage report --config=.testcoverage.yml --output-file-name=coverage.md
```

**Own flags:** `--output-format`, `--output-file-name`, all `--show-*` flags, `--breakdown-file-name`, `--diff-base-breakdown-file-name`.

**Pipeline:**
```
pipeline.GenerateStats → pipeline.SaveBreakdown? → pipeline.LoadBreakdown?
    → check.Analyze → report.BuildReport → report.Format → report.Deliver
    → exit 0 always (regardless of pass/fail)
```

**Note:** `report` calls `check.Analyze()` with the config as-is (thresholds may be 0 or from YAML). The report shows which files are below threshold — it just never fails. This is simpler than constructing a minimal `BuildInput` and more useful (the user sees the full picture).

### Subcommand: `diff`

Compare current coverage against a baseline.

```
go-test-coverage diff -p cover.out --base=coverage-main.json
go-test-coverage diff -p cover.out --base=coverage-main.json --threshold=-0.5
```

**Own flags:** `--base` (required — path to baseline breakdown), `--threshold` (optional — exit 1 if diff below), `--output-format`, `--output-file-name`.

**Pipeline:**
```
pipeline.GenerateStats → pipeline.LoadBreakdown(base)
    → pipeline.CalculateDiff → pipeline.TotalPercentageDiff
    → build Report with only Diff section → Formatter.Format → report.Deliver
    → exit 1 if threshold set && !met
```

**Note:** `diff` constructs a `Report` struct with only the `Diff` field populated (all other sections are `nil`). The existing formatters already handle nil sections gracefully — no separate `FormatDiff` function needed.

### Subcommand: `breakdown`

Generate breakdown file. Minimal command.

```
go-test-coverage breakdown -p cover.out --output=coverage.json
go-test-coverage breakdown --config=.testcoverage.yml --output=coverage.json
```

**Own flags:** `--output` / `-o` (required — output path).

**Pipeline:**
```
pipeline.GenerateStats → pipeline.SaveBreakdown
    → exit 0
```

## Configuration

### YAML format unchanged

The same `.testcoverage.yml` file works for all subcommands. Each command reads only the fields it needs; the rest are ignored.

### Field usage per subcommand

| Config field | `check` | `report` | `diff` | `breakdown` |
|---|:---:|:---:|:---:|:---:|
| `profile` | yes | yes | yes | yes |
| `exclude` | yes | yes | yes | yes |
| `threshold.*` | yes | — | — | — |
| `override` | yes | — | — | — |
| `breakdown-file-name` | yes | yes | — | yes |
| `diff.*` | yes | yes | yes | — |
| `output.*` | yes | yes | yes | — |
| `force-annotation-comment` | yes | yes | — | — |
| `github-action-output` | yes | — | — | — |

### Composable validation

Split `Config.Validate()` into focused validators:

```go
func (c *Config) ValidateProfile() error    { ... } // profile != ""
func (c *Config) ValidateThresholds() error { ... } // thresholds in range, overrides valid
func (c *Config) ValidateOutput() error     { ... } // output config valid
func (c *Config) ValidateExclude() error    { ... } // exclude regexps valid
func (c *Config) ValidateDiff() error       { ... } // diff config valid

// Backward-compatible aggregate:
func (c *Config) Validate() error { ... }
```

Per-subcommand validation:

| Subcommand | Validators |
|---|---|
| `check` | `ValidateProfile`, `ValidateThresholds`, `ValidateExclude`, `ValidateOutput` |
| `report` | `ValidateProfile`, `ValidateExclude`, `ValidateOutput` |
| `diff` | `ValidateProfile`, `ValidateExclude`, `ValidateDiff`, `ValidateOutput` |
| `breakdown` | `ValidateProfile`, `ValidateExclude` |

## Exit Codes

| Exit code | Meaning | When |
|---|---|---|
| `0` | Success | All operations completed, all checks passed |
| `1` | Check failed | `check`: thresholds not met. `diff`: threshold not met |
| `2` | Runtime error | Invalid config, file not found, invalid profile |

Per-subcommand:

| Subcommand | Exit 0 | Exit 1 | Exit 2 |
|---|---|---|---|
| `check` | all thresholds met | any threshold not met | error |
| `report` | always (on success) | — | error |
| `diff` | diff within threshold (or no threshold set) | diff below threshold | error |
| `breakdown` | file written | — | error |

### Implementation

```go
// cmd/go-test-coverage/main.go
func main() {
    rootCmd.SilenceErrors = true
    rootCmd.SilenceUsage = true

    if err := rootCmd.Execute(); err != nil {
        var checkErr *CheckFailedError
        if errors.As(err, &checkErr) {
            os.Exit(1)
        }
        fmt.Fprintln(os.Stderr, err)
        os.Exit(2)
    }
}
```

```go
// cmd/go-test-coverage/errors.go
type CheckFailedError struct{}
func (e *CheckFailedError) Error() string {
    return "coverage check failed: one or more thresholds not met"
}
```

Subcommands return `&CheckFailedError{}` for threshold failures, plain `error` for runtime errors. `os.Exit` lives only in `main()`.

## Testing

### Level 1: Unit tests for `internal/pipeline`

```
internal/pipeline/
├── stats_test.go       ← mock logger, fixed coverage profile → verify Stats[]
├── breakdown_test.go   ← tmpdir: Save → Load roundtrip, invalid path, corrupted data
└── diff_test.go        ← two Stats sets → expected diff, empty base, identical stats
```

Key cases:
- `GenerateStats`: invalid profile path, empty profile, multiple profiles via comma
- `SaveBreakdown` / `LoadBreakdown`: roundtrip, permissions error, corrupted JSON
- `CalculateDiff`: new files (not in base), removed files, no changes
- `TotalPercentageDiff`: zero base, zero current, identical values

### Level 2: Subcommand orchestration tests

Test that each command assembles the pipeline correctly. Direct calls to `runXxx` functions with prepared config, not through CLI.

Existing `internal/check` tests for `Check()` are adapted — part becomes pipeline unit tests, part becomes integration tests.

### Level 3: CLI integration tests

Extend existing cobra tests in `root_test.go`:

- `TestCheckSubcommand_PassesWithValidThresholds`
- `TestCheckSubcommand_FailsExitCode1`
- `TestCheckSubcommand_InvalidConfig_ExitCode2`
- `TestReportSubcommand_AlwaysExitZero`
- `TestReportSubcommand_MarkdownOutput`
- `TestDiffSubcommand_RequiresBaseFlag`
- `TestDiffSubcommand_ThresholdNotMet_ExitCode1`
- `TestBreakdownSubcommand_WritesFile`
- `TestBreakdownSubcommand_RequiresOutput`
- `TestRootWithoutSubcommand_ShowsHelp`

### Existing test migration

| Existing tests | Action |
|---|---|
| `internal/check/*_test.go` | `Analyze()` tests stay. `Check()` tests split into pipeline + integration |
| `internal/coverage/*_test.go` | No changes |
| `internal/report/*_test.go` | No changes |
| `cmd/go-test-coverage/root_test.go` | Adapt: current tests become `check` subcommand tests |

## Migration and Backward Compatibility

### Breaking changes

| Before | After |
|---|---|
| `go-test-coverage --config=.testcoverage.yml` | `go-test-coverage check --config=.testcoverage.yml` |
| `go-test-coverage -p cover.out -t 80` | `go-test-coverage check -p cover.out -t 80` |

### What needs updating

| Artifact | Change |
|---|---|
| `action/entrypoint.sh` (or equivalent) | Add `check` to invocation |
| `action/action.yml` | Update description |
| `.testcoverage.example.yml` | Update CLI examples in comments |
| `README.md` | Update all usage examples |
| Release notes | Document breaking change and migration path |

### GitHub Action isolation

GitHub Action users are not affected — the entrypoint is updated internally. The only user-facing change is for direct CLI users who need to add `check` to their command.

### Migration order

1. Create pipeline package, move functions
2. Create subcommands (check, report, diff, breakdown)
3. Remove RunE from root command
4. Update GitHub Action entrypoint
5. Update documentation
6. Adapt tests
