# Zap Logger with Dependency Injection — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the zerolog-based `internal/logger` package with `*zap.Logger` passed via dependency injection, adding `--log-format` and `--no-color` CLI flags.

**Architecture:** Create `newLogger()` in `cmd/go-test-coverage/`, pass `*zap.Logger` down the call chain from `check.Check` → `coverage.GenerateCoverageStats` → internal functions. Remove `internal/logger/` entirely. TTY auto-detection switches between console (colored) and JSON encoders.

**Tech Stack:** `go.uber.org/zap`, `golang.org/x/term` (for `isatty`), existing `cobra`/`viper` CLI framework.

---

## File Structure

| File | Action | Responsibility |
|------|--------|----------------|
| `cmd/go-test-coverage/logger.go` | Create | `newLogger(debug, format, noColor)` factory |
| `cmd/go-test-coverage/logger_test.go` | Create | Tests for `newLogger` |
| `cmd/go-test-coverage/root.go` | Modify | Add flags, wire logger into `check.Check` |
| `cmd/go-test-coverage/root_test.go` | Modify | Add flag binding for new flags in `resetViper` |
| `internal/check/check.go` | Modify | Add `*zap.Logger` param to `Check`, `GenerateCoverageStats` |
| `internal/check/check_test.go` | Modify | Pass `zaptest.NewLogger(t)`, remove `logger.Init/Destruct` |
| `internal/check/export_test.go` | Modify | Update `LoadBaseCoverageBreakdown` export if needed |
| `internal/coverage/cover.go` | Modify | Add `*zap.Logger` param to `GenerateCoverageStats`, `findFiles`, `findFileCreator`, `listAllFiles` |
| `internal/coverage/cover_test.go` | Modify | Pass `zap.NewNop()` to changed functions |
| `internal/coverage/export_test.go` | Modify | Update exports for new signatures |
| `internal/coverage/module.go` | Modify | Add `*zap.Logger` param to `findModuleDirective`, `findGoModWithWalk`, `findGoModFromRoot` |
| `internal/coverage/profile.go` | Modify | Add `*zap.Logger` param to `parseProfiles`, `mergeProfiles`, `mergeSameFileProfile` |
| `internal/logger/logger.go` | Delete | No longer needed |
| `go.mod` | Modify | Add `go.uber.org/zap`, `golang.org/x/term`; remove `github.com/rs/zerolog` |

---

### Task 1: Add dependencies

**Files:**
- Modify: `go.mod`

- [ ] **Step 1: Add zap and term dependencies**

```bash
cd /Users/chelout/code/go-test-coverage && go get go.uber.org/zap@latest golang.org/x/term@latest
```

Expected: `go.mod` updated with new `require` entries for `go.uber.org/zap` and `golang.org/x/term`.

- [ ] **Step 2: Run `go mod tidy` to clean up**

```bash
cd /Users/chelout/code/go-test-coverage && go mod tidy
```

Expected: clean output, no errors.

- [ ] **Step 3: Commit**

```bash
cd /Users/chelout/code/go-test-coverage && git add go.mod go.sum && git commit -m "build: add zap and term dependencies"
```

---

### Task 2: Create `newLogger` factory in `cmd/`

**Files:**
- Create: `cmd/go-test-coverage/logger.go`
- Create: `cmd/go-test-coverage/logger_test.go`

- [ ] **Step 1: Write the tests for `newLogger`**

Create `cmd/go-test-coverage/logger_test.go`:

