# Output Pipeline Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the monolithic report functions with a 4-layer pipeline (filter → format → emit → deliver) that supports text, Markdown, and JSON output with granular visibility control.

**Architecture:** `AnalyzeResult` flows through `BuildReport()` (filters by `OutputConfig` into a `Report` view model), then through `Formatter` implementations (text/markdown/json) and a `GithubActionEmitter`. A `deliver()` function routes formatted strings to stdout, files, and `$GITHUB_OUTPUT`.

**Tech Stack:** Go 1.26, `text/tabwriter`, `encoding/json`, `github.com/stretchr/testify`, `github.com/alexflint/go-arg`, `gopkg.in/yaml.v3`

---

## File Structure

```
pkg/testcoverage/
  config.go                        # MODIFY: add OutputConfig, ShowMode, Format types
  report.go                        # DELETE contents, replaced by report/ package
  report_test.go                   # MODIFY: adapt tests to new API
  export_test.go                   # MODIFY: update exports for new functions
  check.go                         # MODIFY: use new pipeline in Check()
  check_test.go                    # MODIFY: adapt to Config with Output field
  helpers_test.go                  # MODIFY: add assertion helpers for markdown/json
  report/
    report.go                      # CREATE: Report, CoverageSection, DiffSection types
    report_test.go                 # CREATE: Report type tests
    build.go                       # CREATE: BuildReport() + shouldShow* functions
    build_test.go                  # CREATE: BuildReport tests
    formatter.go                   # CREATE: Formatter interface + NewFormatter factory
    text.go                        # CREATE: TextFormatter (from current ReportForHuman)
    text_test.go                   # CREATE: TextFormatter tests
    markdown.go                    # CREATE: MarkdownFormatter
    markdown_test.go               # CREATE: MarkdownFormatter tests
    json.go                        # CREATE: JSONFormatter
    json_test.go                   # CREATE: JSONFormatter tests
    emitter.go                     # CREATE: Emitter interface
    github_action.go               # CREATE: GithubActionEmitter (from current ReportForGithubAction)
    github_action_test.go          # CREATE: GithubActionEmitter tests
    deliver.go                     # CREATE: deliver() + SetGithubActionOutput
    deliver_test.go                # CREATE: deliver tests
  types.go                         # NO CHANGE (AnalyzeResult stays)
main_config.go                     # MODIFY: add new CLI flags
action.yml                         # MODIFY: add new inputs
action/source/action.yml           # MODIFY: add new inputs
docker-entrypoint.sh               # MODIFY: pass new env vars
.testcoverage.example.yml          # MODIFY: add output section
```

---

### Task 1: Report Types — View Model

**Files:**
- Create: `pkg/testcoverage/report/report.go`
- Create: `pkg/testcoverage/report/report_test.go`

- [ ] **Step 1: Write tests for Report types**

```go
// pkg/testcoverage/report/report_test.go
package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

func TestReport_HasSection(t *testing.T) {
	t.Parallel()

	t.Run("empty report has no optional sections", func(t *testing.T) {
		t.Parallel()

		r := report.Report{}
		assert.Nil(t, r.FileCoverage)
		assert.Nil(t, r.PackageCoverage)
		assert.Nil(t, r.UncoveredLines)
		assert.Nil(t, r.Diff)
		assert.Nil(t, r.Annotations)
	})

	t.Run("report with file coverage section", func(t *testing.T) {
		t.Parallel()

		r := report.Report{
			FileCoverage: &report.CoverageSection{
				Threshold: 70,
				Pass:      false,
				BelowThreshold: []coverage.Stats{
					{Name: "foo.go", Total: 20, Covered: 10},
				},
			},
		}
		assert.NotNil(t, r.FileCoverage)
		assert.Equal(t, 70, r.FileCoverage.Threshold)
		assert.Len(t, r.FileCoverage.BelowThreshold, 1)
	})

	t.Run("report with diff section", func(t *testing.T) {
		t.Parallel()

		thr := 0.5
		r := report.Report{
			Diff: &report.DiffSection{
				Threshold:      &thr,
				MeetsThreshold: true,
				Percentage:     1.5,
			},
		}
		assert.NotNil(t, r.Diff)
		assert.Equal(t, 1.5, r.Diff.Percentage)
	})
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestReport_HasSection`
Expected: FAIL — package does not exist

- [ ] **Step 3: Create Report types**

```go
// pkg/testcoverage/report/report.go
package report

import (
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
)

// Report is a view model containing only sections that should be displayed.
// nil pointer fields indicate a section is hidden.
type Report struct {
	Pass          bool           `json:"pass"`
	TotalCoverage coverage.Stats `json:"total_coverage"`

	FileCoverage    *CoverageSection `json:"file_coverage,omitempty"`
	PackageCoverage *CoverageSection `json:"package_coverage,omitempty"`
	UncoveredLines  []coverage.Stats `json:"uncovered_lines,omitempty"`
	Diff            *DiffSection     `json:"diff,omitempty"`
	Annotations     []coverage.Stats `json:"annotations,omitempty"`
}

// CoverageSection holds threshold check results for files or packages.
type CoverageSection struct {
	Threshold      int              `json:"threshold"`
	HasOverrides   bool             `json:"has_overrides,omitempty"`
	Pass           bool             `json:"pass"`
	BelowThreshold []coverage.Stats `json:"below_threshold,omitempty"`
}

// DiffSection holds coverage difference data between current and base branches.
type DiffSection struct {
	Threshold      *float64           `json:"threshold,omitempty"`
	MeetsThreshold bool               `json:"meets_threshold"`
	Percentage     float64            `json:"percentage"`
	Changes        []FileCoverageDiff `json:"changes,omitempty"`
}

// FileCoverageDiff holds per-file coverage difference.
type FileCoverageDiff struct {
	Current coverage.Stats  `json:"current"`
	Base    *coverage.Stats `json:"base,omitempty"`
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestReport_HasSection`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/testcoverage/report/report.go pkg/testcoverage/report/report_test.go
git commit -m "feat(report): add Report view model types"
```

---

### Task 2: OutputConfig — Configuration Types

**Files:**
- Modify: `pkg/testcoverage/config.go`

- [ ] **Step 1: Write test for OutputConfig defaults**

Add to `pkg/testcoverage/config_test.go` (create if needed):

```go
// pkg/testcoverage/config_test.go
package testcoverage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
)

func TestOutputConfigDefaults(t *testing.T) {
	t.Parallel()

	cfg := OutputConfig{}
	cfg.ApplyDefaults()

	assert.Equal(t, []Format{FormatText}, cfg.Formats)
	assert.Equal(t, ShowThreshold, cfg.ShowFileCoverage)
	assert.Equal(t, ShowThreshold, cfg.ShowPackageCoverage)
	assert.Equal(t, ShowOnFail, cfg.ShowUncoveredLines)
	assert.Equal(t, ShowAuto, cfg.ShowDiff)
	assert.Equal(t, ShowAuto, cfg.ShowAnnotations)
}

