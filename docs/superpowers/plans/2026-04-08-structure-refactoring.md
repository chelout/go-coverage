# Structure Refactoring Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Clean up duplicated types, misplaced functions, dead re-exports, IDE files in git, and non-standard binary layout.

**Architecture:** Six targeted refactoring changes applied in dependency order. No behavioral changes — all existing tests must continue to pass.

**Tech Stack:** Go 1.26, testify, go-arg

---

### Task 1: Add `FileCoverageDiff` to `coverage/types.go`

**Files:**
- Modify: `pkg/testcoverage/coverage/types.go`

- [ ] **Step 1: Add `FileCoverageDiff` type to `coverage/types.go`**

Add the canonical type at the end of the file, before the `StatsSerialize` function:

```go
// FileCoverageDiff holds per-file coverage difference between current and base.
type FileCoverageDiff struct {
	Current Stats  `json:"current"`
	Base    *Stats `json:"base,omitempty"`
}
```

- [ ] **Step 2: Run tests to verify nothing is broken**

Run: `go test ./pkg/testcoverage/coverage/... -v -count=1`
Expected: PASS (adding a type breaks nothing)

- [ ] **Step 3: Commit**

```bash
git add pkg/testcoverage/coverage/types.go
git commit -m "feat(coverage): add canonical FileCoverageDiff type"
```

---

### Task 2: Migrate `report/` to use `coverage.FileCoverageDiff`

**Files:**
- Modify: `pkg/testcoverage/report/report.go`
- Modify: `pkg/testcoverage/report/input.go`
- Modify: `pkg/testcoverage/report/build.go`
- Modify: `pkg/testcoverage/report/text.go:147`
- Modify: `pkg/testcoverage/report/build_test.go`
- Modify: `pkg/testcoverage/report/json_test.go`
- Modify: `pkg/testcoverage/report/markdown_test.go`
- Modify: `pkg/testcoverage/report/text_test.go`

- [ ] **Step 1: Update `report/report.go` — remove `FileCoverageDiff`, use `coverage.FileCoverageDiff`**

Replace the `DiffSection` struct and remove the `FileCoverageDiff` type entirely. The full new content for `report.go`:

```go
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
	Threshold      *float64                  `json:"threshold,omitempty"`
	MeetsThreshold bool                      `json:"meets_threshold"`
	Percentage     float64                   `json:"percentage"`
	Changes        []coverage.FileCoverageDiff `json:"changes,omitempty"`
}
```

- [ ] **Step 2: Update `report/input.go` — remove `InputFileCoverageDiff`, use `coverage.FileCoverageDiff`**

Replace the full content:

```go
package report

import "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"

// BuildInput contains all the data needed to build a report.
// This replaces the direct dependency on testcoverage.AnalyzeResult.
type BuildInput struct {
	Pass                         bool
	PassCoverage                 bool
	TotalStats                   coverage.Stats
	FileThreshold                int
	PackageThreshold             int
	HasFileOverrides             bool
	HasPackageOverrides          bool
	FilesBelowThreshold          []coverage.Stats
	PackagesBelowThreshold       []coverage.Stats
	FilesWithUncoveredLines      []coverage.Stats
	FilesWithMissingExplanations []coverage.Stats
	HasBaseBreakdown             bool
	DiffThreshold                *float64
	MeetsDiffThreshold           bool
	DiffPercentage               float64
	Diff                         []coverage.FileCoverageDiff
}
```

- [ ] **Step 3: Update `report/build.go` — remove type conversion loop**

In the `BuildReport` function, replace the diff-handling block (lines 33-44):

```go
	if shouldShowDiff(input, cfg) {
		r.Diff = &DiffSection{
			Threshold:      input.DiffThreshold,
			MeetsThreshold: input.MeetsDiffThreshold,
			Percentage:     input.DiffPercentage,
			Changes:        input.Diff,
		}
	}
```

- [ ] **Step 4: Update `report/text.go` — change `totalLinesMissing` signature**

At line 147, change the parameter type from `[]FileCoverageDiff` to `[]coverage.FileCoverageDiff`:

```go
func totalLinesMissing(changes []coverage.FileCoverageDiff) int {
	r := 0
	for _, d := range changes {
		r += d.Current.UncoveredLinesCount()
	}

	return r
}
```

- [ ] **Step 5: Update `report/build_test.go` — replace `report.InputFileCoverageDiff` with `coverage.FileCoverageDiff`**

At line 120, change:

```go
		Diff: []coverage.FileCoverageDiff{
			{Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8}},
		},
```

- [ ] **Step 6: Update `report/json_test.go` — replace `report.FileCoverageDiff` with `coverage.FileCoverageDiff`**

At line 80, change:

```go
			Changes: []coverage.FileCoverageDiff{
				{Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8}},
			},
```