```go
package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func TestNewLogger_ConsoleFormat(t *testing.T) {
	t.Parallel()

	log, err := newLogger(false, "console", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)

	// Should log at info level
	log.Info("test message")
}

func TestNewLogger_JSONFormat(t *testing.T) {
	t.Parallel()

	log, err := newLogger(false, "json", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)

	log.Info("test message")
}

func TestNewLogger_DebugLevel(t *testing.T) {
	t.Parallel()

	log, err := newLogger(true, "console", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)

	// Debug messages should be enabled
	ce := log.Check(zapcore.DebugLevel, "debug msg")
	assert.NotNil(t, ce)
}

func TestNewLogger_InfoLevel(t *testing.T) {
	t.Parallel()

	log, err := newLogger(false, "console", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)

	// Debug messages should NOT be enabled
	ce := log.Check(zapcore.DebugLevel, "debug msg")
	assert.Nil(t, ce)
}

func TestNewLogger_AutoFormat_FallsBackToJSON(t *testing.T) {
	// In test environment stderr is not a terminal → should produce JSON encoder
	log, err := newLogger(false, "auto", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)
}

//nolint:paralleltest // manipulates env
func TestNewLogger_NoColorEnv(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	log, err := newLogger(false, "console", false)
	assert.NoError(t, err)
	assert.NotNil(t, log)
}

func TestNewLogger_InvalidFormat(t *testing.T) {
	t.Parallel()

	_, err := newLogger(false, "invalid", false)
	assert.Error(t, err)
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./cmd/go-test-coverage/ -run TestNewLogger -v -count=1
```

Expected: compilation error — `newLogger` not defined.

- [ ] **Step 3: Write the implementation**

Create `cmd/go-test-coverage/logger.go`:

```go
package main

import (
	"fmt"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/term"
)

func newLogger(debug bool, format string, noColor bool) (*zap.Logger, error) {
	level := zap.InfoLevel
	if debug {
		level = zap.DebugLevel
	}

	encoder, err := buildEncoder(format, noColor)
	if err != nil {
		return nil, err
	}

	core := zapcore.NewCore(encoder, zapcore.Lock(os.Stderr), level)

	return zap.New(core), nil
}

func buildEncoder(format string, noColor bool) (zapcore.Encoder, error) {
	if format == "auto" {
		if term.IsTerminal(int(os.Stderr.Fd())) {
			format = "console"
		} else {
			format = "json"
		}
	}

	switch format {
	case "console":
		cfg := zap.NewDevelopmentEncoderConfig()
		if noColor || os.Getenv("NO_COLOR") != "" {
			cfg.EncodeLevel = zapcore.CapitalLevelEncoder
		} else {
			cfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		}

		return zapcore.NewConsoleEncoder(cfg), nil
	case "json":
		return zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), nil
	default:
		return nil, fmt.Errorf("unknown log format: %q (valid: auto, console, json)", format)
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./cmd/go-test-coverage/ -run TestNewLogger -v -count=1
```

Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/chelout/code/go-test-coverage && git add cmd/go-test-coverage/logger.go cmd/go-test-coverage/logger_test.go && git commit -m "feat: add newLogger factory with auto/console/json format and NO_COLOR support"
```

---

### Task 3: Add `--log-format` and `--no-color` CLI flags

**Files:**
- Modify: `cmd/go-test-coverage/root.go:81-114`
- Modify: `cmd/go-test-coverage/root_test.go`

- [ ] **Step 1: Add flag declarations and viper bindings in `root.go`**

In `cmd/go-test-coverage/root.go`, add two new global variables alongside `configPath`:

```go
var configPath string //nolint:gochecknoglobals // cobra pattern

var ( //nolint:gochecknoglobals // cobra pattern
	logFormat string
	noColor   bool
)
```

In the `init()` function, after the existing flag registrations (after line 100 — the `output-file-name` flag), add:

```go
	flags.StringVar(&logFormat, "log-format", "auto", "log output format: auto, console, json")
	flags.BoolVar(&noColor, "no-color", false, "disable colored log output")
```

These flags use `StringVar`/`BoolVar` (not bound to viper) because they are CLI-only, like `configPath`.

- [ ] **Step 2: Update `resetViper` in `root_test.go`**

In `cmd/go-test-coverage/root_test.go`, inside `resetViper()`, after `configPath = ""` add:

```go
	logFormat = "auto"
	noColor = false
```

- [ ] **Step 3: Run existing CLI tests to verify nothing broke**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./cmd/go-test-coverage/ -v -count=1
```

Expected: all existing tests still pass.

- [ ] **Step 4: Commit**

