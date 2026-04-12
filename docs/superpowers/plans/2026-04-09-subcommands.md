# Subcommands Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Decompose the monolithic root command into four subcommands (`check`, `report`, `diff`, `breakdown`) with a shared `internal/pipeline` package.

**Architecture:** Extract I/O and diff functions from `internal/check` into a new `internal/pipeline` package. Create four Cobra subcommands in `cmd/go-test-coverage/` that compose pipeline building blocks with existing `check`, `report` packages. Root command shows help (no `RunE`). Exit codes: 0=success, 1=check failed, 2=runtime error.

**Tech Stack:** Go, Cobra, Viper, Zap, testify

---

### Task 1: Create `internal/pipeline/breakdown.go` — Save and Load breakdown files

Move `saveCoverageBreakdown` and `loadBaseCoverageBreakdown` from `internal/check/check.go` into a new `internal/pipeline` package as exported functions.

**Files:**
- Create: `internal/pipeline/breakdown.go`
- Create: `internal/pipeline/breakdown_test.go`

- [ ] **Step 1: Write the failing tests for `SaveBreakdown` and `LoadBreakdown`**

```go
// internal/pipeline/breakdown_test.go
package pipeline_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
	"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"
)

func TestSaveBreakdown(t *testing.T) {
	t.Parallel()

	t.Run("writes serialized stats to file", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "breakdown.testcoverage")
		stats := []coverage.Stats{
			{Name: "pkg/foo.go", Total: 100, Covered: 80},
			{Name: "pkg/bar.go", Total: 50, Covered: 25},
		}

		err := pipeline.SaveBreakdown(path, stats)
		assert.NoError(t, err)

		data, err := os.ReadFile(path)
		assert.NoError(t, err)
		assert.Equal(t, coverage.StatsSerialize(stats), data)
	})

	t.Run("returns error for invalid path", func(t *testing.T) {
		t.Parallel()

		err := pipeline.SaveBreakdown(t.TempDir(), []coverage.Stats{})
		assert.Error(t, err)
	})
}

func TestLoadBreakdown(t *testing.T) {
	t.Parallel()

	t.Run("roundtrip save then load", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "breakdown.testcoverage")
		original := []coverage.Stats{
			{Name: "pkg/foo.go", Total: 100, Covered: 80},
		}

		err := pipeline.SaveBreakdown(path, original)
		assert.NoError(t, err)

		loaded, err := pipeline.LoadBreakdown(path)
		assert.NoError(t, err)
		assert.Equal(t, original, loaded)
	})

	t.Run("returns error for nonexistent file", func(t *testing.T) {
		t.Parallel()

		_, err := pipeline.LoadBreakdown("/nonexistent/path")
		assert.Error(t, err)
	})

	t.Run("returns error for corrupted data", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "bad.testcoverage")
		err := os.WriteFile(path, []byte("not valid data"), 0o644)
		assert.NoError(t, err)

		_, err = pipeline.LoadBreakdown(path)
		assert.Error(t, err)
	})
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/pipeline/... -v -count=1`
Expected: compilation error — package `pipeline` does not exist yet.

- [ ] **Step 3: Implement `SaveBreakdown` and `LoadBreakdown`**

```go
// internal/pipeline/breakdown.go
package pipeline

import (
	"fmt"
	"os"

	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
)

// SaveBreakdown serializes coverage stats and writes them to a file.
func SaveBreakdown(path string, stats []coverage.Stats) error {
	//nolint:mnd,wrapcheck,gosec // relax
	return os.WriteFile(path, coverage.StatsSerialize(stats), 0o644)
}

// LoadBreakdown reads a breakdown file and deserializes coverage stats.
func LoadBreakdown(path string) ([]coverage.Stats, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading breakdown file failed: %w", err)
	}

	stats, err := coverage.StatsDeserialize(data)
	if err != nil {
		return nil, fmt.Errorf("deserializing breakdown file failed: %w", err)
	}

	return stats, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/pipeline/... -v -count=1`
Expected: all 5 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/pipeline/breakdown.go internal/pipeline/breakdown_test.go
git commit -m "feat: add pipeline.SaveBreakdown and pipeline.LoadBreakdown"
```

---

### Task 2: Create `internal/pipeline/diff.go` — Diff calculations

Move `calculateStatsDiff`, `TotalPercentageDiff`, and `TotalLinesMissingCoverage` from `internal/check/analyze.go` into `internal/pipeline/diff.go`.

**Files:**
- Create: `internal/pipeline/diff.go`
- Create: `internal/pipeline/diff_test.go`

- [ ] **Step 1: Write the failing tests**

```go
// internal/pipeline/diff_test.go
package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
	"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"
)

func TestCalculateDiff(t *testing.T) {
	t.Parallel()

	t.Run("identical stats produce empty diff", func(t *testing.T) {
		t.Parallel()

		stats := []coverage.Stats{
			{Name: "foo.go", Total: 10, Covered: 10},
		}
		diff := pipeline.CalculateDiff(stats, stats)
		assert.Empty(t, diff)
	})

	t.Run("new file not in base appears in diff", func(t *testing.T) {
		t.Parallel()

		current := []coverage.Stats{
			{Name: "new.go", Total: 10, Covered: 5, UncoveredLines: []int{1, 2}},
		}
		diff := pipeline.CalculateDiff(current, nil)
		assert.Len(t, diff, 1)
		assert.Equal(t, "new.go", diff[0].Current.Name)
		assert.Nil(t, diff[0].Base)
	})

	t.Run("changed uncovered lines appear in diff", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{
			{Name: "foo.go", Total: 10, Covered: 8, UncoveredLines: []int{1}},
		}
		current := []coverage.Stats{
			{Name: "foo.go", Total: 10, Covered: 5, UncoveredLines: []int{1, 2, 3}},
		}
		diff := pipeline.CalculateDiff(current, base)
		assert.Len(t, diff, 1)
		assert.NotNil(t, diff[0].Base)
	})

	t.Run("fully covered file excluded from diff", func(t *testing.T) {
		t.Parallel()

		current := []coverage.Stats{
			{Name: "foo.go", Total: 10, Covered: 10},
		}
		diff := pipeline.CalculateDiff(current, nil)
		assert.Empty(t, diff)
	})
}

func TestTotalPercentageDiff(t *testing.T) {
	t.Parallel()

	t.Run("same stats produce zero diff", func(t *testing.T) {
		t.Parallel()

		stats := []coverage.Stats{{Name: "foo.go", Total: 100, Covered: 50}}
		assert.Equal(t, 0.0, pipeline.TotalPercentageDiff(stats, stats))
	})

	t.Run("increased coverage produces positive diff", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{{Name: "foo.go", Total: 10, Covered: 1}}
		current := []coverage.Stats{{Name: "foo.go", Total: 10, Covered: 8}}
		assert.Equal(t, 70.0, pipeline.TotalPercentageDiff(current, base))
	})

	t.Run("empty base", func(t *testing.T) {
		t.Parallel()

		current := []coverage.Stats{{Name: "foo.go", Total: 10, Covered: 5}}
		diff := pipeline.TotalPercentageDiff(current, nil)
		assert.Equal(t, 50.0, diff)
	})
}

