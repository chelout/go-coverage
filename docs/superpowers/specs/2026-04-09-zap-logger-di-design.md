# Zap Logger with Dependency Injection

**Date:** 2026-04-09
**Status:** Approved

## Summary

Replace the `internal/logger` package (zerolog + global state + in-memory buffer) with
a `*zap.Logger` created in `cmd/` and passed via function arguments (dependency injection).
No wrapper package. No log-to-file support.

## Goals

1. Structured logging with `zap.Logger`
2. Console output (stderr) — human-readable with colors by default, JSON in non-TTY (CI)
3. `--debug` flag adds debug-level messages to stderr
4. Progress logging (`"parsing profile 3/12..."`) at debug level
5. Clean DI — no global logger state, testable with `zaptest.NewLogger(t)`

## Non-Goals

- Writing logs to a file (`--log-file`)
- Custom log levels beyond zap's built-in set
- Logger middleware or hooks

## Architecture

### Logger Creation

A `newLogger` function in `cmd/go-test-coverage/` (~15-20 lines):

```go
func newLogger(debug bool, format string, noColor bool) (*zap.Logger, error)
```

- `format == "auto"` → `isatty(stderr)` ? console : json
- `format == "console"` → console encoder (with colors unless `noColor`)
- `format == "json"` → JSON encoder
- `debug == true` → `zap.DebugLevel`, otherwise `zap.InfoLevel`
- Output: always `stderr`

Called in `runCheck` before `check.Check`:

```go
zapLog, err := newLogger(cfg.Debug, logFormat, noColor)
// No Sync() needed — stderr is unbuffered, and zap.Sync() on stderr
// returns an error on Linux (/dev/stderr is not syncable).
pass, err := check.Check(os.Stdout, zapLog, cfg)
```

### CLI Flags

| Flag | Viper key | Default | Description |
|------|-----------|---------|-------------|
| `--log-format` | `log-format` | `"auto"` | `auto`, `console`, `json` |
| `--no-color` | `no-color` | `false` | Disable ANSI colors in console encoder |

Both are CLI-only (not in `.testcoverage.yml`). `--debug` remains unchanged.

### NO_COLOR Standard

Respect [no-color.org](https://no-color.org): if `NO_COLOR` environment variable is set
(any value), disable colors. `--no-color` flag takes priority.

### Dependency Injection — Call Tree

```
cmd/runCheck
 └─ *zap.Logger created here
     └─ check.Check(stdout, log, cfg)
         ├─ check.GenerateCoverageStats(log, cfg)
         │   └─ coverage.GenerateCoverageStats(log, coverageCfg)
         │       ├─ parseProfiles(log, paths)
         │       ├─ findFiles(log, profiles, sourceDir)
         │       │   └─ findModuleDirective(log, rootDir)
         │       └─ coverageForFile(...)  — no logger, does not log
         ├─ check.Analyze(...)  — no logger, pure logic
         └─ report.*  — no logger, formatting only
```

**Principle:** only functions that actually log receive `*zap.Logger`.

### Functions Receiving Logger

| Package | Function | Current log calls |
|---------|----------|-------------------|
| `check` | `Check` | 3 (Info, Error) |
| `coverage` | `GenerateCoverageStats` | 2 (Debug, Error) |
| `coverage` | `findModuleDirective` | 4 (Debug, Warn) |
| `coverage` | `findGoModWithWalk` | 3 (Error, Warn) |
| `coverage` | `findGoModFromRoot` | 1 (Error) |
| `coverage` | `parseProfiles` (via `mergeSameFileProfile`) | 2 (Debug) |

Functions without logging (`Analyze`, `report.*`, `StatsCalcTotal`, etc.) — signatures unchanged.

### What Gets Deleted

- `internal/logger/` package entirely
- `github.com/rs/zerolog` dependency
- Buffer mechanism (`logger.Bytes()`) and debug dump block in `check.Check`:
  ```go
  // This block is removed:
  if cfg.Debug {
      wout.Write(logger.Bytes())
      wout.Write([]byte("-------------------------\n\n"))
  }
  ```
- `logger.Init()` / `logger.Destruct()` calls in tests

### What Gets Added

- `go.uber.org/zap` dependency
- `golang.org/x/term` (or `mattn/go-isatty`) for TTY detection
- `--log-format` and `--no-color` CLI flags
- `newLogger()` function in `cmd/go-test-coverage/`

### Testing

Tests use `zaptest.NewLogger(t)` — logs are written to `t.Log()`, visible
only on test failure or with `go test -v`:

```go
func TestCheck(t *testing.T) {
    log := zaptest.NewLogger(t)
    pass, err := check.Check(buf, log, cfg)
}
```

### Console Output Example

With `--debug`:
```
2026-04-09T10:30:00.000+0300  INFO   running check...
2026-04-09T10:30:00.001+0300  INFO   using configuration  {"profile": "cover.out", "threshold.file": 80}
2026-04-09T10:30:00.002+0300  DEBUG  go.mod file found  {"file": "go.mod"}
2026-04-09T10:30:00.002+0300  DEBUG  using module directive  {"module": "github.com/vladopajic/go-test-coverage/v2"}
2026-04-09T10:30:00.010+0300  DEBUG  file excluded  {"file": "internal/testdata/mock.go"}
```

Without `--debug` — only INFO and above:
```
2026-04-09T10:30:00.000+0300  INFO   running check...
2026-04-09T10:30:00.001+0300  INFO   using configuration  {"profile": "cover.out", "threshold.file": 80}
```

JSON mode (CI):
```json
{"level":"info","ts":1744182600.000,"msg":"running check..."}
{"level":"info","ts":1744182600.001,"msg":"using configuration","profile":"cover.out","threshold.file":80}
```