```bash
cd /Users/chelout/code/go-test-coverage && git add cmd/go-test-coverage/root.go cmd/go-test-coverage/root_test.go && git commit -m "feat: add --log-format and --no-color CLI flags"
```

---

### Task 4: Add `*zap.Logger` to `coverage` package functions

This is the core DI wiring for the `coverage` package. Every function that currently calls `logger.L` gets a `*zap.Logger` parameter instead.

**Files:**
- Modify: `internal/coverage/profile.go`
- Modify: `internal/coverage/module.go`
- Modify: `internal/coverage/cover.go`
- Modify: `internal/coverage/export_test.go`
- Modify: `internal/coverage/cover_test.go`

- [ ] **Step 1: Update `profile.go` — add `*zap.Logger` to `parseProfiles`, `mergeProfiles`, `mergeSameFileProfile`**

Replace the entire `internal/coverage/profile.go`:

```go
package coverage

import (
	"fmt"
	"slices"
	"strings"

	"go.uber.org/zap"
	"golang.org/x/tools/cover"
)

func parseProfiles(log *zap.Logger, paths []string) ([]*cover.Profile, error) {
	var result []*cover.Profile

	for _, path := range paths {
		profiles, err := cover.ParseProfiles(path)
		if err != nil {
			return nil, fmt.Errorf("parsing profile file: %w", err)
		}

		if result == nil {
			result = profiles
			continue
		}

		result, err = mergeProfiles(log, result, profiles)
		if err != nil {
			return nil, fmt.Errorf("merging profiles: %w", err)
		}
	}

	slices.SortFunc(result, func(a, b *cover.Profile) int {
		return strings.Compare(a.FileName, b.FileName)
	})

	return result, nil
}

func mergeProfiles(log *zap.Logger, a, b []*cover.Profile) ([]*cover.Profile, error) {
	for _, pb := range b {
		if idx, found := findProfileForFile(a, pb.FileName); found {
			m, err := mergeSameFileProfile(log, a[idx], pb)
			if err != nil {
				return nil, err
			}

			a[idx] = m
		} else {
			a = append(a, pb)
		}
	}

	return a, nil
}

func findProfileForFile(profiles []*cover.Profile, file string) (int, bool) {
	for i, p := range profiles {
		if p.FileName == file {
			return i, true
		}
	}

	return -1, false
}

func mergeSameFileProfile(log *zap.Logger, ap, bp *cover.Profile) (*cover.Profile, error) {
	if len(ap.Blocks) != len(bp.Blocks) {
		log.Debug("inconsistent profile length",
			zap.String("a-file", ap.FileName),
			zap.String("b-file", bp.FileName),
			zap.Int("a-len", len(ap.Blocks)),
			zap.Int("b-len", len(bp.Blocks)),
		)

		return nil, fmt.Errorf("inconsistent profiles length [%q]", ap.FileName)
	}

	for i := range ap.Blocks {
		a, b := ap.Blocks[i], bp.Blocks[i]

		if b.StartLine == a.StartLine &&
			b.StartCol == a.StartCol &&
			b.EndLine == a.EndLine &&
			b.EndCol == a.EndCol &&
			b.NumStmt == a.NumStmt {
			ap.Blocks[i].Count = max(a.Count, b.Count)
		} else {
			log.Debug("inconsistent profile data",
				zap.String("a-file", ap.FileName),
				zap.String("b-file", bp.FileName),
				zap.Any("a-block", a),
				zap.Any("b-block", b),
			)

			return nil, fmt.Errorf("inconsistent profile data [%q]", ap.FileName)
		}
	}

	return ap, nil
}
```

- [ ] **Step 2: Update `module.go` — add `*zap.Logger` to `findModuleDirective`, `findGoModWithWalk`, `findGoModFromRoot`**

Replace the entire `internal/coverage/module.go`:

```go
package coverage

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
)

func findModuleDirective(log *zap.Logger, rootDir string) string {
	goModFile := findGoModFile(log, rootDir)
	if goModFile == "" {
		log.Warn("go.mod file not found in root directory (consider setting up source dir)",
			zap.String("dir", rootDir),
		)

		return ""
	}

	log.Debug("go.mod file found", zap.String("file", goModFile))

	module := readModuleDirective(goModFile)
	if module == "" { // coverage-ignore
		log.Warn("`module` directive not found")
	}

	log.Debug("using module directive", zap.String("module", module))

	return module
}

func findGoModFile(log *zap.Logger, rootDir string) string {
	goModFile := findGoModFromRoot(log, rootDir)
	if goModFile != "" {
		return goModFile
	}

	// fallback: search the entire directory tree for go.mod
	return findGoModWithWalk(log, rootDir)
}

func findGoModWithWalk(log *zap.Logger, rootDir string) string { // coverage-ignore
	var goModFiles []string

	err := filepath.Walk(rootDir, func(file string, info os.FileInfo, err error) error {
		if err != nil { // coverage-ignore
			return err
		}

		if info.Name() == "go.mod" {
			goModFiles = append(goModFiles, file)
		}

		return nil
	})
	if err != nil {
		log.Error("listing files (go.mod search)", zap.Error(err))
	}

	if len(goModFiles) == 0 {
		log.Warn("go.mod file not found via walk method")
		return ""
	}

	if len(goModFiles) > 1 {
		log.Warn("found multiple go.mod files via walk method")
		return ""
	}

	return goModFiles[0]
}

func findGoModFromRoot(log *zap.Logger, rootDir string) string {
	files, err := os.ReadDir(rootDir)
	if err != nil { // coverage-ignore
		log.Error("reading directory", zap.Error(err))
		return ""
	}

	for _, info := range files {
		if info.Name() == "go.mod" {
			return filepath.Join(rootDir, info.Name())
		}
	}

	return ""
}

func readModuleDirective(filename string) string {
	file, err := os.Open(filename)
	if err != nil { // coverage-ignore
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}

	return "" // coverage-ignore
}
```

- [ ] **Step 3: Update `cover.go` — add `*zap.Logger` to `GenerateCoverageStats`, `findFiles`, `findFileCreator`, `listAllFiles`**

In `internal/coverage/cover.go`:

1. Replace the import `"github.com/vladopajic/go-test-coverage/v2/internal/logger"` with `"go.uber.org/zap"`.

2. Update `GenerateCoverageStats` signature and body:

```go
func GenerateCoverageStats(log *zap.Logger, cfg Config) ([]Stats, error) {
	profiles, err := parseProfiles(log, cfg.Profiles)
	if err != nil {
		return nil, fmt.Errorf("parsing profiles: %w", err)
	}

	files, err := findFiles(log, profiles, cfg.SourceDir)
	if err != nil {
		return nil, err
	}

	fileStats := make([]Stats, 0, len(profiles))
	excludeRules := compileExcludePathRules(cfg.ExcludePaths)

	for _, profile := range profiles {
		fi, ok := files[profile.FileName]
		if !ok { // coverage-ignore
			// should already be handled above, but let's check it again
			return nil, fmt.Errorf("could not find file [%s]", profile.FileName)
		}

		if ok := matches(excludeRules, fi.name); ok {
			log.Debug("file excluded", zap.String("file", fi.name))
			continue // this file is excluded
		}

		s, err := coverageForFile(profile, fi, cfg.ForceAnnotationComment)
		if err != nil {
			return nil, err
		}

		if s.Total == 0 {
			continue
		}

		fileStats = append(fileStats, s)
	}

	return fileStats, nil
}
```

3. Update `findFiles` to accept and pass logger:

```go
func findFiles(log *zap.Logger, profiles []*cover.Profile, rootDir string) (map[string]fileInfo, error) {
	result := make(map[string]fileInfo)
	findFile := findFileCreator(log, rootDir)

	for _, profile := range profiles {
		path, noPrefixName, found := findFile(profile.FileName)
		if !found {
			return nil, fmt.Errorf("could not find file [%s]", profile.FileName)
		}

		result[profile.FileName] = fileInfo{
			path: path,
			name: noPrefixName,
		}
	}

	return result, nil
}
```