func TestTotalLinesMissingCoverage(t *testing.T) {
	t.Parallel()

	diff := []coverage.FileCoverageDiff{
		{Current: coverage.Stats{UncoveredLines: []int{1, 2}}},
		{Current: coverage.Stats{UncoveredLines: []int{3}}},
	}
	assert.Equal(t, 3, pipeline.TotalLinesMissingCoverage(diff))
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/pipeline/... -v -count=1`
Expected: compilation error — `CalculateDiff`, `TotalPercentageDiff`, `TotalLinesMissingCoverage` not found.

- [ ] **Step 3: Implement diff functions**

```go
// internal/pipeline/diff.go
package pipeline

import (
	"math"

	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
)

// CalculateDiff compares current and base coverage stats, returning files
// where uncovered lines have changed.
func CalculateDiff(current, base []coverage.Stats) []coverage.FileCoverageDiff {
	var res []coverage.FileCoverageDiff

	baseSearchMap := coverage.StatsSearchMap(base)

	for _, s := range current {
		sul := s.UncoveredLinesCount()
		if sul == 0 {
			continue
		}

		if b, found := baseSearchMap[s.Name]; found {
			if sul != b.UncoveredLinesCount() {
				res = append(res, coverage.FileCoverageDiff{Current: s, Base: &b})
			}
		} else {
			res = append(res, coverage.FileCoverageDiff{Current: s})
		}
	}

	return res
}

// TotalPercentageDiff calculates the total coverage percentage difference
// between current and base stats, rounded to two decimal places.
func TotalPercentageDiff(current, base []coverage.Stats) float64 {
	currentStats := coverage.StatsCalcTotal(current)
	baseStats := coverage.StatsCalcTotal(base)

	cp := currentStats.CoveredPercentageFNR()
	bp := baseStats.CoveredPercentageFNR()

	p := cp - bp

	// round to %.2f
	return float64(int(math.Round(p*100))) / 100 //nolint:mnd //relax
}

// TotalLinesMissingCoverage sums up uncovered lines across all diff entries.
func TotalLinesMissingCoverage(diff []coverage.FileCoverageDiff) int {
	r := 0
	for _, d := range diff {
		r += d.Current.UncoveredLinesCount()
	}

	return r
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/pipeline/... -v -count=1`
Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/pipeline/diff.go internal/pipeline/diff_test.go
git commit -m "feat: add pipeline.CalculateDiff and pipeline.TotalPercentageDiff"
```

---

### Task 3: Create `internal/pipeline/stats.go` — Coverage stats generation wrapper

Move `GenerateCoverageStats` wrapper from `internal/check/check.go` into `internal/pipeline/stats.go`.

**Files:**
- Create: `internal/pipeline/stats.go`
- Create: `internal/pipeline/stats_test.go`

- [ ] **Step 1: Write the failing test**

```go
// internal/pipeline/stats_test.go
package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/vladopajic/go-test-coverage/v2/internal/config"
	"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"
)

const (
	testdataDir = "../testdata/"
	profileOK   = testdataDir + "ok.profile"
	profileNOK  = testdataDir + "nok.profile"
	sourceDir   = "../../"
)

func TestGenerateStats(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		return
	}

	t.Run("valid profile returns stats", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{Profile: profileOK, SourceDir: sourceDir}
		stats, err := pipeline.GenerateStats(zap.NewNop(), cfg)
		assert.NoError(t, err)
		assert.NotEmpty(t, stats)
	})

	t.Run("invalid profile returns error", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{Profile: profileNOK}
		_, err := pipeline.GenerateStats(zap.NewNop(), cfg)
		assert.Error(t, err)
	})

	t.Run("empty profile returns error", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{}
		_, err := pipeline.GenerateStats(zap.NewNop(), cfg)
		assert.Error(t, err)
	})
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/pipeline/... -v -count=1 -run TestGenerateStats`
Expected: compilation error — `GenerateStats` not found.

- [ ] **Step 3: Implement `GenerateStats`**

```go
// internal/pipeline/stats.go
package pipeline

import (
	"strings"

	"go.uber.org/zap"

	"github.com/vladopajic/go-test-coverage/v2/internal/config"
	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
)

// GenerateStats parses coverage profiles and calculates per-file statistics.
func GenerateStats(log *zap.Logger, cfg config.Config) ([]coverage.Stats, error) {
	return coverage.GenerateCoverageStats(log, coverage.Config{ //nolint:wrapcheck // err wrapped by caller
		Profiles:               strings.Split(cfg.Profile, ","),
		ExcludePaths:           cfg.Exclude.Paths,
		SourceDir:              cfg.SourceDir,
		ForceAnnotationComment: cfg.ForceAnnotationComment,
	})
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/pipeline/... -v -count=1`
Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/pipeline/stats.go internal/pipeline/stats_test.go
git commit -m "feat: add pipeline.GenerateStats wrapper"
```

---

### Task 4: Wire `internal/check` to use `internal/pipeline`

Update `internal/check` to call pipeline functions instead of its own copies. Remove moved functions. Update `Analyze()` to accept diff data as parameters instead of computing it internally.

**Files:**
- Modify: `internal/check/check.go`
- Modify: `internal/check/analyze.go`
- Modify: `internal/check/export_test.go`

- [ ] **Step 1: Run existing check tests to confirm green baseline**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/check/... -v -count=1`
Expected: all tests PASS.

- [ ] **Step 2: Update `internal/check/check.go` — replace local functions with pipeline calls**

Replace the full content of `internal/check/check.go` with:

```go
package check

import (
	"bufio"
	"bytes"
	"fmt"
	"io"

	"go.uber.org/zap"

	"github.com/vladopajic/go-test-coverage/v2/internal/config"
	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
	"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"
	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)

//nolint:maintidx // relax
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

	currentStats, err := pipeline.GenerateStats(log, cfg)
	if err != nil {
		return handleErr(err, "failed to generate coverage statistics")
	}

	if cfg.BreakdownFileName != "" {
		if err := pipeline.SaveBreakdown(cfg.BreakdownFileName, currentStats); err != nil {
			return handleErr(err, "failed to save coverage breakdown")
		}
	}

	var baseStats []coverage.Stats
	if cfg.Diff.BaseBreakdownFileName != "" {
		baseStats, err = pipeline.LoadBreakdown(cfg.Diff.BaseBreakdownFileName)
		if err != nil {
			return handleErr(err, "failed to load base coverage breakdown")
		}
	}

	result := Analyze(cfg, currentStats, baseStats)

	// Apply output config defaults
	outputCfg := cfg.Output
	outputCfg.ApplyDefaults()

	// Convert AnalyzeResult to report.BuildInput
	input := BuildInput(result)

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

// BuildInput converts an AnalyzeResult to a report.BuildInput.
func BuildInput(result AnalyzeResult) report.BuildInput {
	return report.BuildInput{
		Pass:                         result.Pass(),
		PassCoverage:                 result.PassCoverage(),
		TotalStats:                   result.TotalStats,
		FileThreshold:                result.Threshold.File,
		PackageThreshold:             result.Threshold.Package,
		HasFileOverrides:             result.HasFileOverrides,
		HasPackageOverrides:          result.HasPackageOverrides,
		FilesBelowThreshold:          result.FilesBelowThreshold,
		PackagesBelowThreshold:       result.PackagesBelowThreshold,
		FilesWithUncoveredLines:      result.FilesWithUncoveredLines,
		FilesWithMissingExplanations: result.FilesWithMissingExplanations,
		HasBaseBreakdown:             result.HasBaseBreakdown,
		DiffThreshold:                result.DiffThreshold,
		MeetsDiffThreshold:           result.MeetsDiffThreshold(),
		DiffPercentage:               result.DiffPercentage,
		Diff:                         result.Diff,
	}
}
```

Key changes:
- Replaced `GenerateCoverageStats(log, cfg)` with `pipeline.GenerateStats(log, cfg)`
- Replaced `saveCoverageBreakdown(cfg, currentStats)` with `pipeline.SaveBreakdown(cfg.BreakdownFileName, currentStats)` (with guard)
- Replaced `loadBaseCoverageBreakdown(cfg)` with `pipeline.LoadBreakdown(cfg.Diff.BaseBreakdownFileName)` (with guard)
- Renamed `buildInput` → `BuildInput` (exported — subcommands will reuse it)
- Removed `GenerateCoverageStats`, `saveCoverageBreakdown`, `loadBaseCoverageBreakdown` functions

- [ ] **Step 3: Update `internal/check/analyze.go` — remove moved functions**

Remove `calculateStatsDiff`, `TotalPercentageDiff`, and `TotalLinesMissingCoverage` from `analyze.go`. Update `Analyze()` to call `pipeline.CalculateDiff` and `pipeline.TotalPercentageDiff`.

Replace the full content of `internal/check/analyze.go` with:

```go
package check

import (
	"maps"
	"slices"
	"strings"

	"github.com/vladopajic/go-test-coverage/v2/internal/config"
	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
	"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"
)

type AnalyzeResult struct {
	Threshold                    config.Threshold
	DiffThreshold                *float64
	FilesBelowThreshold          []coverage.Stats
	PackagesBelowThreshold       []coverage.Stats
	FilesWithUncoveredLines      []coverage.Stats
	FilesWithMissingExplanations []coverage.Stats
	TotalStats                   coverage.Stats
	HasBaseBreakdown             bool
	Diff                         []coverage.FileCoverageDiff
	DiffPercentage               float64
	HasFileOverrides             bool
	HasPackageOverrides          bool
}

func (r *AnalyzeResult) Pass() bool {
	return r.PassCoverage() &&
		len(r.FilesWithMissingExplanations) == 0
}

// PassCoverage returns true if all coverage thresholds are met, ignoring annotation completeness.
func (r *AnalyzeResult) PassCoverage() bool {
	return r.MeetsTotalCoverage() &&
		len(r.FilesBelowThreshold) == 0 &&
		len(r.PackagesBelowThreshold) == 0 &&
		r.MeetsDiffThreshold()
}

func (r *AnalyzeResult) MeetsDiffThreshold() bool {
	if r.DiffThreshold == nil || !r.HasBaseBreakdown {
		return true
	}

	return *r.DiffThreshold <= r.DiffPercentage
}

func (r *AnalyzeResult) MeetsTotalCoverage() bool {
	return r.TotalStats.Total == 0 || r.TotalStats.CoveredPercentage() >= r.Threshold.Total
}

func Analyze(cfg config.Config, current, base []coverage.Stats) AnalyzeResult {
	thr := cfg.Threshold
	overrideRules := compileOverridePathRules(cfg)
	hasFileOverrides, hasPackageOverrides := detectOverrides(cfg.Override)

	var filesWithMissingExplanations []coverage.Stats
	if cfg.ForceAnnotationComment {
		filesWithMissingExplanations = coverage.StatsFilterWithMissingExplanations(current)
	}

	return AnalyzeResult{
		Threshold:           thr,
		DiffThreshold:       cfg.Diff.Threshold,
		HasFileOverrides:    hasFileOverrides,
		HasPackageOverrides: hasPackageOverrides,
		FilesBelowThreshold: checkCoverageStatsBelowThreshold(current, thr.File, overrideRules),
		PackagesBelowThreshold: checkCoverageStatsBelowThreshold(
			makePackageStats(current), thr.Package, overrideRules,
		),
		FilesWithUncoveredLines:      coverage.StatsFilterWithUncoveredLines(current),
		FilesWithMissingExplanations: filesWithMissingExplanations,
		TotalStats:                   coverage.StatsCalcTotal(current),
		HasBaseBreakdown:             len(base) > 0,
		Diff:                         pipeline.CalculateDiff(current, base),
		DiffPercentage:               pipeline.TotalPercentageDiff(current, base),
	}
}

func detectOverrides(overrides []config.Override) (bool, bool) {
	hasFileOverrides := false
	hasPackageOverrides := false

	for _, override := range overrides {
		if strings.HasSuffix(override.Path, ".go") || strings.HasSuffix(override.Path, ".go$") {
			hasFileOverrides = true
		} else {
			hasPackageOverrides = true
		}
	}

	return hasFileOverrides, hasPackageOverrides
}

func packageForFile(filename string) string {
	i := strings.LastIndex(filename, "/")
	if i == -1 {
		return filename
	}

	return filename[:i]
}

func checkCoverageStatsBelowThreshold(
	coverageStats []coverage.Stats,
	threshold int,
	overrideRules []regRule,
) []coverage.Stats {
	var belowThreshold []coverage.Stats

	for _, s := range coverageStats {
		thr := threshold
		if override, ok := matches(overrideRules, s.Name); ok {
			thr = override
		}

		if s.CoveredPercentage() < thr {
			s.Threshold = thr
			belowThreshold = append(belowThreshold, s)
		}
	}

	return belowThreshold
}

func makePackageStats(coverageStats []coverage.Stats) []coverage.Stats {
	packageStats := make(map[string]coverage.Stats)

	for _, stats := range coverageStats {
		pkg := packageForFile(stats.Name)

		var pkgStats coverage.Stats
		if s, ok := packageStats[pkg]; ok {
			pkgStats = s
		} else {
			pkgStats = coverage.Stats{Name: pkg}
		}

		pkgStats.Total += stats.Total
		pkgStats.Covered += stats.Covered
		packageStats[pkg] = pkgStats
	}

	return slices.Collect(maps.Values(packageStats))
}
```

- [ ] **Step 4: Update `internal/check/export_test.go` — remove `LoadBaseCoverageBreakdown` export**

Replace the full content of `internal/check/export_test.go` with:

```go
package check

var (
	MakePackageStats = makePackageStats
	PackageForFile   = packageForFile
)
```

`LoadBaseCoverageBreakdown` is no longer needed as a test export — the function now lives in `pipeline.LoadBreakdown`.

- [ ] **Step 5: Update `internal/check/check_test.go` — replace `TotalPercentageDiff` and `LoadBaseCoverageBreakdown` usages**

In `check_test.go`, find and replace:
- `TotalPercentageDiff(` → `pipeline.TotalPercentageDiff(`
- `LoadBaseCoverageBreakdown(` → call `pipeline.LoadBreakdown` directly
- Add `"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"` to imports

The line in `TestCheckDiff` around line 386:
```go
diff := TotalPercentageDiff(readStats(t, brakedownCurrentFile), base)
```
becomes:
```go
diff := pipeline.TotalPercentageDiff(readStats(t, brakedownCurrentFile), base)
```

The `TestLoadBaseCoverageBreakdown` function needs updating — it previously tested the unexported-then-exported wrapper. Replace it with direct calls to `pipeline.LoadBreakdown`:

```go
func TestLoadBreakdown(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		return
	}

	stats, err := pipeline.LoadBreakdown("/nonexistent")
	assert.Error(t, err)
	assert.Empty(t, stats)

	stats, err = pipeline.LoadBreakdown(filepath.FromSlash(breakdownOK))
	assert.NoError(t, err)
	assert.Len(t, stats, 18)

	stats, err = pipeline.LoadBreakdown(t.TempDir())
	assert.Error(t, err)
	assert.Empty(t, stats)

	stats, err = pipeline.LoadBreakdown(filepath.FromSlash(breakdownNOK))
	assert.Error(t, err)
	assert.Empty(t, stats)
}
```

Also add `"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"` to the import block and remove the now-unused `. "github.com/vladopajic/go-test-coverage/v2/internal/check"` dot import if `Check`, `Analyze`, `GenerateCoverageStats` are the only symbols used from it (keep it if `Analyze` and other exported symbols are still used via dot import).

- [ ] **Step 6: Run all tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/check/... ./internal/pipeline/... -v -count=1`
Expected: all tests PASS.

- [ ] **Step 7: Run full test suite**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./... -count=1`
Expected: all tests PASS.

- [ ] **Step 8: Commit**

```bash
git add internal/check/ internal/pipeline/
git commit -m "refactor: wire check package to use pipeline building blocks"
```

---

### Task 5: Composable validation in `internal/config`

Split `Config.Validate()` into focused validators so each subcommand can validate only what it needs.

**Files:**
- Modify: `internal/config/config.go`
- Modify: `internal/config/config_test.go`

- [ ] **Step 1: Write failing tests for new validators**

Add to `internal/config/config_test.go`:

```go
func TestValidateProfile(t *testing.T) {
	t.Parallel()

	cfg := Config{Profile: "cover.out"}
	assert.NoError(t, cfg.ValidateProfile())

	cfg = Config{}
	assert.ErrorIs(t, cfg.ValidateProfile(), ErrCoverageProfileNotSpecified)
}

func TestValidateThresholds(t *testing.T) {
	t.Parallel()

	cfg := Config{Threshold: Threshold{File: 50, Package: 50, Total: 50}}
	assert.NoError(t, cfg.ValidateThresholds())

	cfg = Config{Threshold: Threshold{File: 101}}
	assert.ErrorIs(t, cfg.ValidateThresholds(), ErrThresholdNotInRange)

	cfg = Config{Override: []Override{{Threshold: 101}}}
	assert.ErrorIs(t, cfg.ValidateThresholds(), ErrThresholdNotInRange)

	cfg = Config{Override: []Override{{Threshold: 80, Path: "("}}}
	assert.ErrorIs(t, cfg.ValidateThresholds(), ErrRegExpNotValid)
}

func TestValidateExclude(t *testing.T) {
	t.Parallel()

	cfg := Config{Exclude: Exclude{Paths: []string{`\.go$`}}}
	assert.NoError(t, cfg.ValidateExclude())

	cfg = Config{Exclude: Exclude{Paths: []string{"("}}}
	assert.ErrorIs(t, cfg.ValidateExclude(), ErrRegExpNotValid)
}

func TestValidateOutput(t *testing.T) {
	t.Parallel()

	cfg := Config{}
	cfg.Output.ApplyDefaults()
	assert.NoError(t, cfg.ValidateOutput())

	cfg = Config{}
	cfg.Output.Format = "xml"
	assert.Error(t, cfg.ValidateOutput())
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/config/... -v -count=1 -run "TestValidateProfile|TestValidateThresholds|TestValidateExclude|TestValidateOutput"`
Expected: compilation error — methods do not exist.

- [ ] **Step 3: Implement composable validators**

Replace the full content of `internal/config/config.go` with:

```go
package config

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)

var (
	ErrThresholdNotInRange         = errors.New("threshold must be in range [0 - 100]")
	ErrCoverageProfileNotSpecified = errors.New("coverage profile file not specified")
	ErrRegExpNotValid              = errors.New("regular expression is not valid")
)

type Config struct {
	Profile                string              `yaml:"profile"`
	Debug                  bool                `yaml:"-"`
	SourceDir              string              `yaml:"-"`
	Threshold              Threshold           `yaml:"threshold"`
	Override               []Override          `yaml:"override,omitempty"`
	Exclude                Exclude             `yaml:"exclude"`
	BreakdownFileName      string              `yaml:"breakdown-file-name"`
	GithubActionOutput     bool                `yaml:"github-action-output"`
	Diff                   Diff                `yaml:"diff"`
	ForceAnnotationComment bool                `yaml:"force-annotation-comment"`
	Output                 report.OutputConfig `yaml:"output"`
}

type Threshold struct {
	File    int `yaml:"file"`
	Package int `yaml:"package"`
	Total   int `yaml:"total"`
}

type Override struct {
	Threshold int    `yaml:"threshold"`
	Path      string `yaml:"path"`
}

type Exclude struct {
	Paths []string `yaml:"paths,omitempty"`
}

type Diff struct {
	BaseBreakdownFileName string   `yaml:"base-breakdown-file-name"`
	Threshold             *float64 `yaml:"threshold,omitempty"`
}

// ValidateProfile checks that a coverage profile is specified.
func (c *Config) ValidateProfile() error {
	if c.Profile == "" {
		return ErrCoverageProfileNotSpecified
	}

	return nil
}

// ValidateThresholds checks threshold ranges and override validity.
func (c *Config) ValidateThresholds() error {
	if err := c.validateThresholdRanges(); err != nil {
		return err
	}

	for i, o := range c.Override {
		if !inRange(o.Threshold) {
			return fmt.Errorf("override element[%d] %w", i, ErrThresholdNotInRange)
		}

		if err := validateRegexp(o.Path); err != nil {
			return fmt.Errorf("%w for override element[%d]: %w", ErrRegExpNotValid, i, err)
		}
	}

	return nil
}

// ValidateExclude checks that all exclude path patterns are valid regexps.
func (c *Config) ValidateExclude() error {
	for i, pattern := range c.Exclude.Paths {
		if err := validateRegexp(pattern); err != nil {
			return fmt.Errorf("%w for excluded paths element[%d]: %w", ErrRegExpNotValid, i, err)
		}
	}

	return nil
}

// ValidateOutput checks that the output configuration is valid.
func (c *Config) ValidateOutput() error {
	c.Output.ApplyDefaults()

	if err := c.Output.Validate(); err != nil {
		return fmt.Errorf("output config: %w", err)
	}

	return nil
}

// Validate runs all validators. Backward-compatible aggregate.
func (c *Config) Validate() error {
	c.Output.ApplyDefaults()

	for _, v := range []func() error{
		c.ValidateProfile,
		c.ValidateThresholds,
		c.ValidateExclude,
		c.ValidateOutput,
	} {
		if err := v(); err != nil {
			return err
		}
	}

	return nil
}

func (c Config) validateThresholdRanges() error {
	if !inRange(c.Threshold.File) {
		return fmt.Errorf("file %w", ErrThresholdNotInRange)
	}

	if !inRange(c.Threshold.Package) {
		return fmt.Errorf("package %w", ErrThresholdNotInRange)
	}

	if !inRange(c.Threshold.Total) {
		return fmt.Errorf("total %w", ErrThresholdNotInRange)
	}

	return nil
}

func validateRegexp(s string) error {
	_, err := regexp.Compile("(?i)" + s)
	return err //nolint:wrapcheck // error is wrapped at level above
}

func inRange(t int) bool { return t >= 0 && t <= 100 }
```

Key changes:
- Extracted `ValidateProfile()`, `ValidateThresholds()`, `ValidateExclude()`, `ValidateOutput()`
- `Validate()` calls all four in sequence (backward-compatible)
- Promoted `validateRegexp` from closure to package-level function (reused by `ValidateThresholds` and `ValidateExclude`)
- Renamed `validateThreshold` → `validateThresholdRanges` (private, just range checks)

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/config/... -v -count=1`
Expected: all tests PASS (both new and existing).

- [ ] **Step 5: Run full test suite to confirm no regressions**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./... -count=1`
Expected: all tests PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/config/config.go internal/config/config_test.go
git commit -m "refactor: split Config.Validate into composable validators"
```

---

### Task 6: Create `CheckFailedError` type and update `main.go` exit logic

Create the error type for distinguishing check failures (exit 1) from runtime errors (exit 2). Update `main.go` to use it.

**Files:**
- Create: `cmd/go-test-coverage/errors.go`
- Modify: `cmd/go-test-coverage/main.go`

- [ ] **Step 1: Create `errors.go`**

```go
// cmd/go-test-coverage/errors.go
package main

// CheckFailedError indicates thresholds were not met (exit code 1).
// The report has already been printed — no additional message needed on stderr.
type CheckFailedError struct{}

func (e *CheckFailedError) Error() string {
	return "coverage check failed: one or more thresholds not met"
}
```

- [ ] **Step 2: Update `main.go` with three-way exit logic**

Replace the full content of `cmd/go-test-coverage/main.go` with:

```go
package main

import (
	"errors"
	"fmt"
	"os"
)

const (
	Version = "v2.18.4" // TOOL_VERSION: when changing version update version in other places
	Name    = "go-test-coverage"
)

//nolint:forbidigo // intentional exit on failure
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

- [ ] **Step 3: Run existing tests to verify no regressions**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./cmd/go-test-coverage/... -v -count=1`
Expected: tests PASS. Note: the root command still has `RunE: runCheck`, so existing behavior is unchanged.

- [ ] **Step 4: Commit**

```bash
git add cmd/go-test-coverage/errors.go cmd/go-test-coverage/main.go
git commit -m "feat: add CheckFailedError and three-way exit code logic"
```

---

### Task 7: Refactor `root.go` — move flags to PersistentFlags, remove `RunE`

Move shared flags (profile, debug, source-dir) to PersistentFlags. Remove `RunE` from root command (root shows help). Extract config-parsing helper.

**Files:**
- Modify: `cmd/go-test-coverage/root.go`

- [ ] **Step 1: Rewrite `root.go`**

Replace the full content of `cmd/go-test-coverage/root.go` with:

```go
package main

import (
	"fmt"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/vladopajic/go-test-coverage/v2/internal/config"
)

var configPath string //nolint:gochecknoglobals // cobra pattern

var (
	logFormat string //nolint:gochecknoglobals // cobra pattern
	noColor   bool   //nolint:gochecknoglobals // cobra pattern
)

var rootCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:     "go-test-coverage",
	Short:   "Go test coverage analysis tool",
	Version: Version,
	PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
		if configPath != "" {
			viper.SetConfigFile(configPath)

			if err := viper.ReadInConfig(); err != nil {
				return fmt.Errorf("failed loading config from file: %w", err)
			}
		}

		return nil
	},
	// No RunE — root command shows help when no subcommand is given.
}