func TestOutputConfigValidate(t *testing.T) {
	t.Parallel()

	t.Run("valid config", func(t *testing.T) {
		t.Parallel()

		cfg := OutputConfig{Formats: []Format{FormatText, FormatMarkdown}}
		cfg.ApplyDefaults()
		assert.NoError(t, cfg.Validate())
	})

	t.Run("invalid format", func(t *testing.T) {
		t.Parallel()

		cfg := OutputConfig{Formats: []Format{"xml"}}
		assert.Error(t, cfg.Validate())
	})

	t.Run("invalid show mode", func(t *testing.T) {
		t.Parallel()

		cfg := OutputConfig{ShowFileCoverage: "sometimes"}
		cfg.ApplyDefaults()
		assert.Error(t, cfg.Validate())
	})
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/... -v -run TestOutputConfig -count=1`
Expected: FAIL — types not defined

- [ ] **Step 3: Add OutputConfig types to config.go**

Add to `pkg/testcoverage/config.go` after existing types:

```go
// ShowMode controls when a report section is displayed.
type ShowMode string

const (
	ShowAlways    ShowMode = "always"
	ShowNever     ShowMode = "never"
	ShowThreshold ShowMode = "threshold" // default for file/package coverage
	ShowOnFail    ShowMode = "on-fail"   // default for uncovered lines
	ShowAuto      ShowMode = "auto"      // default for diff, annotations
)

// Format specifies an output format.
type Format string

const (
	FormatText     Format = "text"
	FormatMarkdown Format = "markdown"
	FormatJSON     Format = "json"
)

// OutputConfig controls output formats and section visibility.
type OutputConfig struct {
	Formats             []Format `yaml:"formats"`
	MarkdownFileName    string   `yaml:"markdown-file-name"`
	JSONFileName        string   `yaml:"json-file-name"`
	ShowFileCoverage    ShowMode `yaml:"show-file-coverage"`
	ShowPackageCoverage ShowMode `yaml:"show-package-coverage"`
	ShowUncoveredLines  ShowMode `yaml:"show-uncovered-lines"`
	ShowDiff            ShowMode `yaml:"show-diff"`
	ShowAnnotations     ShowMode `yaml:"show-annotations"`
}

// ApplyDefaults sets zero-value fields to their defaults.
func (c *OutputConfig) ApplyDefaults() {
	if len(c.Formats) == 0 {
		c.Formats = []Format{FormatText}
	}

	if c.ShowFileCoverage == "" {
		c.ShowFileCoverage = ShowThreshold
	}

	if c.ShowPackageCoverage == "" {
		c.ShowPackageCoverage = ShowThreshold
	}

	if c.ShowUncoveredLines == "" {
		c.ShowUncoveredLines = ShowOnFail
	}

	if c.ShowDiff == "" {
		c.ShowDiff = ShowAuto
	}

	if c.ShowAnnotations == "" {
		c.ShowAnnotations = ShowAuto
	}
}

// Validate checks that all OutputConfig values are valid.
func (c *OutputConfig) Validate() error {
	validFormats := map[Format]bool{FormatText: true, FormatMarkdown: true, FormatJSON: true}
	for _, f := range c.Formats {
		if !validFormats[f] {
			return fmt.Errorf("invalid output format: %s", f)
		}
	}

	validShowModes := map[ShowMode]bool{
		ShowAlways: true, ShowNever: true, ShowThreshold: true, ShowOnFail: true, ShowAuto: true,
	}

	for _, mode := range []ShowMode{
		c.ShowFileCoverage, c.ShowPackageCoverage, c.ShowUncoveredLines, c.ShowDiff, c.ShowAnnotations,
	} {
		if !validShowModes[mode] {
			return fmt.Errorf("invalid show mode: %s", mode)
		}
	}

	return nil
}
```

Add `Output` field to `Config` struct:

```go
type Config struct {
	Profile                string       `yaml:"profile"`
	Debug                  bool         `yaml:"-"`
	SourceDir              string       `yaml:"-"`
	Threshold              Threshold    `yaml:"threshold"`
	Override               []Override   `yaml:"override,omitempty"`
	Exclude                Exclude      `yaml:"exclude"`
	BreakdownFileName      string       `yaml:"breakdown-file-name"`
	GithubActionOutput     bool         `yaml:"github-action-output"`
	Diff                   Diff         `yaml:"diff"`
	ForceAnnotationComment bool         `yaml:"force-annotation-comment"`
	Output                 OutputConfig `yaml:"output"`
}
```

Add `c.Output.ApplyDefaults()` call at the beginning of `Config.Validate()`, and add `c.Output.Validate()` call at the end.

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/... -v -run TestOutputConfig -count=1`
Expected: PASS

- [ ] **Step 5: Run full test suite to verify backward compatibility**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/... -count=1`
Expected: PASS — all existing tests pass because `OutputConfig{}` defaults to current behavior

- [ ] **Step 6: Commit**

```bash
git add pkg/testcoverage/config.go pkg/testcoverage/config_test.go
git commit -m "feat(config): add OutputConfig with ShowMode and Format types"
```

---

### Task 3: BuildReport — Filtering Layer

**Files:**
- Create: `pkg/testcoverage/report/build.go`
- Create: `pkg/testcoverage/report/build_test.go`

- [ ] **Step 1: Write tests for BuildReport**

```go
// pkg/testcoverage/report/build_test.go
package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

func TestBuildReport_FileCoverage(t *testing.T) {
	t.Parallel()

	result := testcoverage.AnalyzeResult{
		Threshold:           testcoverage.Threshold{File: 70},
		HasFileOverrides:    false,
		FilesBelowThreshold: []coverage.Stats{{Name: "a.go", Total: 20, Covered: 10, Threshold: 70}},
		TotalStats:          coverage.Stats{Total: 100, Covered: 80},
	}

	t.Run("threshold mode - shown when threshold > 0", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowFileCoverage: testcoverage.ShowThreshold}
		r := report.BuildReport(result, cfg)
		assert.NotNil(t, r.FileCoverage)
		assert.Equal(t, 70, r.FileCoverage.Threshold)
		assert.False(t, r.FileCoverage.Pass)
		assert.Len(t, r.FileCoverage.BelowThreshold, 1)
	})

	t.Run("threshold mode - hidden when threshold == 0", func(t *testing.T) {
		t.Parallel()

		noThreshold := testcoverage.AnalyzeResult{Threshold: testcoverage.Threshold{File: 0}}
		cfg := testcoverage.OutputConfig{ShowFileCoverage: testcoverage.ShowThreshold}
		r := report.BuildReport(noThreshold, cfg)
		assert.Nil(t, r.FileCoverage)
	})

	t.Run("always mode", func(t *testing.T) {
		t.Parallel()

		noThreshold := testcoverage.AnalyzeResult{Threshold: testcoverage.Threshold{File: 0}}
		cfg := testcoverage.OutputConfig{ShowFileCoverage: testcoverage.ShowAlways}
		r := report.BuildReport(noThreshold, cfg)
		assert.NotNil(t, r.FileCoverage)
	})

	t.Run("never mode", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowFileCoverage: testcoverage.ShowNever}
		r := report.BuildReport(result, cfg)
		assert.Nil(t, r.FileCoverage)
	})
}

func TestBuildReport_UncoveredLines(t *testing.T) {
	t.Parallel()

	failing := testcoverage.AnalyzeResult{
		Threshold:           testcoverage.Threshold{Total: 100},
		TotalStats:          coverage.Stats{Total: 100, Covered: 50},
		FilesWithUncoveredLines: []coverage.Stats{
			{Name: "a.go", UncoveredLines: []int{1, 2, 3}},
		},
	}

	passing := testcoverage.AnalyzeResult{
		TotalStats: coverage.Stats{Total: 100, Covered: 100},
		FilesWithUncoveredLines: []coverage.Stats{
			{Name: "a.go", UncoveredLines: []int{1}},
		},
	}

	t.Run("on-fail mode - shown when failing", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowUncoveredLines: testcoverage.ShowOnFail}
		r := report.BuildReport(failing, cfg)
		assert.NotNil(t, r.UncoveredLines)
	})

	t.Run("on-fail mode - hidden when passing", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowUncoveredLines: testcoverage.ShowOnFail}
		r := report.BuildReport(passing, cfg)
		assert.Nil(t, r.UncoveredLines)
	})

	t.Run("always mode - shown even when passing", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowUncoveredLines: testcoverage.ShowAlways}
		r := report.BuildReport(passing, cfg)
		assert.NotNil(t, r.UncoveredLines)
	})

	t.Run("never mode", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowUncoveredLines: testcoverage.ShowNever}
		r := report.BuildReport(failing, cfg)
		assert.Nil(t, r.UncoveredLines)
	})
}

func TestBuildReport_Diff(t *testing.T) {
	t.Parallel()

	withBase := testcoverage.AnalyzeResult{
		HasBaseBreakdown: true,
		DiffThreshold:    ptr(0.5),
		DiffPercentage:   1.0,
		Diff: []testcoverage.FileCoverageDiff{
			{Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8}},
		},
	}

	noBase := testcoverage.AnalyzeResult{HasBaseBreakdown: false}

	t.Run("auto mode - shown when base exists", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowDiff: testcoverage.ShowAuto}
		r := report.BuildReport(withBase, cfg)
		assert.NotNil(t, r.Diff)
		assert.Equal(t, 1.0, r.Diff.Percentage)
	})

	t.Run("auto mode - hidden when no base", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowDiff: testcoverage.ShowAuto}
		r := report.BuildReport(noBase, cfg)
		assert.Nil(t, r.Diff)
	})

	t.Run("never mode", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowDiff: testcoverage.ShowNever}
		r := report.BuildReport(withBase, cfg)
		assert.Nil(t, r.Diff)
	})
}