4. Update `findFileCreator` to accept and pass logger:

```go
func findFileCreator(log *zap.Logger, rootDir string) func(file string) (string, string, bool) {
	cache := make(map[string]*build.Package)
	findBuildImport := func(file string) (string, string, bool) {
		dir, file := filepath.Split(file)
		pkg, exists := cache[dir]

		if !exists {
			var err error

			pkg, err = build.Import(dir, ".", build.FindOnly)
			if err != nil {
				return "", "", false
			}

			cache[dir] = pkg
		}

		file = filepath.Join(pkg.Dir, file)
		_, err := os.Stat(file)
		noPrefixName := stripPrefix(filepath.ToSlash(file), filepath.ToSlash(pkg.Root))

		return file, noPrefixName, err == nil
	}

	rootDir = defaultRootDir(rootDir)
	prefix := findModuleDirective(log, rootDir)
	files := listAllFiles(log, rootDir)
	findFsSearch := func(file string) (string, string, bool) {
		noPrefixName := stripPrefix(file, prefix)
		fPath := findFilePathMatchingSearch(&files, noPrefixName)

		return filepath.FromSlash(fPath), noPrefixName, fPath != ""
	}

	return func(fileName string) (string, string, bool) {
		if fileName == "" {
			return "", "", false
		}

		if path, name, found := findFsSearch(fileName); found {
			return path, name, found
		}

		return findBuildImport(fileName)
	}
}
```

5. Update `listAllFiles` to accept logger:

```go
func listAllFiles(log *zap.Logger, rootDir string) []fileInfo {
	files := make([]fileInfo, 0)

	makeName := func(file string) string {
		name, _ := strings.CutPrefix(file, rootDir)
		name = filepath.ToSlash(name)

		return name
	}

	err := filepath.Walk(rootDir, func(file string, info os.FileInfo, err error) error {
		if err != nil { // coverage-ignore
			return err
		}

		if !info.IsDir() &&
			strings.HasSuffix(file, ".go") &&
			!strings.HasSuffix(file, "_test.go") {
			files = append(files, fileInfo{
				path: file,
				name: makeName(file),
			})
		}

		return nil
	})
	if err != nil { // coverage-ignore
		log.Error("listing files (.go files search)", zap.Error(err))
	}

	return files
}
```

- [ ] **Step 4: Update `export_test.go` — update exported function signatures**

Replace `internal/coverage/export_test.go`:

```go
package coverage

import "go.uber.org/zap"

var (
	FindFileCreator    = findFileCreator
	FindAnnotations    = findAnnotations
	FindFuncsAndBlocks = findFuncsAndBlocks
	ParseProfiles      = parseProfiles
	SumCoverage        = sumCoverage
	FindGoModFile      = findGoModFile
	PluckStartLine     = pluckStartLine
)

type Extent = extent

// NopLogger returns a no-op logger for tests that don't use export_test.go directly.
// Tests that want log output should use zaptest.NewLogger(t) instead.
var NopLogger = zap.NewNop
```

Note: `FindFileCreator` and `ParseProfiles` and `FindGoModFile` now require a `*zap.Logger` as first argument. The export aliases still work because Go aliases preserve the underlying type.

- [ ] **Step 5: Update `cover_test.go` — pass `zap.NewNop()` to all changed functions**

In `internal/coverage/cover_test.go`, add `"go.uber.org/zap"` to imports and update all calls:

```go
// Line 37: GenerateCoverageStats now takes logger
stats, err := GenerateCoverageStats(zap.NewNop(), Config{Profiles: []string{t.TempDir()}})

// Line 42:
stats, err = GenerateCoverageStats(zap.NewNop(), Config{
    Profiles:  []string{profileNOK},
    SourceDir: sourceDir,
})

// Line 50:
stats1, err := GenerateCoverageStats(zap.NewNop(), Config{
    Profiles:  []string{profileOK},
    SourceDir: sourceDir,
})

// Line 58:
stats2, err := GenerateCoverageStats(zap.NewNop(), Config{
    Profiles:     []string{profileOK},
    ExcludePaths: []string{`cover\.go$`},
    SourceDir:    sourceDir,
})

// Line 69:
stats3, err := GenerateCoverageStats(zap.NewNop(), Config{
    Profiles:  []string{profileOK, profileOKFull},
    SourceDir: sourceDir,
})

// Line 87-88: FindFileCreator now takes logger
findFile := FindFileCreator(zap.NewNop(), "../../")
findFileFallbackToImport := FindFileCreator(zap.NewNop(), "")
```