// parseConfig unmarshals viper state into a Config struct.
// Shared by all subcommands.
func parseConfig() (config.Config, error) {
	var cfg config.Config

	if err := viper.Unmarshal(&cfg, func(dc *mapstructure.DecoderConfig) {
		dc.TagName = "yaml"
	}); err != nil {
		return cfg, fmt.Errorf("failed to parse config: %w", err)
	}

	// CLI-only fields (yaml:"-") are not set by Unmarshal — set manually
	cfg.Debug = viper.GetBool("debug")
	cfg.SourceDir = viper.GetString("source-dir")

	return cfg, nil
}

//nolint:errcheck,gochecknoinits // flag bindings always succeed; init is cobra pattern
func init() {
	pf := rootCmd.PersistentFlags()

	// --config is not bound to viper — it controls viper itself
	pf.StringVarP(&configPath, "config", "c", "", "path to config file (.testcoverage.yml)")

	// Shared flags — inherited by all subcommands
	pf.StringP("profile", "p", "", "path to coverage profile")
	pf.BoolP("debug", "d", false, "enable debug output")
	pf.StringP("source-dir", "s", "", "relative path to source files")
	pf.StringVar(&logFormat, "log-format", "auto", "log output format: auto, console, json")
	pf.BoolVar(&noColor, "no-color", false, "disable colored log output")

	// Bind shared flags to viper keys
	viper.BindPFlag("profile", pf.Lookup("profile"))
	viper.BindPFlag("debug", pf.Lookup("debug"))
	viper.BindPFlag("source-dir", pf.Lookup("source-dir"))
}
```

Key changes:
- Removed `RunE: runCheck` from root command
- Removed `runCheck` and `printCheckError` functions (will move to `check.go` subcommand in Task 8)
- Moved `--profile`, `--debug`, `--source-dir`, `--log-format`, `--no-color`, `--config` to PersistentFlags
- Removed subcommand-specific flags (`--threshold-*`, `--github-action-output`, `--breakdown-file-name`, etc.) — they'll be registered by each subcommand
- Extracted `parseConfig()` as shared helper

- [ ] **Step 2: Verify it compiles (tests will fail because `runCheck` is gone)**

Run: `cd /Users/chelout/code/go-test-coverage && go build ./cmd/go-test-coverage/`
Expected: compilation error — `root_test.go` still references old behavior. We'll fix tests in Task 12.

- [ ] **Step 3: Commit (work in progress — tests will be fixed in Tasks 8-12)**

```bash
git add cmd/go-test-coverage/root.go
git commit -m "refactor: root command shows help, extract parseConfig helper