- [ ] **Step 7: Update `report/markdown_test.go` — replace `report.FileCoverageDiff` with `coverage.FileCoverageDiff`**

At line 92, change:

```go
			Changes: []coverage.FileCoverageDiff{
				{
					Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8},
					Base:    &coverage.Stats{Name: "a.go", Total: 10, Covered: 10},
				},
			},
```

- [ ] **Step 8: Update `report/text_test.go` — replace `report.FileCoverageDiff` with `coverage.FileCoverageDiff`**

At line 103, change:

```go
			Changes: []coverage.FileCoverageDiff{
				{
					Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8},
					Base:    &coverage.Stats{Name: "a.go", Total: 10, Covered: 10},
				},
			},
```

- [ ] **Step 9: Run report tests**

Run: `go test ./pkg/testcoverage/report/... -v -count=1`
Expected: PASS

- [ ] **Step 10: Commit**

```bash
git add pkg/testcoverage/report/
git commit -m "refactor(report): use coverage.FileCoverageDiff instead of local types"
```

---

### Task 3: Migrate `testcoverage/` to use `coverage.FileCoverageDiff`

**Files:**
- Modify: `pkg/testcoverage/types.go`
- Modify: `pkg/testcoverage/check.go`

- [ ] **Step 1: Update `types.go` — remove `FileCoverageDiff`, use `coverage.FileCoverageDiff`**

Remove the `FileCoverageDiff` struct definition (lines 104-107). Update `AnalyzeResult.Diff` field type from `[]FileCoverageDiff` to `[]coverage.FileCoverageDiff`. Update `calculateStatsDiff` return type and internal usage. Update `TotalLinesMissingCoverage` parameter type.

The affected section of `types.go` (lines 12-153) becomes:

In the `AnalyzeResult` struct, change line 21:
```go
	Diff                         []coverage.FileCoverageDiff
```

Replace `calculateStatsDiff` (lines 109-130):
```go
func calculateStatsDiff(current, base []coverage.Stats) []coverage.FileCoverageDiff {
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
```

Replace `TotalLinesMissingCoverage` (lines 132-139):
```go
func TotalLinesMissingCoverage(diff []coverage.FileCoverageDiff) int {
	r := 0
	for _, d := range diff {
		r += d.Current.UncoveredLinesCount()
	}

	return r
}
```

Remove the old `FileCoverageDiff` type definition (lines 104-107) entirely.

- [ ] **Step 2: Update `check.go` — simplify `buildInput()` to pass `Diff` directly**

Replace the `buildInput` function (lines 95-119):

```go
func buildInput(result AnalyzeResult) report.BuildInput {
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

Also update the `outputs` map type in `Check()` on line 67, since `Format` alias will be removed later. For now, leave it as `map[Format]string` — it still compiles because the alias is still present. This will be updated in Task 5.

- [ ] **Step 3: Run all tests**

Run: `go test ./pkg/testcoverage/... -v -count=1`
Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add pkg/testcoverage/types.go pkg/testcoverage/check.go
git commit -m "refactor: use coverage.FileCoverageDiff throughout testcoverage package"
```

---

### Task 4: Move `SetGithubActionOutput` to `report/`

**Files:**
- Create: `pkg/testcoverage/report/github_output.go`
- Create: `pkg/testcoverage/report/github_output_test.go`
- Delete: `pkg/testcoverage/report.go`
- Delete: `pkg/testcoverage/report_test.go`
- Modify: `pkg/testcoverage/export_test.go`
- Modify: `pkg/testcoverage/check.go`

- [ ] **Step 1: Create `report/github_output.go`**

Create the file with simplified signature (accepts `int` instead of `AnalyzeResult`):

```go
package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

const (
	gaOutputFileEnv       = "GITHUB_OUTPUT"
	gaOutputTotalCoverage = "total-coverage"
	gaOutputReport        = "report"
)

// SetGithubActionOutput writes total coverage and report to the GITHUB_OUTPUT file.
func SetGithubActionOutput(totalCoveragePercent int, bestReport string) error {
	file, err := openGitHubOutput(os.Getenv(gaOutputFileEnv))
	if err != nil {
		return fmt.Errorf("could not open GitHub output file: %w", err)
	}

	totalStr := strconv.Itoa(totalCoveragePercent)

	return errors.Join(
		setOutputValue(file, gaOutputTotalCoverage, totalStr),
		setOutputValue(file, gaOutputReport, marshalReportValue(bestReport)),
		file.Close(),
	)
}

func openGitHubOutput(p string) (io.WriteCloser, error) {
	//nolint:mnd,wrapcheck,gosec // error is wrapped at level above
	return os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
}

func setOutputValue(w io.Writer, name, value string) error {
	data := []byte(fmt.Sprintf("%s=%s\n", name, value))

	_, err := w.Write(data)
	if err != nil {
		return fmt.Errorf("set output for [%s]: %w", name, err)
	}

	return nil
}

func marshalReportValue(s string) string {
	resp, _ := json.Marshal(s) //nolint:errcheck,errchkjson // relax
	return string(resp)
}
```