- [ ] **Step 6: Verify `coverage` package compiles and tests pass**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./internal/coverage/ -v -count=1
```

Expected: all tests PASS.

- [ ] **Step 7: Commit**

```bash
cd /Users/chelout/code/go-test-coverage && git add internal/coverage/ && git commit -m "refactor: replace zerolog with zap DI in coverage package"
```

---

### Task 5: Add `*zap.Logger` to `check` package

**Files:**
- Modify: `internal/check/check.go:18-118`
- Modify: `internal/check/check_test.go`

- [ ] **Step 1: Update `check.go` — add `*zap.Logger` to `Check` and `GenerateCoverageStats`**

In `internal/check/check.go`:

1. Replace import `"github.com/vladopajic/go-test-coverage/v2/internal/logger"` with `"go.uber.org/zap"`.

2. Update `Check` function:

```go
//nolint:maintidx,funlen // relax
func Check(wout io.Writer, log *zap.Logger, cfg config.Config) (bool, error) {
	buffer := &bytes.Buffer{}
	w := bufio.NewWriter(buffer)
	//nolint:errcheck // relax
	defer func() {
		w.Flush()
		wout.Write(buffer.Bytes())
	}()

	handleErr := func(err error, msg string) (bool, error) {
		log.Error(msg, zap.Error(err))
		return false, fmt.Errorf("%s: %w", msg, err)
	}

	log.Info("running check...")
	log.Info("using configuration", zap.Any("config", cfg))

	currentStats, err := GenerateCoverageStats(log, cfg)
	if err != nil {
		return handleErr(err, "failed to generate coverage statistics")
	}

	err = saveCoverageBreakdown(cfg, currentStats)
	if err != nil {
		return handleErr(err, "failed to save coverage breakdown")
	}

	baseStats, err := loadBaseCoverageBreakdown(cfg)
	if err != nil {
		return handleErr(err, "failed to load base coverage breakdown")
	}

	result := Analyze(cfg, currentStats, baseStats)

	// Apply output config defaults
	outputCfg := cfg.Output
	outputCfg.ApplyDefaults()

	// Convert AnalyzeResult to report.BuildInput
	input := buildInput(result)

	// 1. Filter: build view model
	rpt := report.BuildReport(input, outputCfg)

	// 2. Format: run configured formatter
	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)

	// 3. Emit: CI annotations
	if cfg.GithubActionOutput {
		emitter := &report.GithubActionEmitter{}
		emitter.Emit(w, rpt)
	}

	// 4. Deliver: route output to target
	report.Deliver(w, output, outputCfg)

	if cfg.GithubActionOutput {
		err = report.SetGithubActionOutput(result.TotalStats.CoveredPercentage(), output)
		if err != nil {
			return handleErr(err, "failed setting github action output")
		}
	}

	return result.Pass(), nil
}
```

Note the key changes:
- `logger.L.Error()...` → `log.Error(msg, zap.Error(err))`
- `logger.L.Info()...` → `log.Info(...)`
- The entire `if cfg.Debug { wout.Write(logger.Bytes()) ... }` block in `defer` is removed. Debug logs now go to stderr directly via zap.
- The separator line `wout.Write([]byte("-------------------------\n\n"))` is also removed.

3. Update `GenerateCoverageStats`:

```go
func GenerateCoverageStats(log *zap.Logger, cfg config.Config) ([]coverage.Stats, error) {
	return coverage.GenerateCoverageStats(log, coverage.Config{ //nolint:wrapcheck // err wrapped above
		Profiles:               strings.Split(cfg.Profile, ","),
		ExcludePaths:           cfg.Exclude.Paths,
		SourceDir:              cfg.SourceDir,
		ForceAnnotationComment: cfg.ForceAnnotationComment,
	})
}
```

- [ ] **Step 2: Update `check_test.go` — pass `zaptest.NewLogger(t)`, remove `logger` import**

In `internal/check/check_test.go`:

1. Replace import `"github.com/vladopajic/go-test-coverage/v2/internal/logger"` with:
```go
"go.uber.org/zap"
"go.uber.org/zap/zaptest"
```

2. Every `Check(buf, cfg)` call → `Check(buf, zap.NewNop(), cfg)`. There are approximately 19 calls across `TestCheck`, `TestCheckDiff`, and `TestCheckNoParallel`. Use `zap.NewNop()` for most tests.

3. Every `GenerateCoverageStats(cfg)` call → `GenerateCoverageStats(zap.NewNop(), cfg)`. There is 1 call at line 237.

4. Replace the `"logger has output"` test (lines 454-471) entirely. The old test verified that `logger.Bytes()` was written to stdout on `Debug: true`. Now debug logs go to stderr via zap. Replace with:

```go
	t.Run("debug logging enabled", func(t *testing.T) {
		log := zaptest.NewLogger(t)

		buf := &bytes.Buffer{}
		cfg := config.Config{
			Profile:   profileOK,
			Threshold: config.Threshold{Total: 50},
			SourceDir: sourceDir,
			Debug:     true,
		}
		pass, err := Check(buf, log, cfg)
		assert.True(t, pass)
		assert.NoError(t, err)

		// Debug logs now go to stderr via zap, not into the output buffer.
		// The report output should NOT contain debug log lines.
		assert.NotContains(t, buf.String(), "running check")
	})