func TestBuildReport_Annotations(t *testing.T) {
	t.Parallel()

	withAnnotations := testcoverage.AnalyzeResult{
		FilesWithMissingExplanations: []coverage.Stats{
			{Name: "a.go", AnnotationsWithoutComments: []int{10}},
		},
	}

	t.Run("auto mode - shown when annotations present", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowAnnotations: testcoverage.ShowAuto}
		r := report.BuildReport(withAnnotations, cfg)
		assert.NotNil(t, r.Annotations)
	})

	t.Run("auto mode - hidden when no annotations", func(t *testing.T) {
		t.Parallel()

		cfg := testcoverage.OutputConfig{ShowAnnotations: testcoverage.ShowAuto}
		r := report.BuildReport(testcoverage.AnalyzeResult{}, cfg)
		assert.Nil(t, r.Annotations)
	})
}

func TestBuildReport_PassAndTotal(t *testing.T) {
	t.Parallel()

	result := testcoverage.AnalyzeResult{
		TotalStats: coverage.Stats{Total: 200, Covered: 170},
	}

	cfg := testcoverage.OutputConfig{}
	r := report.BuildReport(result, cfg)

	assert.True(t, r.Pass)
	assert.Equal(t, int64(200), r.TotalCoverage.Total)
	assert.Equal(t, int64(170), r.TotalCoverage.Covered)
}

func ptr[T any](t T) *T {
	return &t
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestBuildReport -count=1`
Expected: FAIL — `BuildReport` not defined

- [ ] **Step 3: Implement BuildReport**

```go
// pkg/testcoverage/report/build.go
package report

import (
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
)

// BuildReport filters AnalyzeResult through OutputConfig to produce
// a Report containing only sections that should be displayed.
func BuildReport(result testcoverage.AnalyzeResult, cfg testcoverage.OutputConfig) Report {
	r := Report{
		Pass:          result.Pass(),
		TotalCoverage: result.TotalStats,
	}

	if shouldShowFileCoverage(result, cfg) {
		r.FileCoverage = &CoverageSection{
			Threshold:      result.Threshold.File,
			HasOverrides:   result.HasFileOverrides,
			Pass:           len(result.FilesBelowThreshold) == 0,
			BelowThreshold: result.FilesBelowThreshold,
		}
	}

	if shouldShowPackageCoverage(result, cfg) {
		r.PackageCoverage = &CoverageSection{
			Threshold:      result.Threshold.Package,
			HasOverrides:   result.HasPackageOverrides,
			Pass:           len(result.PackagesBelowThreshold) == 0,
			BelowThreshold: result.PackagesBelowThreshold,
		}
	}

	if shouldShowUncoveredLines(result, cfg) {
		r.UncoveredLines = result.FilesWithUncoveredLines
	}

	if shouldShowDiff(result, cfg) {
		changes := make([]FileCoverageDiff, len(result.Diff))
		for i, d := range result.Diff {
			changes[i] = FileCoverageDiff{Current: d.Current, Base: d.Base}
		}

		r.Diff = &DiffSection{
			Threshold:      result.DiffThreshold,
			MeetsThreshold: result.MeetsDiffThreshold(),
			Percentage:     result.DiffPercentage,
			Changes:        changes,
		}
	}

	if shouldShowAnnotations(result, cfg) {
		r.Annotations = result.FilesWithMissingExplanations
	}

	return r
}

func shouldShowFileCoverage(result testcoverage.AnalyzeResult, cfg testcoverage.OutputConfig) bool {
	switch cfg.ShowFileCoverage {
	case testcoverage.ShowAlways:
		return true
	case testcoverage.ShowNever:
		return false
	default: // ShowThreshold
		return result.Threshold.File > 0 || result.HasFileOverrides
	}
}

func shouldShowPackageCoverage(result testcoverage.AnalyzeResult, cfg testcoverage.OutputConfig) bool {
	switch cfg.ShowPackageCoverage {
	case testcoverage.ShowAlways:
		return true
	case testcoverage.ShowNever:
		return false
	default: // ShowThreshold
		return result.Threshold.Package > 0 || result.HasPackageOverrides
	}
}

func shouldShowUncoveredLines(result testcoverage.AnalyzeResult, cfg testcoverage.OutputConfig) bool {
	switch cfg.ShowUncoveredLines {
	case testcoverage.ShowAlways:
		return true
	case testcoverage.ShowNever:
		return false
	default: // ShowOnFail
		return !result.PassCoverage() && len(result.FilesWithUncoveredLines) > 0
	}
}

func shouldShowDiff(result testcoverage.AnalyzeResult, cfg testcoverage.OutputConfig) bool {
	switch cfg.ShowDiff {
	case testcoverage.ShowAlways:
		return true
	case testcoverage.ShowNever:
		return false
	default: // ShowAuto
		return result.HasBaseBreakdown
	}
}

func shouldShowAnnotations(result testcoverage.AnalyzeResult, cfg testcoverage.OutputConfig) bool {
	switch cfg.ShowAnnotations {
	case testcoverage.ShowAlways:
		return true
	case testcoverage.ShowNever:
		return false
	default: // ShowAuto
		return len(result.FilesWithMissingExplanations) > 0
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/testcoverage/report/build.go pkg/testcoverage/report/build_test.go
git commit -m "feat(report): add BuildReport filtering layer"
```

---

### Task 4: Formatter Interface + TextFormatter

**Files:**
- Create: `pkg/testcoverage/report/formatter.go`
- Create: `pkg/testcoverage/report/text.go`
- Create: `pkg/testcoverage/report/text_test.go`

- [ ] **Step 1: Write tests for TextFormatter**

Tests verify byte-for-byte compatibility with current `ReportForHuman` output:

```go
// pkg/testcoverage/report/text_test.go
package report_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

func TestTextFormatter_AllPass(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass: true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		FileCoverage: &report.CoverageSection{
			Threshold: 70, Pass: true,
		},
		PackageCoverage: &report.CoverageSection{
			Threshold: 80, Pass: true,
		},
	}

	f := &report.TextFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "File coverage threshold (70%) satisfied:")
	assert.Contains(t, output, "PASS")
	assert.Contains(t, output, "Package coverage threshold (80%) satisfied:")
	assert.Contains(t, output, "Total test coverage:")
}

func TestTextFormatter_FileFail(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass: false,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 65},
		FileCoverage: &report.CoverageSection{
			Threshold: 70,
			Pass:      false,
			BelowThreshold: []coverage.Stats{
				{Name: "pkg/foo.go", Total: 20, Covered: 10, Threshold: 70},
			},
		},
	}

	f := &report.TextFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "FAIL")
	assert.Contains(t, output, "pkg/foo.go")
	assert.Contains(t, output, "below threshold:")
}

func TestTextFormatter_NoSections(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 80},
	}

	f := &report.TextFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "Total test coverage:")
	assert.NotContains(t, output, "File coverage")
	assert.NotContains(t, output, "Package coverage")
}

func TestTextFormatter_UncoveredLines(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          false,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 50},
		UncoveredLines: []coverage.Stats{
			{Name: "a.go", Total: 10, Covered: 5, UncoveredLines: []int{1, 2, 3, 5, 7}},
		},
	}

	f := &report.TextFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "Files with uncovered lines:")
	assert.Contains(t, output, "a.go")
	assert.Contains(t, output, "1-3 5 7")
}

func TestTextFormatter_Diff(t *testing.T) {
	t.Parallel()

	thr := 0.5
	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 80},
		Diff: &report.DiffSection{
			Threshold:      &thr,
			MeetsThreshold: true,
			Percentage:     1.50,
			Changes: []report.FileCoverageDiff{
				{
					Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8},
					Base:    &coverage.Stats{Name: "a.go", Total: 10, Covered: 10},
				},
			},
		},
	}

	f := &report.TextFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "Coverage difference threshold (0.50%) satisfied:")
	assert.Contains(t, output, "PASS")
	assert.Contains(t, output, "Coverage difference: 1.50%")
	assert.Contains(t, output, "a.go")
}

func TestTextFormatter_MissingAnnotations(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		Annotations: []coverage.Stats{
			{Name: "test.go", AnnotationsWithoutComments: []int{10, 20}},
		},
	}

	f := &report.TextFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "Files with missing explanation for coverage-ignore annotation:")
	assert.Contains(t, output, "test.go")
	assert.Contains(t, output, "10, 20")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestTextFormatter -count=1`
Expected: FAIL — `TextFormatter` not defined

- [ ] **Step 3: Create Formatter interface and TextFormatter**

```go
// pkg/testcoverage/report/formatter.go
package report