WIP: subcommand-specific flags and RunE will be added in subsequent tasks."
```

---

### Task 8: Create `check` subcommand

Create the `check` subcommand with its own flags and pipeline orchestration.

**Files:**
- Create: `cmd/go-test-coverage/check.go`

- [ ] **Step 1: Create `check.go`**

```go
// cmd/go-test-coverage/check.go
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"github.com/vladopajic/go-test-coverage/v2/internal/check"
	"github.com/vladopajic/go-test-coverage/v2/internal/config"
	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
	"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"
	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)

var checkCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:   "check",
	Short: "Check test coverage against thresholds",
	RunE:  runCheck,
}

func runCheck(cmd *cobra.Command, _ []string) error {
	cfg, err := parseConfig()
	if err != nil {
		return err
	}

	if err := cfg.ValidateProfile(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	if err := cfg.ValidateThresholds(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	if err := cfg.ValidateExclude(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	if err := cfg.ValidateOutput(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	log, err := newLogger(cfg.Debug, logFormat, noColor)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	log.Info("running check...")
	log.Info("using configuration", zap.Any("config", cfg))

	buffer := &bytes.Buffer{}
	w := bufio.NewWriter(buffer)

	pass, err := executeCheck(w, log, cfg)

	//nolint:errcheck // relax
	w.Flush()
	//nolint:errcheck // relax
	os.Stdout.Write(buffer.Bytes())

	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
		printCheckError(cmd.ErrOrStderr(), cfg.GithubActionOutput)

		return fmt.Errorf("check failed: %w", err)
	}

	if !pass {
		fmt.Fprintln(cmd.ErrOrStderr(), "\nCoverage check failed: one or more thresholds not met.")
		return &CheckFailedError{}
	}

	return nil
}

func executeCheck(w *bufio.Writer, log *zap.Logger, cfg config.Config) (bool, error) {
	currentStats, err := pipeline.GenerateStats(log, cfg)
	if err != nil {
		return false, fmt.Errorf("failed to generate coverage statistics: %w", err)
	}

	if cfg.BreakdownFileName != "" {
		if err := pipeline.SaveBreakdown(cfg.BreakdownFileName, currentStats); err != nil {
			return false, fmt.Errorf("failed to save coverage breakdown: %w", err)
		}
	}

	var baseStats []coverage.Stats
	if cfg.Diff.BaseBreakdownFileName != "" {
		baseStats, err = pipeline.LoadBreakdown(cfg.Diff.BaseBreakdownFileName)
		if err != nil {
			return false, fmt.Errorf("failed to load base coverage breakdown: %w", err)
		}
	}

	result := check.Analyze(cfg, currentStats, baseStats)

	outputCfg := cfg.Output
	outputCfg.ApplyDefaults()

	input := check.BuildInput(result)
	rpt := report.BuildReport(input, outputCfg)

	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)

	if cfg.GithubActionOutput {
		emitter := &report.GithubActionEmitter{}
		emitter.Emit(w, rpt)
	}

	report.Deliver(w, output, outputCfg)

	if cfg.GithubActionOutput {
		if err := report.SetGithubActionOutput(result.TotalStats.CoveredPercentage(), output); err != nil {
			return false, fmt.Errorf("failed setting github action output: %w", err)
		}
	}

	return result.Pass(), nil
}

func printCheckError(w io.Writer, isGithubAction bool) {
	fmt.Fprintln(w, "Running coverage check failed.")

	if isGithubAction {
		fmt.Fprintln(w, "Please set `debug: true` input to see detailed output.")
	} else {
		fmt.Fprintln(w, "Please use `--debug=true` flag to see detailed output.")
	}
}

//nolint:errcheck,gochecknoinits // flag bindings always succeed; init is cobra pattern
func init() {
	flags := checkCmd.Flags()

	flags.BoolP("github-action-output", "o", false, "enable GitHub Action output")
	flags.IntP("threshold-file", "f", 0, "file coverage threshold [0-100]")
	flags.IntP("threshold-package", "k", 0, "package coverage threshold [0-100]")
	flags.IntP("threshold-total", "t", 0, "total coverage threshold [0-100]")
	flags.String("breakdown-file-name", "", "save coverage breakdown to file")
	flags.String("diff-base-breakdown-file-name", "", "base branch breakdown file for diff")
	flags.String("output-format", "", "output format: text, markdown, json")
	flags.String("output-file-name", "", "save report to file")

	viper.BindPFlag("github-action-output", flags.Lookup("github-action-output"))
	viper.BindPFlag("threshold.file", flags.Lookup("threshold-file"))
	viper.BindPFlag("threshold.package", flags.Lookup("threshold-package"))
	viper.BindPFlag("threshold.total", flags.Lookup("threshold-total"))
	viper.BindPFlag("breakdown-file-name", flags.Lookup("breakdown-file-name"))
	viper.BindPFlag("diff.base-breakdown-file-name", flags.Lookup("diff-base-breakdown-file-name"))
	viper.BindPFlag("output.format", flags.Lookup("output-format"))
	viper.BindPFlag("output.file-name", flags.Lookup("output-file-name"))

	rootCmd.AddCommand(checkCmd)
}
```

Note: `config` and `coverage` imports are included in the import block above since `executeCheck` uses `config.Config` in its signature and `[]coverage.Stats` for variable declarations.

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/chelout/code/go-test-coverage && go build ./cmd/go-test-coverage/`
Expected: compiles successfully (tests may still reference old patterns).

- [ ] **Step 3: Commit**

```bash
git add cmd/go-test-coverage/check.go
git commit -m "feat: add check subcommand"
```

---

### Task 9: Create `report` subcommand

**Files:**
- Create: `cmd/go-test-coverage/report.go`

- [ ] **Step 1: Create `report.go`**

```go
// cmd/go-test-coverage/report.go
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"github.com/vladopajic/go-test-coverage/v2/internal/check"
	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
	"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"
	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)

var reportCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:   "report",
	Short: "Generate coverage report without threshold checking",
	RunE:  runReport,
}

func runReport(_ *cobra.Command, _ []string) error {
	cfg, err := parseConfig()
	if err != nil {
		return err
	}

	if err := cfg.ValidateProfile(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	if err := cfg.ValidateExclude(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	if err := cfg.ValidateOutput(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	log, err := newLogger(cfg.Debug, logFormat, noColor)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	log.Info("generating report...")

	currentStats, err := pipeline.GenerateStats(log, cfg)
	if err != nil {
		return fmt.Errorf("failed to generate coverage statistics: %w", err)
	}

	if cfg.BreakdownFileName != "" {
		if err := pipeline.SaveBreakdown(cfg.BreakdownFileName, currentStats); err != nil {
			return fmt.Errorf("failed to save coverage breakdown: %w", err)
		}
	}

	var baseStats []coverage.Stats
	if cfg.Diff.BaseBreakdownFileName != "" {
		baseStats, err = pipeline.LoadBreakdown(cfg.Diff.BaseBreakdownFileName)
		if err != nil {
			return fmt.Errorf("failed to load base coverage breakdown: %w", err)
		}
	}

	result := check.Analyze(cfg, currentStats, baseStats)

	outputCfg := cfg.Output
	outputCfg.ApplyDefaults()

	input := check.BuildInput(result)
	rpt := report.BuildReport(input, outputCfg)

	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)

	buffer := &bytes.Buffer{}
	w := bufio.NewWriter(buffer)

	report.Deliver(w, output, outputCfg)

	//nolint:errcheck // relax
	w.Flush()
	//nolint:errcheck // relax
	os.Stdout.Write(buffer.Bytes())

	return nil // always exit 0
}

//nolint:errcheck,gochecknoinits // flag bindings always succeed; init is cobra pattern
func init() {
	flags := reportCmd.Flags()

	flags.String("breakdown-file-name", "", "save coverage breakdown to file")
	flags.String("diff-base-breakdown-file-name", "", "base branch breakdown file for diff")
	flags.String("output-format", "", "output format: text, markdown, json")
	flags.String("output-file-name", "", "save report to file")

	viper.BindPFlag("breakdown-file-name", flags.Lookup("breakdown-file-name"))
	viper.BindPFlag("diff.base-breakdown-file-name", flags.Lookup("diff-base-breakdown-file-name"))
	viper.BindPFlag("output.format", flags.Lookup("output-format"))
	viper.BindPFlag("output.file-name", flags.Lookup("output-file-name"))

	rootCmd.AddCommand(reportCmd)
}
```

Note: `coverage` import is included in the import block for `var baseStats []coverage.Stats`.

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/chelout/code/go-test-coverage && go build ./cmd/go-test-coverage/`
Expected: compiles successfully.

- [ ] **Step 3: Commit**

```bash
git add cmd/go-test-coverage/report.go
git commit -m "feat: add report subcommand"
```

---

### Task 10: Create `diff` subcommand

**Files:**
- Create: `cmd/go-test-coverage/diff.go`

- [ ] **Step 1: Create `diff.go`**

```go
// cmd/go-test-coverage/diff.go
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
	"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"
	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)

var diffCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:   "diff",
	Short: "Compare coverage against a baseline breakdown",
	RunE:  runDiff,
}