- [ ] **Step 2: Create `report/github_output_test.go`**

```go
package report_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

//nolint:paralleltest // must not be parallel because it uses env
func Test_SetGithubActionOutput(t *testing.T) {
	if testing.Short() {
		return
	}

	t.Run("no env file", func(t *testing.T) {
		t.Setenv("GITHUB_OUTPUT", "")

		err := report.SetGithubActionOutput(0, "")
		assert.Error(t, err)
	})

	t.Run("ok", func(t *testing.T) {
		testFile := t.TempDir() + "/ga.output"

		t.Setenv("GITHUB_OUTPUT", testFile)

		err := report.SetGithubActionOutput(85, "some-report")
		assert.NoError(t, err)

		contentBytes, err := os.ReadFile(testFile)
		assert.NoError(t, err)

		content := string(contentBytes)
		assert.Equal(t, 1, strings.Count(content, "total-coverage"))
		assert.Equal(t, 1, strings.Count(content, "report"))
		assert.Contains(t, content, "total-coverage=85")
	})
}
```

- [ ] **Step 3: Delete `pkg/testcoverage/report.go`**

Run: `rm pkg/testcoverage/report.go`

- [ ] **Step 4: Delete `pkg/testcoverage/report_test.go`**

Run: `rm pkg/testcoverage/report_test.go`

- [ ] **Step 5: Update `export_test.go` — remove GA-related exports**

Remove the constants and the `SetOutputValue` variable. The remaining content:

```go
package testcoverage

var (
	MakePackageStats          = makePackageStats
	PackageForFile            = packageForFile
	LoadBaseCoverageBreakdown = loadBaseCoverageBreakdown
)
```

- [ ] **Step 6: Update `check.go` — change `SetGithubActionOutput` call**

Replace line 86:

```go
		err = report.SetGithubActionOutput(result.TotalStats.CoveredPercentage(), bestReport)
```

- [ ] **Step 7: Run all tests**

Run: `go test ./pkg/testcoverage/... -v -count=1`
Expected: PASS

- [ ] **Step 8: Commit**

```bash
git add pkg/testcoverage/report/github_output.go pkg/testcoverage/report/github_output_test.go pkg/testcoverage/export_test.go pkg/testcoverage/check.go
git rm pkg/testcoverage/report.go pkg/testcoverage/report_test.go
git commit -m "refactor: move SetGithubActionOutput to report/ with simplified signature"
```

---

### Task 5: Remove re-export aliases from `config.go`

**Files:**
- Modify: `pkg/testcoverage/config.go`
- Modify: `pkg/testcoverage/check.go`

- [ ] **Step 1: Remove type aliases and const re-exports from `config.go`**

Remove lines 20-38 (the type alias block and const re-export block). Also remove the `report` import since `OutputConfig` is used directly in the `Config` struct — but wait, `Config` uses `OutputConfig` which was an alias for `report.OutputConfig`. After removing the alias, change the `Output` field type to `report.OutputConfig` directly. The `report` import stays.

Updated `config.go` (full content):

```go
package testcoverage

import (
	"errors"
	"fmt"
	"os"
	"regexp"

	yaml "gopkg.in/yaml.v3"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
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
	Override               []Override           `yaml:"override,omitempty"`
	Exclude                Exclude              `yaml:"exclude"`
	BreakdownFileName      string              `yaml:"breakdown-file-name"`
	GithubActionOutput     bool                `yaml:"github-action-output"`
	Diff                   Diff                 `yaml:"diff"`
	ForceAnnotationComment bool                `yaml:"force-annotation-comment"`
	Output                 report.OutputConfig  `yaml:"output"`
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

func (c *Config) Validate() error {
	c.Output.ApplyDefaults()

	validateRegexp := func(s string) error {
		_, err := regexp.Compile("(?i)" + s)
		return err //nolint:wrapcheck // error is wrapped at level above
	}

	if c.Profile == "" {
		return ErrCoverageProfileNotSpecified
	}

	if err := c.validateThreshold(); err != nil {
		return err
	}

	for i, pattern := range c.Exclude.Paths {
		if err := validateRegexp(pattern); err != nil {
			return fmt.Errorf("%w for excluded paths element[%d]: %w", ErrRegExpNotValid, i, err)
		}
	}

	for i, o := range c.Override {
		if !inRange(o.Threshold) {
			return fmt.Errorf("override element[%d] %w", i, ErrThresholdNotInRange)
		}

		if err := validateRegexp(o.Path); err != nil {
			return fmt.Errorf("%w for override element[%d]: %w", ErrRegExpNotValid, i, err)
		}
	}

	if err := c.Output.Validate(); err != nil {
		return fmt.Errorf("output config: %w", err)
	}

	return nil
}

func (c Config) validateThreshold() error {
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

func ConfigFromFile(cfg *Config, filename string) error {
	source, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed reading file: %w", err)
	}

	err = yaml.Unmarshal(source, cfg)
	if err != nil {
		return fmt.Errorf("failed parsing config file: %w", err)
	}

	return nil
}

func inRange(t int) bool { return t >= 0 && t <= 100 }
```