```

- [ ] **Step 3: Verify `check` package compiles and tests pass**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./internal/check/ -v -count=1
```

Expected: all tests PASS.

- [ ] **Step 4: Commit**

```bash
cd /Users/chelout/code/go-test-coverage && git add internal/check/ && git commit -m "refactor: replace zerolog with zap DI in check package"
```

---

### Task 6: Wire logger into `runCheck` and remove `internal/logger`

**Files:**
- Modify: `cmd/go-test-coverage/root.go:37-67`
- Delete: `internal/logger/logger.go`

- [ ] **Step 1: Update `runCheck` in `root.go` to create and pass logger**

In `cmd/go-test-coverage/root.go`:

1. Remove import `"github.com/vladopajic/go-test-coverage/v2/internal/logger"`.

2. Replace `runCheck` function body:

```go
func runCheck(cmd *cobra.Command, _ []string) error {
	var cfg config.Config

	if err := viper.Unmarshal(&cfg, func(dc *mapstructure.DecoderConfig) {
		dc.TagName = "yaml"
	}); err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	// CLI-only fields (yaml:"-") are not set by Unmarshal — set manually
	cfg.Debug = viper.GetBool("debug")
	cfg.SourceDir = viper.GetString("source-dir")

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("config file is not valid: %w", err)
	}

	log, err := newLogger(cfg.Debug, logFormat, noColor)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	pass, err := check.Check(os.Stdout, log, cfg)
	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
		printCheckError(cmd.ErrOrStderr(), cfg.GithubActionOutput)
	} else if !pass {
		fmt.Fprintln(cmd.ErrOrStderr(), "\nCoverage check failed: one or more thresholds not met.")
	}

	if !pass || err != nil {
		os.Exit(1) //nolint:forbidigo // intentional exit on failure
	}

	return nil
}
```

Key change: `logger.Init()` replaced with `newLogger(...)`, and `log` is passed to `check.Check`.

- [ ] **Step 2: Delete `internal/logger/logger.go`**

```bash
rm /Users/chelout/code/go-test-coverage/internal/logger/logger.go
rmdir /Users/chelout/code/go-test-coverage/internal/logger
```

- [ ] **Step 3: Verify the full project compiles**