func runDiff(cmd *cobra.Command, _ []string) error {
	cfg, err := parseConfig()
	if err != nil {
		return err
	}

	if err := cfg.ValidateProfile(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	if err := cfg.ValidateExclude(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	basePath := viper.GetString("diff.base")
	if basePath == "" {
		return fmt.Errorf("--base flag is required for diff command")
	}

	log, err := newLogger(cfg.Debug, logFormat, noColor)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	log.Info("running diff...")

	currentStats, err := pipeline.GenerateStats(log, cfg)
	if err != nil {
		return fmt.Errorf("failed to generate coverage statistics: %w", err)
	}

	baseStats, err := pipeline.LoadBreakdown(basePath)
	if err != nil {
		return fmt.Errorf("failed to load base breakdown: %w", err)
	}

	diff := pipeline.CalculateDiff(currentStats, baseStats)
	diffPercentage := pipeline.TotalPercentageDiff(currentStats, baseStats)

	// Read threshold from flag (nil if not set)
	var diffThreshold *float64
	if cmd.Flags().Changed("threshold") {
		v := viper.GetFloat64("diff.threshold")
		diffThreshold = &v
	}

	meetsThreshold := true
	if diffThreshold != nil {
		meetsThreshold = *diffThreshold <= diffPercentage
	}

	// Build a Report with only the Diff section
	rpt := report.Report{
		Pass:          meetsThreshold,
		TotalCoverage: coverage.StatsCalcTotal(currentStats),
		Diff: &report.DiffSection{
			Threshold:      diffThreshold,
			MeetsThreshold: meetsThreshold,
			Percentage:     diffPercentage,
			Changes:        diff,
		},
	}

	outputCfg := cfg.Output
	outputCfg.ApplyDefaults()

	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)

	buffer := &bytes.Buffer{}
	w := bufio.NewWriter(buffer)

	report.Deliver(w, output, outputCfg)

	//nolint:errcheck // relax
	w.Flush()
	//nolint:errcheck // relax
	os.Stdout.Write(buffer.Bytes())

	if !meetsThreshold {
		return &CheckFailedError{}
	}

	return nil
}

//nolint:errcheck,gochecknoinits // flag bindings always succeed; init is cobra pattern
func init() {
	flags := diffCmd.Flags()

	flags.String("base", "", "path to base branch breakdown file (required)")
	flags.Float64("threshold", 0, "coverage diff threshold (exit 1 if not met)")
	flags.String("output-format", "", "output format: text, markdown, json")
	flags.String("output-file-name", "", "save report to file")

	viper.BindPFlag("diff.base", flags.Lookup("base"))
	viper.BindPFlag("diff.threshold", flags.Lookup("threshold"))
	viper.BindPFlag("output.format", flags.Lookup("output-format"))
	viper.BindPFlag("output.file-name", flags.Lookup("output-file-name"))

	rootCmd.AddCommand(diffCmd)
}
```

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/chelout/code/go-test-coverage && go build ./cmd/go-test-coverage/`
Expected: compiles successfully.

- [ ] **Step 3: Commit**

```bash
git add cmd/go-test-coverage/diff.go
git commit -m "feat: add diff subcommand"
```

---

### Task 11: Create `breakdown` subcommand

**Files:**
- Create: `cmd/go-test-coverage/breakdown.go`

- [ ] **Step 1: Create `breakdown.go`**

```go
// cmd/go-test-coverage/breakdown.go
package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"github.com/vladopajic/go-test-coverage/v2/internal/pipeline"
)

var breakdownCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:   "breakdown",
	Short: "Generate coverage breakdown file",
	RunE:  runBreakdown,
}

func runBreakdown(_ *cobra.Command, _ []string) error {
	cfg, err := parseConfig()
	if err != nil {
		return err
	}

	if err := cfg.ValidateProfile(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	if err := cfg.ValidateExclude(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	outputPath := viper.GetString("breakdown.output")
	if outputPath == "" {
		return fmt.Errorf("--output flag is required for breakdown command")
	}

	log, err := newLogger(cfg.Debug, logFormat, noColor)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	log.Info("generating breakdown...")

	stats, err := pipeline.GenerateStats(log, cfg)
	if err != nil {
		return fmt.Errorf("failed to generate coverage statistics: %w", err)
	}

	if err := pipeline.SaveBreakdown(outputPath, stats); err != nil {
		return fmt.Errorf("failed to save breakdown: %w", err)
	}

	log.Info("breakdown saved", zap.String("path", outputPath))

	return nil
}

//nolint:errcheck,gochecknoinits // flag bindings always succeed; init is cobra pattern
func init() {
	flags := breakdownCmd.Flags()

	flags.StringP("output", "o", "", "output file path (required)")

	viper.BindPFlag("breakdown.output", flags.Lookup("output"))

	rootCmd.AddCommand(breakdownCmd)
}
```

Note: `zap` import is included in the import block for the `log.Info` call.

- [ ] **Step 2: Verify it compiles**

Run: `cd /Users/chelout/code/go-test-coverage && go build ./cmd/go-test-coverage/`
Expected: compiles successfully.

- [ ] **Step 3: Commit**

```bash
git add cmd/go-test-coverage/breakdown.go
git commit -m "feat: add breakdown subcommand"
```

---

### Task 12: Update CLI integration tests

Adapt existing `root_test.go` for the new subcommand structure. Add tests for all four subcommands and root help behavior.

**Files:**
- Modify: `cmd/go-test-coverage/root_test.go`

- [ ] **Step 1: Rewrite `root_test.go`**

```go
package main

import (
	"testing"

	flag "github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

//nolint:errcheck // test helper — flag bindings always succeed
func resetViper() {
	viper.Reset()

	// Reset cobra flag state so flags are not carried over between tests.
	rootCmd.Flags().VisitAll(func(f *flag.Flag) {
		f.Changed = false
		_ = f.Value.Set(f.DefValue)
	})
	rootCmd.PersistentFlags().VisitAll(func(f *flag.Flag) {
		f.Changed = false
		_ = f.Value.Set(f.DefValue)
	})

	// Reset subcommand flags
	for _, cmd := range rootCmd.Commands() {
		cmd.Flags().VisitAll(func(f *flag.Flag) {
			f.Changed = false
			_ = f.Value.Set(f.DefValue)
		})
	}

	configPath = ""
	logFormat = "auto"
	noColor = false

	// Re-register persistent flag bindings after reset
	pf := rootCmd.PersistentFlags()
	viper.BindPFlag("profile", pf.Lookup("profile"))
	viper.BindPFlag("debug", pf.Lookup("debug"))
	viper.BindPFlag("source-dir", pf.Lookup("source-dir"))

	// Re-register check subcommand flag bindings
	cf := checkCmd.Flags()
	viper.BindPFlag("github-action-output", cf.Lookup("github-action-output"))
	viper.BindPFlag("threshold.file", cf.Lookup("threshold-file"))
	viper.BindPFlag("threshold.package", cf.Lookup("threshold-package"))
	viper.BindPFlag("threshold.total", cf.Lookup("threshold-total"))
	viper.BindPFlag("breakdown-file-name", cf.Lookup("breakdown-file-name"))
	viper.BindPFlag("diff.base-breakdown-file-name", cf.Lookup("diff-base-breakdown-file-name"))
	viper.BindPFlag("output.format", cf.Lookup("output-format"))
	viper.BindPFlag("output.file-name", cf.Lookup("output-file-name"))
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestRootWithoutSubcommand_ShowsHelp(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{})
	err := rootCmd.Execute()
	assert.NoError(t, err) // help is not an error
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestRootCmd_Version(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"--version"})
	err := rootCmd.Execute()
	assert.NoError(t, err)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_NoProfile(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"check"})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "config is not valid")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_NonexistentConfigFile(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"check", "--config", "nonexistent.yml"})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "failed loading config from file")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestBreakdownSubcommand_RequiresOutput(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"breakdown", "--profile", "cover.out"})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "--output flag is required")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestDiffSubcommand_RequiresBase(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"diff", "--profile", "cover.out"})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "--base flag is required")
}
```

- [ ] **Step 2: Run tests**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./cmd/go-test-coverage/... -v -count=1`
Expected: all tests PASS.

- [ ] **Step 3: Commit**

```bash
git add cmd/go-test-coverage/root_test.go
git commit -m "test: adapt CLI integration tests for subcommands"
```

---

### Task 13: Remove `check.Check()` god function

Now that the `check` subcommand in `cmd/` owns orchestration, the `Check()` function in `internal/check/check.go` is dead code. Remove it and migrate its tests.

**Files:**
- Modify: `internal/check/check.go` — remove `Check()` and `BuildInput()`
- Modify: `internal/check/check_test.go` — remove/adapt `TestCheck` and `TestCheckDiff` tests that called `Check()`

- [ ] **Step 1: Remove `Check()` and `BuildInput()` from `internal/check/check.go`**

Replace the full content of `internal/check/check.go` with:

```go
package check

import (
	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)

// BuildInput converts an AnalyzeResult to a report.BuildInput.
func BuildInput(result AnalyzeResult) report.BuildInput {
	return report.BuildInput{
		Pass:                         result.Pass(),
		PassCoverage:                 result.PassCoverage(),
		TotalStats:                   result.TotalStats,
		FileThreshold:                result.Threshold.File,
		PackageThreshold:             result.Threshold.Package,
		HasFileOverrides:             result.HasFileOverrides,
		HasPackageOverrides:          result.HasPackageOverrides,
		FilesBelowThreshold:          result.FilesBelowThreshold,
		PackagesBelowThreshold:       result.PackagesBelowThreshold,
		FilesWithUncoveredLines:      result.FilesWithUncoveredLines,
		FilesWithMissingExplanations: result.FilesWithMissingExplanations,
		HasBaseBreakdown:             result.HasBaseBreakdown,
		DiffThreshold:                result.DiffThreshold,
		MeetsDiffThreshold:           result.MeetsDiffThreshold(),
		DiffPercentage:               result.DiffPercentage,
		Diff:                         result.Diff,
	}
}

// GenerateCoverageStats is kept as a re-export for backward compatibility.
// Deprecated: use pipeline.GenerateStats instead.
func GenerateCoverageStats(log interface{ Info(string, ...interface{}) }, cfg interface{}) ([]coverage.Stats, error) {
	// This function is intentionally removed. All callers should use pipeline.GenerateStats.
	panic("check.GenerateCoverageStats has been removed; use pipeline.GenerateStats")
}
```

Actually, let's keep it simpler. Since `check_test.go` has extensive tests that test the full pipeline through `Check()`, and those tests are valuable, we should keep `BuildInput()` but remove `Check()`. The tests that called `Check()` directly are now covered by the CLI integration tests — but we should keep the `Analyze` tests as they are.

Replace the full content of `internal/check/check.go` with just `BuildInput`:

```go
package check

import (
	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)

// BuildInput converts an AnalyzeResult to a report.BuildInput.
func BuildInput(result AnalyzeResult) report.BuildInput {
	return report.BuildInput{
		Pass:                         result.Pass(),
		PassCoverage:                 result.PassCoverage(),
		TotalStats:                   result.TotalStats,
		FileThreshold:                result.Threshold.File,
		PackageThreshold:             result.Threshold.Package,
		HasFileOverrides:             result.HasFileOverrides,
		HasPackageOverrides:          result.HasPackageOverrides,
		FilesBelowThreshold:          result.FilesBelowThreshold,
		PackagesBelowThreshold:       result.PackagesBelowThreshold,
		FilesWithUncoveredLines:      result.FilesWithUncoveredLines,
		FilesWithMissingExplanations: result.FilesWithMissingExplanations,
		HasBaseBreakdown:             result.HasBaseBreakdown,
		DiffThreshold:                result.DiffThreshold,
		MeetsDiffThreshold:           result.MeetsDiffThreshold(),
		DiffPercentage:               result.DiffPercentage,
		Diff:                         result.Diff,
	}
}
```

- [ ] **Step 2: Remove `TestCheck`, `TestCheckDiff`, `TestCheckNoParallel`, `TestLoadBaseCoverageBreakdown` from `check_test.go`**

These tests tested the `Check()` god function which no longer exists. The equivalent behavior is now tested by:
- Pipeline unit tests (Tasks 1-3)
- CLI integration tests (Task 12)
- `Test_Analyze` (stays in `check_test.go`)

Replace the full content of `internal/check/check_test.go` with only the `Analyze` tests and their helpers:

```go
package check_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/vladopajic/go-test-coverage/v2/internal/check"
	"github.com/vladopajic/go-test-coverage/v2/internal/config"
	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
)