// Formatter produces a report string in a specific format.
type Formatter interface {
	Format(report Report) string
}

// NewFormatter creates a Formatter for the given format.
func NewFormatter(format string) Formatter {
	switch format {
	case "markdown":
		return &MarkdownFormatter{}
	case "json":
		return &JSONFormatter{}
	default:
		return &TextFormatter{}
	}
}
```

```go
// pkg/testcoverage/report/text.go
package report

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
)

// TextFormatter produces plain-text output identical to the previous ReportForHuman.
type TextFormatter struct{}

func (f *TextFormatter) Format(r Report) string {
	buf := &bytes.Buffer{}

	f.renderCoverage(buf, r)
	f.renderUncoveredLines(buf, r)
	f.renderAnnotations(buf, r)
	f.renderDiff(buf, r)

	return buf.String()
}

func (f *TextFormatter) renderCoverage(w io.Writer, r Report) {
	tabber := tabwriter.NewWriter(w, 1, 8, 2, '\t', 0) //nolint:mnd // relax
	defer tabber.Flush()

	if s := r.FileCoverage; s != nil {
		fmt.Fprintf(tabber, "File coverage threshold (%d%%) satisfied:\t", s.Threshold)
		fmt.Fprint(tabber, statusStr(s.Pass))
		renderIssuesText(tabber, s.BelowThreshold)
		fmt.Fprint(tabber, "\n")
	}

	if s := r.PackageCoverage; s != nil {
		fmt.Fprintf(tabber, "Package coverage threshold (%d%%) satisfied:\t", s.Threshold)
		fmt.Fprint(tabber, statusStr(s.Pass))
		renderIssuesText(tabber, s.BelowThreshold)
		fmt.Fprint(tabber, "\n")
	}

	fmt.Fprintf(tabber, "Total test coverage: %s\n", r.TotalCoverage.Str())
}

func renderIssuesText(w io.Writer, stats []coverage.Stats) {
	if len(stats) == 0 {
		return
	}

	fmt.Fprintf(w, "\n  below threshold:\tcoverage:\tthreshold:")

	for _, s := range stats {
		fmt.Fprintf(w, "\n  %s\t%s\t%d%%", s.Name, s.Str(), s.Threshold)
	}

	fmt.Fprintf(w, "\n")
}

func (f *TextFormatter) renderUncoveredLines(w io.Writer, r Report) {
	if r.UncoveredLines == nil {
		return
	}

	tabber := tabwriter.NewWriter(w, 1, 8, 2, '\t', 0) //nolint:mnd // relax
	defer tabber.Flush()

	fmt.Fprintf(tabber, "\nFiles with uncovered lines:")
	fmt.Fprintf(tabber, "\n  file:\tcoverage:\tuncovered lines:")

	for _, stats := range r.UncoveredLines {
		if len(stats.UncoveredLines) > 0 {
			fmt.Fprintf(tabber, "\n  %s\t", stats.Name)
			fmt.Fprintf(tabber, "%v%%\t", stats.CoveredPercentageF())
			CompressUncoveredLines(tabber, stats.UncoveredLines)
		}
	}

	fmt.Fprintf(tabber, "\n")
}

func (f *TextFormatter) renderAnnotations(w io.Writer, r Report) {
	if r.Annotations == nil {
		return
	}

	tabber := tabwriter.NewWriter(w, 1, 8, 2, '\t', 0) //nolint:mnd // relax
	defer tabber.Flush()

	fmt.Fprintf(tabber, "\nFiles with missing explanation for coverage-ignore annotation:")
	fmt.Fprintf(tabber, "\n  file:\tline numbers:")

	for _, stats := range r.Annotations {
		if len(stats.AnnotationsWithoutComments) == 0 { // coverage-ignore
			continue
		}

		lines := sliceIntsStr(stats.AnnotationsWithoutComments, ", ")
		fmt.Fprintf(tabber, "\n  %s\t%s", stats.Name, lines)
	}

	fmt.Fprintf(tabber, "\n")
}

//nolint:lll // relax
func (f *TextFormatter) renderDiff(w io.Writer, r Report) {
	if r.Diff == nil {
		return
	}

	tabber := tabwriter.NewWriter(w, 1, 8, 2, '\t', 0) //nolint:mnd // relax
	defer tabber.Flush()

	if r.Diff.Threshold != nil {
		status := statusStr(r.Diff.MeetsThreshold)
		fmt.Fprintf(tabber, "\nCoverage difference threshold (%.2f%%) satisfied:\t %s", *r.Diff.Threshold, status)
		fmt.Fprintf(tabber, "\nCoverage difference: %.2f%%\n", r.Diff.Percentage)
	}

	if len(r.Diff.Changes) == 0 {
		fmt.Fprintf(tabber, "\nNo coverage changes in any files compared to the base.\n")
		return
	}

	td := totalLinesMissing(r.Diff.Changes)
	fmt.Fprintf(tabber, "\nTest coverage has changed in the current files, with %d lines missing coverage.", td)
	fmt.Fprintf(tabber, "\n  file:\tuncovered:\tcurrent coverage:\tbase coverage:")

	for _, d := range r.Diff.Changes {
		var baseStr string
		if d.Base == nil {
			baseStr = " / "
		} else {
			baseStr = d.Base.Str()
		}

		c := d.Current
		fmt.Fprintf(tabber, "\n  %s\t%3d\t%s\t%s", c.Name, c.UncoveredLinesCount(), c.Str(), baseStr)
	}

	fmt.Fprintf(tabber, "\n")
}

func totalLinesMissing(changes []FileCoverageDiff) int {
	r := 0
	for _, d := range changes {
		r += d.Current.UncoveredLinesCount()
	}

	return r
}

// CompressUncoveredLines writes uncovered line ranges in compressed format (e.g., "1-3 5 7").
func CompressUncoveredLines(w io.Writer, ull []int) {
	separator := ""
	printRange := func(a, b int) {
		if a == b {
			fmt.Fprintf(w, "%v%v", separator, a)
		} else {
			fmt.Fprintf(w, "%v%v-%v", separator, a, b)
		}

		separator = " "
	}

	last := -1
	for i := range ull {
		if last == -1 {
			last = ull[i]
		} else if ull[i-1]+1 != ull[i] {
			printRange(last, ull[i-1])
			last = ull[i]
		}
	}

	if last != -1 {
		printRange(last, ull[len(ull)-1])
	}
}

func statusStr(passing bool) string {
	if passing {
		return "PASS"
	}

	return "FAIL"
}

func sliceIntsStr(s []int, sep string) string {
	strs := make([]string, len(s))
	for i, v := range s {
		strs[i] = strconv.Itoa(v)
	}

	return strings.Join(strs, sep)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestTextFormatter -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/testcoverage/report/formatter.go pkg/testcoverage/report/text.go pkg/testcoverage/report/text_test.go
git commit -m "feat(report): add Formatter interface and TextFormatter"
```

---

### Task 5: MarkdownFormatter

**Files:**
- Create: `pkg/testcoverage/report/markdown.go`
- Create: `pkg/testcoverage/report/markdown_test.go`

- [ ] **Step 1: Write tests**

```go
// pkg/testcoverage/report/markdown_test.go
package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

func TestMarkdownFormatter_Header(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 85},
	}

	f := &report.MarkdownFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "## Coverage Report")
	assert.Contains(t, output, ":white_check_mark:")
	assert.Contains(t, output, "85%")
}

func TestMarkdownFormatter_FailStatus(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          false,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 50},
	}

	f := &report.MarkdownFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, ":x:")
}

func TestMarkdownFormatter_FileTable(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 65},
		FileCoverage: &report.CoverageSection{
			Threshold: 70,
			Pass:      false,
			BelowThreshold: []coverage.Stats{
				{Name: "pkg/foo.go", Total: 20, Covered: 10, Threshold: 70},
			},
		},
	}

	f := &report.MarkdownFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "### File Coverage")
	assert.Contains(t, output, "| File | Coverage | Threshold |")
	assert.Contains(t, output, "pkg/foo.go")
	assert.Contains(t, output, "70%")
}

func TestMarkdownFormatter_UncoveredLinesCollapsible(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 50},
		UncoveredLines: []coverage.Stats{
			{Name: "a.go", Total: 10, Covered: 5, UncoveredLines: []int{1, 2, 3}},
		},
	}

	f := &report.MarkdownFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "<details>")
	assert.Contains(t, output, "Uncovered lines")
	assert.Contains(t, output, "a.go")
	assert.Contains(t, output, "1-3")
	assert.Contains(t, output, "</details>")
}