- [ ] **Step 2: Update `check.go` — replace `Format` with `report.Format`**

On line 67, change:

```go
	outputs := make(map[report.Format]string)
```

On line 69, the range variable `format` is inferred from `outputCfg.Formats` which is `[]report.Format`, so it needs no change.

On line 71, `outputs[format]` works because `format` is already `report.Format`.

- [ ] **Step 3: Run all tests**

Run: `go test ./pkg/testcoverage/... -v -count=1`
Expected: PASS

- [ ] **Step 4: Commit**

```bash
git add pkg/testcoverage/config.go pkg/testcoverage/check.go
git commit -m "refactor: remove dead re-export aliases from config.go"
```

---

### Task 6: Remove `.idea/` from git tracking

**Files:**
- Untrack: `.idea/` (7 files)

- [ ] **Step 1: Remove `.idea/` from git index**

Run: `git rm -r --cached .idea/`
Expected: lists 7 removed files

- [ ] **Step 2: Commit**

```bash
git commit -m "chore: remove .idea/ from git tracking"
```

---

### Task 7: Move binary to `cmd/go-test-coverage/`

**Files:**
- Move: `main.go` → `cmd/go-test-coverage/main.go`
- Move: `main_config.go` → `cmd/go-test-coverage/main_config.go`
- Move: `main_config_test.go` → `cmd/go-test-coverage/main_config_test.go`
- Modify: `Dockerfile`
- Modify: `Makefile`
- Modify: `action/source/action.yml`

- [ ] **Step 1: Create `cmd/go-test-coverage/` directory and move files**

```bash
mkdir -p cmd/go-test-coverage
git mv main.go cmd/go-test-coverage/main.go
git mv main_config.go cmd/go-test-coverage/main_config.go
git mv main_config_test.go cmd/go-test-coverage/main_config_test.go
```

- [ ] **Step 2: Update `main_config.go` — import `report` directly instead of using re-exported `Format`**

In `cmd/go-test-coverage/main_config.go`, add the `report` import and update the `Format` usage. The import block becomes:

```go
import (
	"fmt"
	"strings"

	"github.com/alexflint/go-arg"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)
```

In the `overrideConfig` method, change lines 47-51:

```go
	if a.OutputFormats != nil && *a.OutputFormats != "" {
		parts := strings.Split(*a.OutputFormats, ",")
		cfg.Output.Formats = make([]report.Format, len(parts))
		for i, p := range parts {
			cfg.Output.Formats[i] = report.Format(strings.TrimSpace(p))
		}
	}
```

- [ ] **Step 3: Update `Dockerfile` — change build path**

On line 15, change:

```dockerfile
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o go-test-coverage ./cmd/go-test-coverage
```

- [ ] **Step 4: Update `Makefile` — change run path**

On line 30, change:

```makefile
	go run ./cmd/go-test-coverage --config=./.github/.testcoverage-local.yml
```

- [ ] **Step 5: Update `action/source/action.yml` — change `go run` path**

On line 115, change the `go run` command:

```yaml
      go run github.com/vladopajic/go-test-coverage/v2/cmd/go-test-coverage@${{ inputs.version }} \
```

- [ ] **Step 6: Run tests for the moved package**

Run: `go test ./cmd/go-test-coverage/... -v -count=1`
Expected: PASS

- [ ] **Step 7: Run full test suite**

Run: `go test ./... -v -count=1 -short`
Expected: PASS

- [ ] **Step 8: Commit**

```bash
git add cmd/go-test-coverage/ Dockerfile Makefile action/source/action.yml
git commit -m "refactor: move binary to cmd/go-test-coverage/"
```

---

### Task 8: Final verification

- [ ] **Step 1: Run full test suite**

Run: `go test -timeout=20s -race -count=1 -failfast -shuffle=on ./...`
Expected: PASS

- [ ] **Step 2: Run linter**

Run: `make lint`
Expected: PASS (or only pre-existing warnings)

- [ ] **Step 3: Verify build**

Run: `go build ./cmd/go-test-coverage`
Expected: produces `go-test-coverage` binary with no errors