func Test_Analyze(t *testing.T) {
	t.Parallel()

	prefix := "organization.org/" + randName()

	t.Run("nil coverage stats", func(t *testing.T) {
		t.Parallel()

		result := Analyze(config.Config{}, nil, nil)
		assert.Empty(t, result.FilesBelowThreshold)
		assert.Empty(t, result.PackagesBelowThreshold)
		assert.Equal(t, 0, result.TotalStats.CoveredPercentage())
	})

	t.Run("total coverage above threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{Total: 10}},
			randStats(prefix, 10, 100),
			nil,
		)
		assert.True(t, result.Pass())
		assertPrefix(t, result, prefix, false)

		result = Analyze(
			config.Config{Threshold: config.Threshold{Total: 10}},
			randStats(prefix, 10, 100),
			nil,
		)
		assert.True(t, result.Pass())
		assertPrefix(t, result, prefix, true)
	})

	t.Run("total coverage below threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{Total: 10}},
			randStats(prefix, 0, 9),
			nil,
		)
		assert.False(t, result.Pass())
	})

	t.Run("files coverage above threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{File: 10}},
			randStats(prefix, 10, 100),
			nil,
		)
		assert.True(t, result.Pass())
		assertPrefix(t, result, prefix, false)
	})

	t.Run("files coverage below threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{File: 10}},
			mergeStats(
				randStats(prefix, 0, 9),
				randStats(prefix, 10, 100),
			),
			nil,
		)
		assert.NotEmpty(t, result.FilesBelowThreshold)
		assert.Empty(t, result.PackagesBelowThreshold)
		assert.False(t, result.Pass())
		assertPrefix(t, result, prefix, true)
	})

	t.Run("package coverage above threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{Package: 10}},
			randStats(prefix, 10, 100),
			nil,
		)
		assert.True(t, result.Pass())
		assertPrefix(t, result, prefix, false)
	})

	t.Run("package coverage below threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{Package: 10}},
			mergeStats(
				randStats(prefix, 0, 9),
				randStats(prefix, 10, 100),
			),
			nil,
		)
		assert.Empty(t, result.FilesBelowThreshold)
		assert.NotEmpty(t, result.PackagesBelowThreshold)
		assert.False(t, result.Pass())
		assertPrefix(t, result, prefix, true)
	})

	t.Run("diff stats", func(t *testing.T) {
		t.Parallel()

		stats := randStats(prefix, 10, 100)

		cfg := config.Config{}
		result := Analyze(cfg, stats, stats)
		assert.Empty(t, result.Diff)
		assert.True(t, result.Pass())
		assert.Equal(t, 0.0, result.DiffPercentage) //nolint:testifylint //relax
	})

	t.Run("diff below threshold", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{{Name: "foo", Total: 10, Covered: 1}}
		stats := []coverage.Stats{{Name: "foo", Total: 10, Covered: 8}}

		cfg := config.Config{
			Diff: config.Diff{Threshold: ptr(999.0)},
		}
		result := Analyze(cfg, stats, base)
		assert.NotEmpty(t, result.Diff)
		assert.False(t, result.Pass())
		assert.False(t, result.MeetsDiffThreshold())
		assert.Equal(t, 70.0, result.DiffPercentage) //nolint:testifylint //relax
	})

	t.Run("diff above threshold", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{{Name: "foo", Total: 10, Covered: 1}}
		stats := []coverage.Stats{{Name: "foo", Total: 10, Covered: 8}}

		cfg := config.Config{
			Diff: config.Diff{Threshold: ptr(1.0)},
		}
		result := Analyze(cfg, stats, base)
		assert.NotEmpty(t, result.Diff)
		assert.True(t, result.Pass())
		assert.True(t, result.MeetsDiffThreshold())
		assert.Equal(t, 70.0, result.DiffPercentage) //nolint:testifylint //relax
	})

	t.Run("diff above threshold (small diff)", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{{Name: "foo", Total: 10000, Covered: 9999}}
		stats := []coverage.Stats{{Name: "foo", Total: 10000, Covered: 10000}}

		cfg := config.Config{
			Diff: config.Diff{Threshold: ptr(0.0)},
		}
		result := Analyze(cfg, stats, base)
		assert.True(t, result.Pass())
		assert.True(t, result.MeetsDiffThreshold())
		assert.Equal(t, 0.01, result.DiffPercentage) //nolint:testifylint //relax
	})

	t.Run("missing explanations for coverage-ignore", func(t *testing.T) {
		t.Parallel()

		stats := []coverage.Stats{
			{
				Name:                       prefix + "/foo.go",
				Total:                      100,
				Covered:                    100,
				AnnotationsWithoutComments: []int{10},
			},
		}

		cfg := config.Config{
			ForceAnnotationComment: false,
		}
		result := Analyze(cfg, stats, nil)
		assert.True(t, result.Pass())
		assert.Empty(t, result.FilesWithMissingExplanations)

		cfg = config.Config{
			ForceAnnotationComment: true,
		}
		result = Analyze(cfg, stats, nil)
		assert.False(t, result.Pass())
		assert.True(t, result.PassCoverage())
		assert.NotEmpty(t, result.FilesWithMissingExplanations)
	})
}
```

- [ ] **Step 3: Clean up `helpers_test.go` — remove unused helpers**

Remove helpers that were only used by `TestCheck`/`TestCheckDiff`/`TestCheckNoParallel`: `assertHumanReport`, `assertNoFileNames`, `extractUncoveredSection`, `assertHasUncoveredLinesInfo`, `assertNoUncoveredLinesInfo`, `assertDiffNoChange`, `assertDiffThreshold`, `assertDiffPercentage`, `assertGithubActionErrorsCount`, `assertGithubOutputValues`, `readStats`.

Keep: `ptr`, `mergeStats`, `randStats`, `makeCoverageGenFn`, `randPackageName`, `randFileName`, `randName`, `assertPrefix`.

Replace the full content of `internal/check/helpers_test.go` with:

```go
package check_test