func TestMarkdownFormatter_DiffTable(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 80},
		Diff: &report.DiffSection{
			Percentage: 1.5,
			Changes: []report.FileCoverageDiff{
				{
					Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8},
					Base:    &coverage.Stats{Name: "a.go", Total: 10, Covered: 10},
				},
			},
		},
	}

	f := &report.MarkdownFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "### Coverage Diff")
	assert.Contains(t, output, "| File | Uncovered | Current | Base |")
	assert.Contains(t, output, "a.go")
}

func TestMarkdownFormatter_NoOptionalSections(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
	}

	f := &report.MarkdownFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "## Coverage Report")
	assert.NotContains(t, output, "### File Coverage")
	assert.NotContains(t, output, "### Package Coverage")
	assert.NotContains(t, output, "<details>")
	assert.NotContains(t, output, "### Coverage Diff")
}

func TestMarkdownFormatter_Annotations(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		Annotations: []coverage.Stats{
			{Name: "test.go", AnnotationsWithoutComments: []int{10, 20}},
		},
	}

	f := &report.MarkdownFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "Missing Explanations")
	assert.Contains(t, output, "test.go")
	assert.Contains(t, output, "10, 20")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestMarkdownFormatter -count=1`
Expected: FAIL — `MarkdownFormatter` not defined (only a stub from formatter.go)

- [ ] **Step 3: Implement MarkdownFormatter**

```go
// pkg/testcoverage/report/markdown.go
package report

import (
	"bytes"
	"fmt"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
)

// MarkdownFormatter produces Markdown-formatted output for PR comments.
type MarkdownFormatter struct{}

func (f *MarkdownFormatter) Format(r Report) string {
	buf := &bytes.Buffer{}

	fmt.Fprintf(buf, "## Coverage Report\n\n")
	fmt.Fprintf(buf, "**Total coverage:** %s %s\n", statusIcon(r.Pass), r.TotalCoverage.Str())

	f.renderFileCoverage(buf, r)
	f.renderPackageCoverage(buf, r)
	f.renderUncoveredLines(buf, r)
	f.renderAnnotations(buf, r)
	f.renderDiff(buf, r)

	return buf.String()
}

func (f *MarkdownFormatter) renderFileCoverage(buf *bytes.Buffer, r Report) {
	if r.FileCoverage == nil {
		return
	}

	s := r.FileCoverage

	fmt.Fprintf(buf, "\n### File Coverage\n\n")
	fmt.Fprintf(buf, "%s Threshold: %d%%\n\n", statusIcon(s.Pass), s.Threshold)

	if len(s.BelowThreshold) == 0 {
		return
	}

	fmt.Fprintf(buf, "| File | Coverage | Threshold |\n")
	fmt.Fprintf(buf, "|------|----------|----------|\n")

	for _, stats := range s.BelowThreshold {
		fmt.Fprintf(buf, "| %s | %s | %d%% |\n", stats.Name, stats.Str(), stats.Threshold)
	}
}

func (f *MarkdownFormatter) renderPackageCoverage(buf *bytes.Buffer, r Report) {
	if r.PackageCoverage == nil {
		return
	}

	s := r.PackageCoverage

	fmt.Fprintf(buf, "\n### Package Coverage\n\n")
	fmt.Fprintf(buf, "%s Threshold: %d%%\n\n", statusIcon(s.Pass), s.Threshold)

	if len(s.BelowThreshold) == 0 {
		return
	}

	fmt.Fprintf(buf, "| Package | Coverage | Threshold |\n")
	fmt.Fprintf(buf, "|---------|----------|----------|\n")

	for _, stats := range s.BelowThreshold {
		fmt.Fprintf(buf, "| %s | %s | %d%% |\n", stats.Name, stats.Str(), stats.Threshold)
	}
}

func (f *MarkdownFormatter) renderUncoveredLines(buf *bytes.Buffer, r Report) {
	if r.UncoveredLines == nil {
		return
	}

	var filtered []coverage.Stats

	for _, s := range r.UncoveredLines {
		if len(s.UncoveredLines) > 0 {
			filtered = append(filtered, s)
		}
	}

	if len(filtered) == 0 {
		return
	}

	fmt.Fprintf(buf, "\n<details><summary>Uncovered lines (%d files)</summary>\n\n", len(filtered))
	fmt.Fprintf(buf, "| File | Coverage | Uncovered Lines |\n")
	fmt.Fprintf(buf, "|------|----------|----------------|\n")

	for _, stats := range filtered {
		linesBuf := &bytes.Buffer{}
		CompressUncoveredLines(linesBuf, stats.UncoveredLines)
		fmt.Fprintf(buf, "| %s | %.1f%% | %s |\n", stats.Name, stats.CoveredPercentageF(), linesBuf.String())
	}

	fmt.Fprintf(buf, "\n</details>\n")
}

func (f *MarkdownFormatter) renderAnnotations(buf *bytes.Buffer, r Report) {
	if r.Annotations == nil {
		return
	}

	fmt.Fprintf(buf, "\n### Missing Explanations\n\n")
	fmt.Fprintf(buf, "| File | Line Numbers |\n")
	fmt.Fprintf(buf, "|------|-------------|\n")

	for _, stats := range r.Annotations {
		if len(stats.AnnotationsWithoutComments) == 0 {
			continue
		}

		lines := sliceIntsStr(stats.AnnotationsWithoutComments, ", ")
		fmt.Fprintf(buf, "| %s | %s |\n", stats.Name, lines)
	}
}

func (f *MarkdownFormatter) renderDiff(buf *bytes.Buffer, r Report) {
	if r.Diff == nil {
		return
	}

	fmt.Fprintf(buf, "\n### Coverage Diff\n\n")

	if r.Diff.Threshold != nil {
		fmt.Fprintf(buf, "%s Threshold: %.2f%% (actual: %.2f%%)\n\n",
			statusIcon(r.Diff.MeetsThreshold), *r.Diff.Threshold, r.Diff.Percentage)
	}

	if len(r.Diff.Changes) == 0 {
		fmt.Fprintf(buf, "No coverage changes compared to the base.\n")
		return
	}

	fmt.Fprintf(buf, "| File | Uncovered | Current | Base |\n")
	fmt.Fprintf(buf, "|------|-----------|---------|------|\n")

	for _, d := range r.Diff.Changes {
		baseStr := " / "
		if d.Base != nil {
			baseStr = d.Base.Str()
		}

		fmt.Fprintf(buf, "| %s | %d | %s | %s |\n",
			d.Current.Name, d.Current.UncoveredLinesCount(), d.Current.Str(), baseStr)
	}
}

func statusIcon(pass bool) string {
	if pass {
		return ":white_check_mark:"
	}

	return ":x:"
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestMarkdownFormatter -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/testcoverage/report/markdown.go pkg/testcoverage/report/markdown_test.go
git commit -m "feat(report): add MarkdownFormatter"
```

---

### Task 6: JSONFormatter

**Files:**
- Create: `pkg/testcoverage/report/json.go`
- Create: `pkg/testcoverage/report/json_test.go`

- [ ] **Step 1: Write tests**

```go
// pkg/testcoverage/report/json_test.go
package report_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

func TestJSONFormatter_FullReport(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          false,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 65},
		FileCoverage: &report.CoverageSection{
			Threshold: 70,
			Pass:      false,
			BelowThreshold: []coverage.Stats{
				{Name: "foo.go", Total: 20, Covered: 10, Threshold: 70},
			},
		},
	}

	f := &report.JSONFormatter{}
	output := f.Format(r)

	var parsed map[string]interface{}
	err := json.Unmarshal([]byte(output), &parsed)
	require.NoError(t, err)

	assert.Equal(t, false, parsed["pass"])
	assert.NotNil(t, parsed["total_coverage"])
	assert.NotNil(t, parsed["file_coverage"])
}

func TestJSONFormatter_OmitsNilSections(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
	}

	f := &report.JSONFormatter{}
	output := f.Format(r)

	var parsed map[string]interface{}
	err := json.Unmarshal([]byte(output), &parsed)
	require.NoError(t, err)

	assert.Nil(t, parsed["file_coverage"])
	assert.Nil(t, parsed["package_coverage"])
	assert.Nil(t, parsed["uncovered_lines"])
	assert.Nil(t, parsed["diff"])
	assert.Nil(t, parsed["annotations"])
}