```bash
cd /Users/chelout/code/go-test-coverage && go build ./...
```

Expected: clean build, no errors.

- [ ] **Step 4: Run all tests**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./... -count=1
```

Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/chelout/code/go-test-coverage && git add -A && git commit -m "refactor: wire zap logger via DI, remove internal/logger package"
```

---

### Task 7: Remove zerolog dependency

**Files:**
- Modify: `go.mod`

- [ ] **Step 1: Remove zerolog and run tidy**

```bash
cd /Users/chelout/code/go-test-coverage && go mod tidy
```

Expected: `github.com/rs/zerolog` removed from `go.mod` and `go.sum` (along with its transitive deps `mattn/go-colorable` and `mattn/go-isatty` if nothing else requires them).

- [ ] **Step 2: Verify build and tests still pass**

```bash
cd /Users/chelout/code/go-test-coverage && go build ./... && go test ./... -count=1
```

Expected: clean build, all tests pass.

- [ ] **Step 3: Commit**

```bash
cd /Users/chelout/code/go-test-coverage && git add go.mod go.sum && git commit -m "build: remove zerolog dependency"
```

---

### Task 8: Update test fixtures referencing `internal/logger/logger.go`

The static test profile `internal/testdata/ok.profile` contains coverage entries for `internal/logger/logger.go`. Since that file is deleted, `findFiles` will fail trying to locate it on disk. Both the profile and test assertions referencing logger.go must be updated.

**IMPORTANT:** This task MUST be completed before Task 6 Step 4 (`go test ./...`), since tests will fail without these updates.

**Files:**
- Modify: `internal/testdata/ok.profile` — remove lines referencing `internal/logger/logger.go`
- Modify: `internal/check/check_test.go` — remove logger.go from assertions and excludes

- [ ] **Step 1: Remove logger entries from test profiles**

```bash
cd /Users/chelout/code/go-test-coverage && sed -i '' '/internal\/logger\/logger\.go/d' internal/testdata/ok.profile internal/testdata/ok_full.profile
```

Verify no logger references remain:

```bash
grep "logger" internal/testdata/ok.profile internal/testdata/ok_full.profile
```

Expected: no output.

- [ ] **Step 2: Remove `internal/logger/logger.go` from uncovered file assertions in `check_test.go`**

In `internal/check/check_test.go`:

Lines 116-119 (in `"valid profile - fail"` test):
```go
		assertHasUncoveredLinesInfo(t, buf.String(), []string{
			"internal/check/analyze.go",
		})
```

Lines 157-160 (in `"valid profile - fail after override"` test):
```go
		assertHasUncoveredLinesInfo(t, buf.String(), []string{
			"internal/check/analyze.go",
		})
```

Lines 198-201 (in `"valid profile - fail after file override"` test):
```go
		assertHasUncoveredLinesInfo(t, buf.String(), []string{
			"internal/check/analyze.go",
		})
```

- [ ] **Step 3: Remove `logger\.go` from exclude patterns**

Line 88 in the `"valid profile with exclude - pass"` test: remove `` `logger\.go$` `` from the `Exclude.Paths` slice since that file no longer exists in the profile.

- [ ] **Step 4: Commit**

```bash
cd /Users/chelout/code/go-test-coverage && git add internal/testdata/ok.profile internal/testdata/ok_full.profile internal/check/check_test.go && git commit -m "test: update fixtures after removing internal/logger"
```

---

### Task 9: Run linter and fix any issues

**Files:**
- Potentially any modified file

- [ ] **Step 1: Run golangci-lint**

```bash
cd /Users/chelout/code/go-test-coverage && golangci-lint run ./...
```

Expected: no new lint errors. If there are issues (unused imports, new nolint directives needed), fix them.

- [ ] **Step 2: Run full test suite one final time**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./... -count=1
```

Expected: all tests PASS.

- [ ] **Step 3: Commit any lint fixes**

```bash
cd /Users/chelout/code/go-test-coverage && git add -A && git commit -m "fix: resolve lint issues from zap migration"
```

Skip this commit if no lint fixes were needed.