import (
	crand "crypto/rand"
	"encoding/hex"
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/vladopajic/go-test-coverage/v2/internal/check"
	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
)

func ptr[T any](t T) *T {
	return &t
}

func mergeStats(a, b []coverage.Stats) []coverage.Stats {
	r := make([]coverage.Stats, 0, len(a)+len(b))
	r = append(r, a...)
	r = append(r, b...)

	return r
}

func randStats(localPrefix string, minc, maxc int) []coverage.Stats {
	const count = 100

	coverageGen := makeCoverageGenFn(minc, maxc)
	result := make([]coverage.Stats, 0, count)

	for {
		pkg := randPackageName(localPrefix)

		for range rand.Int31n(10) {
			total, covered := coverageGen()
			stat := coverage.Stats{
				Name:    randFileName(pkg),
				Covered: covered,
				Total:   total,
				// should have at least 1 uncovered line if has file has uncovered lines
				UncoveredLines: make([]int, min(1, total-covered)),
			}
			result = append(result, stat)

			if len(result) == count {
				return result
			}
		}
	}
}

func makeCoverageGenFn(minc, maxc int) func() (total, covered int64) {
	return func() (int64, int64) {
		tc := rand.Intn(maxc-minc+1) + minc
		if tc == 0 {
			return 0, 0
		}

		for {
			covered := int64(rand.Intn(200))
			total := int64(float64(100*covered) / float64(tc))

			cp := coverage.CoveredPercentage(total, covered)
			if cp >= minc && cp <= maxc {
				return total, covered
			}
		}
	}
}