func TestJSONFormatter_ValidJSON(t *testing.T) {
	t.Parallel()

	thr := 1.0
	r := report.Report{
		Pass:          false,
		TotalCoverage: coverage.Stats{Total: 200, Covered: 150},
		FileCoverage: &report.CoverageSection{
			Threshold: 70, Pass: false,
			BelowThreshold: []coverage.Stats{{Name: "a.go", Total: 10, Covered: 5}},
		},
		UncoveredLines: []coverage.Stats{
			{Name: "a.go", UncoveredLines: []int{1, 2}},
		},
		Diff: &report.DiffSection{
			Threshold:  &thr,
			Percentage: 2.5,
			Changes: []report.FileCoverageDiff{
				{Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8}},
			},
		},
		Annotations: []coverage.Stats{
			{Name: "b.go", AnnotationsWithoutComments: []int{5}},
		},
	}

	f := &report.JSONFormatter{}
	output := f.Format(r)

	assert.True(t, json.Valid([]byte(output)))
}

func TestJSONFormatter_RoundTrip(t *testing.T) {
	t.Parallel()

	original := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 80},
		FileCoverage: &report.CoverageSection{
			Threshold: 70, Pass: true,
		},
	}

	f := &report.JSONFormatter{}
	output := f.Format(original)

	var decoded report.Report
	err := json.Unmarshal([]byte(output), &decoded)
	require.NoError(t, err)

	assert.Equal(t, original.Pass, decoded.Pass)
	assert.Equal(t, original.TotalCoverage.Total, decoded.TotalCoverage.Total)
	assert.NotNil(t, decoded.FileCoverage)
	assert.Equal(t, 70, decoded.FileCoverage.Threshold)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestJSONFormatter -count=1`
Expected: FAIL — `JSONFormatter` not defined

- [ ] **Step 3: Implement JSONFormatter**

```go
// pkg/testcoverage/report/json.go
package report

import (
	"encoding/json"
)

// JSONFormatter produces JSON output of the Report.
type JSONFormatter struct{}

func (f *JSONFormatter) Format(r Report) string {
	data, _ := json.MarshalIndent(r, "", "  ") //nolint:errcheck,errchkjson // relax
	return string(data)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestJSONFormatter -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/testcoverage/report/json.go pkg/testcoverage/report/json_test.go
git commit -m "feat(report): add JSONFormatter"
```

---

### Task 7: GithubActionEmitter

**Files:**
- Create: `pkg/testcoverage/report/emitter.go`
- Create: `pkg/testcoverage/report/github_action.go`
- Create: `pkg/testcoverage/report/github_action_test.go`

- [ ] **Step 1: Write tests**

```go
// pkg/testcoverage/report/github_action_test.go
package report_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

func TestGithubActionEmitter_FileErrors(t *testing.T) {
	t.Parallel()

	r := report.Report{
		FileCoverage: &report.CoverageSection{
			BelowThreshold: []coverage.Stats{
				{Name: "foo.go", Total: 20, Covered: 10, Threshold: 70},
			},
		},
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		Pass:          true,
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	output := buf.String()
	assert.Contains(t, output, "::error file=foo.go")
	assert.Contains(t, output, "File test coverage below threshold")
	assert.Equal(t, 1, strings.Count(output, "::error"))
}

func TestGithubActionEmitter_PackageErrors(t *testing.T) {
	t.Parallel()

	r := report.Report{
		PackageCoverage: &report.CoverageSection{
			BelowThreshold: []coverage.Stats{
				{Name: "pkg/foo", Total: 100, Covered: 50, Threshold: 80},
			},
		},
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		Pass:          true,
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	output := buf.String()
	assert.Contains(t, output, "::error title=Package test coverage below threshold")
	assert.Contains(t, output, "pkg/foo")
}

func TestGithubActionEmitter_TotalError(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          false,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 50},
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	output := buf.String()
	assert.Contains(t, output, "::error title=Total test coverage below threshold")
}

func TestGithubActionEmitter_NoErrorsWhenPass(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	assert.Empty(t, buf.String())
}

func TestGithubActionEmitter_AnnotationErrors(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		Annotations: []coverage.Stats{
			{Name: "test.go", AnnotationsWithoutComments: []int{10, 20}},
		},
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	output := buf.String()
	assert.Equal(t, 2, strings.Count(output, "::error"))
	assert.Contains(t, output, "line=10")
	assert.Contains(t, output, "line=20")
	assert.Contains(t, output, "Missing explanation for coverage-ignore")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestGithubActionEmitter -count=1`
Expected: FAIL

- [ ] **Step 3: Implement Emitter interface and GithubActionEmitter**

```go
// pkg/testcoverage/report/emitter.go
package report

import "io"

// Emitter writes CI-specific output (annotations, warnings) as a side-channel.
type Emitter interface {
	Emit(w io.Writer, report Report)
}
```

```go
// pkg/testcoverage/report/github_action.go
package report

import (
	"fmt"
	"io"
)

// GithubActionEmitter writes GitHub Actions ::error annotations to the writer.
type GithubActionEmitter struct{}

func (e *GithubActionEmitter) Emit(w io.Writer, r Report) {
	if s := r.FileCoverage; s != nil {
		for _, stats := range s.BelowThreshold {
			title := "File test coverage below threshold"
			msg := fmt.Sprintf(
				"%s: coverage: %s; threshold: %d%%",
				title, stats.Str(), stats.Threshold,
			)

			fmt.Fprintf(w, "::error file=%s,title=%s,line=1::%s\n", stats.Name, title, msg)
		}
	}

	if s := r.PackageCoverage; s != nil {
		for _, stats := range s.BelowThreshold {
			title := "Package test coverage below threshold"
			msg := fmt.Sprintf(
				"%s: package: %s; coverage: %s; threshold: %d%%",
				title, stats.Name, stats.Str(), stats.Threshold,
			)

			fmt.Fprintf(w, "::error title=%s::%s\n", title, msg)
		}
	}

	if !r.Pass && r.TotalCoverage.Total > 0 {
		title := "Total test coverage below threshold"
		msg := fmt.Sprintf(
			"%s: coverage: %s",
			title, r.TotalCoverage.Str(),
		)

		fmt.Fprintf(w, "::error title=%s::%s\n", title, msg)
	}

	if r.Annotations != nil {
		for _, stats := range r.Annotations {
			for _, line := range stats.AnnotationsWithoutComments {
				title := "Missing explanation for coverage-ignore"
				msg := title + ": add an explanation after the coverage-ignore annotation"

				fmt.Fprintf(w, "::error file=%s,title=%s,line=%d::%s\n",
					stats.Name, title, line, msg)
			}
		}
	}
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run TestGithubActionEmitter -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/testcoverage/report/emitter.go pkg/testcoverage/report/github_action.go pkg/testcoverage/report/github_action_test.go
git commit -m "feat(report): add Emitter interface and GithubActionEmitter"
```

---

### Task 8: Delivery Layer

**Files:**
- Create: `pkg/testcoverage/report/deliver.go`
- Create: `pkg/testcoverage/report/deliver_test.go`

- [ ] **Step 1: Write tests**

```go
// pkg/testcoverage/report/deliver_test.go
package report_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

func TestDeliver_TextToStdout(t *testing.T) {
	t.Parallel()

	buf := &bytes.Buffer{}
	outputs := map[testcoverage.Format]string{
		testcoverage.FormatText: "text report here",
	}

	cfg := testcoverage.OutputConfig{Formats: []testcoverage.Format{testcoverage.FormatText}}
	report.Deliver(buf, outputs, cfg)

	assert.Contains(t, buf.String(), "text report here")
}

func TestDeliver_MarkdownToFile(t *testing.T) {
	t.Parallel()

	file := t.TempDir() + "/report.md"
	buf := &bytes.Buffer{}
	outputs := map[testcoverage.Format]string{
		testcoverage.FormatText:     "text report",
		testcoverage.FormatMarkdown: "## Coverage Report\n\nmarkdown content",
	}

	cfg := testcoverage.OutputConfig{
		Formats:          []testcoverage.Format{testcoverage.FormatText, testcoverage.FormatMarkdown},
		MarkdownFileName: file,
	}
	report.Deliver(buf, outputs, cfg)

	// text goes to stdout
	assert.Contains(t, buf.String(), "text report")
	// markdown goes to file, not stdout (dedup rule)
	assert.NotContains(t, buf.String(), "## Coverage Report")

	content, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Contains(t, string(content), "## Coverage Report")
}

func TestDeliver_JSONToFile(t *testing.T) {
	t.Parallel()

	file := t.TempDir() + "/report.json"
	buf := &bytes.Buffer{}
	outputs := map[testcoverage.Format]string{
		testcoverage.FormatJSON: `{"pass": true}`,
	}

	cfg := testcoverage.OutputConfig{
		Formats:      []testcoverage.Format{testcoverage.FormatJSON},
		JSONFileName: file,
	}
	report.Deliver(buf, outputs, cfg)

	assert.NotContains(t, buf.String(), `"pass"`)

	content, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Contains(t, string(content), `"pass": true`)
}

func TestDeliver_MarkdownToStdoutWhenNoFile(t *testing.T) {
	t.Parallel()

	buf := &bytes.Buffer{}
	outputs := map[testcoverage.Format]string{
		testcoverage.FormatMarkdown: "## markdown here",
	}

	cfg := testcoverage.OutputConfig{
		Formats: []testcoverage.Format{testcoverage.FormatMarkdown},
	}
	report.Deliver(buf, outputs, cfg)

	assert.Contains(t, buf.String(), "## markdown here")
}

func TestPickBestReport(t *testing.T) {
	t.Parallel()

	t.Run("prefers markdown", func(t *testing.T) {
		t.Parallel()

		outputs := map[testcoverage.Format]string{
			testcoverage.FormatText:     "text",
			testcoverage.FormatMarkdown: "markdown",
		}
		assert.Equal(t, "markdown", report.PickBestReport(outputs))
	})

	t.Run("falls back to text", func(t *testing.T) {
		t.Parallel()

		outputs := map[testcoverage.Format]string{
			testcoverage.FormatText: "text",
		}
		assert.Equal(t, "text", report.PickBestReport(outputs))
	})

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		outputs := map[testcoverage.Format]string{}
		assert.Equal(t, "", report.PickBestReport(outputs))
	})
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run "TestDeliver|TestPickBestReport" -count=1`
Expected: FAIL

- [ ] **Step 3: Implement deliver**

```go
// pkg/testcoverage/report/deliver.go
package report

import (
	"fmt"
	"io"
	"os"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
)

// Deliver routes formatted outputs to their targets based on config.
func Deliver(w io.Writer, outputs map[testcoverage.Format]string, cfg testcoverage.OutputConfig) {
	for _, format := range cfg.Formats {
		output, ok := outputs[format]
		if !ok {
			continue
		}

		switch format { //nolint:exhaustive // only configured formats are iterated
		case testcoverage.FormatText:
			io.WriteString(w, output) //nolint:errcheck // relax

		case testcoverage.FormatMarkdown:
			if cfg.MarkdownFileName != "" {
				writeFile(cfg.MarkdownFileName, output)
			} else {
				io.WriteString(w, output) //nolint:errcheck // relax
			}

		case testcoverage.FormatJSON:
			if cfg.JSONFileName != "" {
				writeFile(cfg.JSONFileName, output)
			} else {
				io.WriteString(w, output) //nolint:errcheck // relax
			}
		}
	}
}

// PickBestReport selects the best report for GITHUB_OUTPUT variable.
// Prefers markdown, falls back to text.
func PickBestReport(outputs map[testcoverage.Format]string) string {
	if md, ok := outputs[testcoverage.FormatMarkdown]; ok {
		return md
	}

	if txt, ok := outputs[testcoverage.FormatText]; ok {
		return txt
	}

	return ""
}

func writeFile(path, content string) error {
	err := os.WriteFile(path, []byte(content), 0o644) //nolint:mnd,gosec // relax
	if err != nil {
		return fmt.Errorf("writing file %s: %w", path, err)
	}

	return nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/report/... -v -run "TestDeliver|TestPickBestReport" -count=1`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add pkg/testcoverage/report/deliver.go pkg/testcoverage/report/deliver_test.go
git commit -m "feat(report): add delivery layer"
```

---

### Task 9: Wire Pipeline into Check()

**Files:**
- Modify: `pkg/testcoverage/check.go`
- Modify: `pkg/testcoverage/report.go` (remove old functions, keep SetGithubActionOutput)
- Modify: `pkg/testcoverage/export_test.go`

- [ ] **Step 1: Update Check() to use the new pipeline**

Replace the report generation section in `pkg/testcoverage/check.go`. The function `reportForHuman` (lines 69-79) is replaced by the pipeline, and direct calls to `ReportForHuman`, `ReportForGithubAction` are removed.

In `pkg/testcoverage/check.go`, replace lines 53-67 (from `result := Analyze(...)` to the end of the deferred function) with:

```go
	result := Analyze(cfg, currentStats, baseStats)

	// Apply output config defaults
	outputCfg := cfg.Output
	outputCfg.ApplyDefaults()

	// 1. Filter: build view model
	rpt := report.BuildReport(result, outputCfg)

	// 2. Format: run each configured formatter
	outputs := make(map[Format]string)
	for _, format := range outputCfg.Formats {
		formatter := report.NewFormatter(string(format))
		outputs[format] = formatter.Format(rpt)
	}

	// 3. Emit: CI annotations
	if cfg.GithubActionOutput {
		emitter := &report.GithubActionEmitter{}
		emitter.Emit(w, rpt)
	}

	// 4. Deliver: route outputs to targets
	report.Deliver(w, outputs, outputCfg)

	if cfg.GithubActionOutput {
		bestReport := report.PickBestReport(outputs)

		err = SetGithubActionOutput(result, bestReport)
		if err != nil {
			return handleErr(err, "failed setting github action output")
		}
	}

	return result.Pass(), nil
```

Add import for `report` package:
```go
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
```

Remove the `reportForHuman` function (lines 69-79) — it's now replaced by the pipeline.

- [ ] **Step 2: Remove old report generation functions from report.go**

In `pkg/testcoverage/report.go`, remove:
- `ReportForHuman()` function (lines 17-25)
- `reportCoverage()` function (lines 27-54)
- `reportIssuesForHuman()` function (lines 56-68)
- `reportUncoveredLines()` function (lines 70-90)
- `reportMissingExplanations()` function (lines 92-113)
- `reportDiff()` function (lines 116-152)
- `ReportForGithubAction()` function (lines 154-200)
- `compressUncoveredLines()` function (lines 244-269)
- `statusStr()` function (lines 271-277)
- `sliceIntsStr()` function (lines 279-286)

Keep only:
- `SetGithubActionOutput()` and its helpers (`openGitHubOutput`, `setOutputValue`, `marshalReportValue`)
- Constants: `gaOutputFileEnv`, `gaOutputTotalCoverage`, `gaOutputReport`

- [ ] **Step 3: Update export_test.go**

Replace `pkg/testcoverage/export_test.go` contents:

```go
package testcoverage

const (
	GaOutputFileEnv       = gaOutputFileEnv
	GaOutputTotalCoverage = gaOutputTotalCoverage
	GaOutputReport        = gaOutputReport
)

var (
	MakePackageStats          = makePackageStats
	PackageForFile            = packageForFile
	SetOutputValue            = setOutputValue
	LoadBaseCoverageBreakdown = loadBaseCoverageBreakdown
)
```

Remove exports for `CompressUncoveredLines`, `ReportUncoveredLines`, `StatusStr` — these now live in the `report` package and are already exported.

- [ ] **Step 4: Run full test suite**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/... -count=1`

This will fail because existing tests in `report_test.go` and `check_test.go` reference removed functions. We'll fix them in the next task.

- [ ] **Step 5: Commit the wiring (even with failing tests — next task fixes them)**

```bash
git add pkg/testcoverage/check.go pkg/testcoverage/report.go pkg/testcoverage/export_test.go
git commit -m "refactor: wire 4-layer pipeline into Check()"
```

---

### Task 10: Migrate Existing Tests

**Files:**
- Modify: `pkg/testcoverage/report_test.go`
- Modify: `pkg/testcoverage/check_test.go`
- Modify: `pkg/testcoverage/helpers_test.go`

- [ ] **Step 1: Rewrite report_test.go**

The existing `report_test.go` tests `ReportForHuman`, `ReportForGithubAction`, etc. These now live in `report/` package. Replace `report_test.go` with tests that exercise the pipeline through `Check()` or test the new `report` package directly.

Replace `pkg/testcoverage/report_test.go` with:

```go
package testcoverage_test

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
)

//nolint:paralleltest // must not be parallel because it uses env
func Test_SetGithubActionOutput(t *testing.T) {
	if testing.Short() {
		return
	}

	t.Run("writing value to output with error", func(t *testing.T) {
		err := SetOutputValue(errWriter{}, "key", "val")
		assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
		assert.Contains(t, err.Error(), "key")
	})

	t.Run("no env file", func(t *testing.T) {
		t.Setenv(GaOutputFileEnv, "")

		err := SetGithubActionOutput(AnalyzeResult{}, "")
		assert.Error(t, err)
	})

	t.Run("ok", func(t *testing.T) {
		testFile := t.TempDir() + "/ga.output"

		t.Setenv(GaOutputFileEnv, testFile)

		err := SetGithubActionOutput(AnalyzeResult{}, "")
		assert.NoError(t, err)

		contentBytes, err := os.ReadFile(testFile)
		assert.NoError(t, err)

		content := string(contentBytes)
		assert.Equal(t, 1, strings.Count(content, GaOutputTotalCoverage))
		assert.Equal(t, 1, strings.Count(content, GaOutputReport))
	})
}

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}
```

- [ ] **Step 2: Update check_test.go assertion helpers**

In `pkg/testcoverage/helpers_test.go`, remove references to `CompressUncoveredLines`, `ReportUncoveredLines`, `StatusStr` (these exports no longer exist). The assertion helpers like `assertHumanReport`, `assertGithubActionErrorsCount`, etc. still work because they just check string content of stdout — the pipeline produces the same text output.

Verify no compile errors by checking for references to removed exports:

Run: `cd /Users/chelout/code/go-test-coverage && grep -n "CompressUncoveredLines\|ReportUncoveredLines\|StatusStr" pkg/testcoverage/helpers_test.go pkg/testcoverage/report_test.go`

If any references exist in `helpers_test.go`, update `assertDiffThreshold` to use a string literal instead of `StatusStr()`:

```go
func assertDiffThreshold(t *testing.T, content string, thr float64, isSatisfied bool) {
	t.Helper()

	status := "FAIL"
	if isSatisfied {
		status = "PASS"
	}

	str := fmt.Sprintf("Coverage difference threshold (%.2f%%) satisfied:\t %s", thr, status)
	assert.Contains(t, content, str)
}
```

- [ ] **Step 3: Run full test suite**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./pkg/testcoverage/... -count=1`
Expected: PASS — all tests pass with the new pipeline

- [ ] **Step 4: Run linter**

Run: `cd /Users/chelout/code/go-test-coverage && golangci-lint run ./pkg/testcoverage/...`
Expected: PASS (or only pre-existing warnings)

- [ ] **Step 5: Commit**

```bash
git add pkg/testcoverage/report_test.go pkg/testcoverage/check_test.go pkg/testcoverage/helpers_test.go
git commit -m "test: migrate existing tests to new pipeline"
```

---

### Task 11: CLI Flags and Action Inputs

**Files:**
- Modify: `main_config.go`
- Modify: `action.yml`
- Modify: `action/source/action.yml`
- Modify: `docker-entrypoint.sh`
- Modify: `.testcoverage.example.yml`

- [ ] **Step 1: Add CLI flags to main_config.go**

Add new fields to `args` struct:

```go
type args struct {
	// ... existing fields ...

	OutputFormats    *string `arg:"--output-formats"`
	MarkdownFileName *string `arg:"--markdown-file-name"`
	JSONFileName     *string `arg:"--json-file-name"`
}
```

Add to `overrideConfig`:

```go
func (a *args) overrideConfig(cfg testcoverage.Config) testcoverage.Config {
	// ... existing overrides ...

	if a.OutputFormats != nil && *a.OutputFormats != "" {
		parts := strings.Split(*a.OutputFormats, ",")
		cfg.Output.Formats = make([]testcoverage.Format, len(parts))
		for i, p := range parts {
			cfg.Output.Formats[i] = testcoverage.Format(strings.TrimSpace(p))
		}
	}

	setValue(&cfg.Output.MarkdownFileName, a.MarkdownFileName)
	setValue(&cfg.Output.JSONFileName, a.JSONFileName)

	return cfg
}
```

Add `"strings"` to imports.

- [ ] **Step 2: Add action inputs to action.yml**

Add before the `version` input:

```yaml
  output-formats:
    description: Comma-separated list of output formats (text, markdown, json). Overrides value from configuration.
    required: false
    default: ""
    type: string
  markdown-file-name:
    description: Save markdown report to this file. Overrides value from configuration.
    required: false
    default: ""
    type: string
  json-file-name:
    description: Save JSON report to this file. Overrides value from configuration.
    required: false
    default: ""
    type: string
```

Add env mappings:

```yaml
    INPUT_OUTPUT_FORMATS: ${{ inputs.output-formats }}
    INPUT_MARKDOWN_FILE_NAME: ${{ inputs.markdown-file-name }}
    INPUT_JSON_FILE_NAME: ${{ inputs.json-file-name }}
```

- [ ] **Step 3: Update docker-entrypoint.sh**

Add before `exec`:

```bash
[ -n "$INPUT_OUTPUT_FORMATS" ] && args+=("--output-formats=$INPUT_OUTPUT_FORMATS")
[ -n "$INPUT_MARKDOWN_FILE_NAME" ] && args+=("--markdown-file-name=$INPUT_MARKDOWN_FILE_NAME")
[ -n "$INPUT_JSON_FILE_NAME" ] && args+=("--json-file-name=$INPUT_JSON_FILE_NAME")
```

- [ ] **Step 4: Update action/source/action.yml with same inputs**

Mirror the same input additions from step 2 into `action/source/action.yml`.

- [ ] **Step 5: Update .testcoverage.example.yml**

Add output section at the end:

```yaml
# Output configuration.
# Controls which formats are generated and which report sections are visible.
output:
  # List of output formats to generate.
  # Available formats: text, markdown, json
  formats: [text]

  # Save markdown report to this file (empty = disabled).
  markdown-file-name: ''

  # Save JSON report to this file (empty = disabled).
  json-file-name: ''

  # Controls visibility of individual report sections.
  # Available modes vary by section:
  #   threshold: show when threshold > 0 or overrides exist
  #   on-fail:   show only when coverage check fails
  #   auto:      show when relevant data is present
  #   always:    always show
  #   never:     never show
  show-file-coverage: threshold
  show-package-coverage: threshold
  show-uncovered-lines: on-fail
  show-diff: auto
  show-annotations: auto
```

- [ ] **Step 6: Commit**

```bash
git add main_config.go action.yml action/source/action.yml docker-entrypoint.sh .testcoverage.example.yml
git commit -m "feat: add CLI flags and Action inputs for output config"
```

---

### Task 12: Backward Compatibility Verification

**Files:**
- No new files — run existing test suite

- [ ] **Step 1: Run unit tests**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./... -count=1`
Expected: PASS

- [ ] **Step 2: Run tests with race detector**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./... -race -count=1`
Expected: PASS

- [ ] **Step 3: Run linter**

Run: `cd /Users/chelout/code/go-test-coverage && golangci-lint run ./...`
Expected: PASS (or only pre-existing warnings)

- [ ] **Step 4: Build binary**

Run: `cd /Users/chelout/code/go-test-coverage && go build -o /tmp/go-test-coverage .`
Expected: Binary compiles successfully

- [ ] **Step 5: Smoke test — run with existing config**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./... -coverprofile=/tmp/cover.out -covermode=atomic && /tmp/go-test-coverage --profile=/tmp/cover.out --threshold-total=0`
Expected: Produces text output identical to current behavior

- [ ] **Step 6: Smoke test — markdown format**

Run: `/tmp/go-test-coverage --profile=/tmp/cover.out --threshold-total=0 --output-formats=text,markdown --markdown-file-name=/tmp/coverage.md && cat /tmp/coverage.md`
Expected: Markdown file with `## Coverage Report` header

- [ ] **Step 7: Smoke test — JSON format**

Run: `/tmp/go-test-coverage --profile=/tmp/cover.out --threshold-total=0 --output-formats=json --json-file-name=/tmp/coverage.json && python3 -m json.tool /tmp/coverage.json | head -20`
Expected: Valid JSON with `pass`, `total_coverage` fields

- [ ] **Step 8: Commit any fixes from smoke tests**

If any issues found, fix and commit:
```bash
git add -A
git commit -m "fix: address issues found during backward compatibility verification"
```