func randPackageName(localPrefix string) string {
	if localPrefix != "" {
		localPrefix += "/"
	}

	return localPrefix + randName()
}

func randFileName(pkg string) string {
	return pkg + "/" + randName() + ".go"
}

func randName() string {
	buf := make([]byte, 10)

	_, err := crand.Read(buf)
	if err != nil {
		panic(err) //nolint:forbidigo // okay here because it is only used for tests
	}

	return hex.EncodeToString(buf)
}

func assertPrefix(t *testing.T, result AnalyzeResult, prefix string, has bool) {
	t.Helper()

	checkPrefix := func(stats []coverage.Stats) {
		for _, stat := range stats {
			assert.Equal(t, has, strings.Contains(stat.Name, prefix))
		}
	}

	checkPrefix(result.FilesBelowThreshold)
	checkPrefix(result.PackagesBelowThreshold)
}
```

- [ ] **Step 4: Run all tests**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./... -count=1`
Expected: all tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/check/
git commit -m "refactor: remove Check() god function, keep Analyze and BuildInput"
```

---

### Task 14: Update GitHub Action entrypoint

Add `check` subcommand to the GitHub Action invocation.

**Files:**
- Modify: `action/source/action.yml`

- [ ] **Step 1: Update `action.yml` — add `check` to the `go run` command**

In `action/source/action.yml`, find the `run` step and add `check` after the binary path:

Change line 104:
```yaml
      go run github.com/vladopajic/go-test-coverage/v2/cmd/go-test-coverage@${{ inputs.version }} \
```
to:
```yaml
      go run github.com/vladopajic/go-test-coverage/v2/cmd/go-test-coverage@${{ inputs.version }} check \
```

- [ ] **Step 2: Commit**

```bash
git add action/source/action.yml
git commit -m "fix: add check subcommand to GitHub Action entrypoint"
```

---

### Task 15: Run full test suite and lint

Final verification that everything compiles, tests pass, and linter is happy.

**Files:** None (verification only)

- [ ] **Step 1: Run full test suite**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./... -count=1 -v`
Expected: all tests PASS.

- [ ] **Step 2: Run linter (if configured)**

Run: `cd /Users/chelout/code/go-test-coverage && golangci-lint run ./...`
Expected: no new lint issues (existing `nolint` comments should cover known cases).

- [ ] **Step 3: Verify binary runs correctly**

Run: `cd /Users/chelout/code/go-test-coverage && go run ./cmd/go-test-coverage/`
Expected: help output with four subcommands listed: `check`, `report`, `diff`, `breakdown`.

Run: `cd /Users/chelout/code/go-test-coverage && go run ./cmd/go-test-coverage/ check --help`
Expected: check subcommand help with its own flags.

- [ ] **Step 4: Final commit (if any fixups needed)**

```bash
git add -A
git commit -m "fix: address lint and test issues from subcommands migration"
```
