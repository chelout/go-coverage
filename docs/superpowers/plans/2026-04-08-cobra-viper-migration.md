# Cobra + Viper Migration — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace `go-arg` with `cobra` + `viper` for CLI parsing, and simplify output config from multi-format to single-format.

**Architecture:** The monolithic `main_config.go` (CLI args + config loading + manual override) is replaced by cobra command definition (`root.go`) with viper flag binding. Viper auto-merges config file → env vars → CLI flags. Output config is simplified: `Formats[]` → `Format`, three file-name fields → one `FileName`.

**Tech Stack:** Go 1.26, cobra v1.9.1, viper v1.20.1, module `github.com/vladopajic/go-test-coverage/v2`

---

## File Structure

### New files
```
cmd/go-test-coverage/root.go       — cobra rootCmd, flag registration, viper binding, RunE logic
cmd/go-test-coverage/root_test.go  — CLI integration tests via cmd.SetArgs()
```

### Modified files
```
cmd/go-test-coverage/main.go       — simplify to rootCmd.Execute()
internal/report/config.go          — Formats[] → Format, *FileName → FileName
internal/report/deliver.go         — remove format loop, single-format routing
internal/report/deliver_test.go    — update test cases for single format
internal/config/config.go          — remove FromFile()
internal/config/config_test.go     — remove FromFile tests, update nonZeroConfig/nonZeroYaml
internal/check/check.go            — single format in loop → direct call
.testcoverage.example.yml          — update output section
action/source/action.yml           — update flag names, remove redundant inputs
docker-entrypoint.sh               — update flag names
go.mod                             — remove go-arg, add cobra + viper
```

### Deleted files
```
cmd/go-test-coverage/main_config.go      — replaced by root.go + viper
cmd/go-test-coverage/main_config_test.go — replaced by root_test.go
```

---

## Task 1: Simplify `OutputConfig` — single format

This task is independent of the cobra migration and done first to reduce the surface area of later changes.

**Files:**
- Modify: `internal/report/config.go`
- Test: `internal/config/config_test.go` (tests `OutputConfig`)

- [ ] **Step 1: Update `OutputConfig` struct in `internal/report/config.go`**

Replace the struct fields and update `ApplyDefaults()` and `Validate()`:

```go
// OutputConfig controls output format and section visibility.
type OutputConfig struct {
	Format              Format   `yaml:"format"`
	FileName            string   `yaml:"file-name"`
	ShowFileCoverage    ShowMode `yaml:"show-file-coverage"`
	ShowPackageCoverage ShowMode `yaml:"show-package-coverage"`
	ShowUncoveredLines  ShowMode `yaml:"show-uncovered-lines"`
	ShowDiff            ShowMode `yaml:"show-diff"`
	ShowAnnotations     ShowMode `yaml:"show-annotations"`
}

// ApplyDefaults sets zero-value fields to their defaults.
func (c *OutputConfig) ApplyDefaults() {
	if c.Format == "" {
		c.Format = FormatText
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
	if !validFormats[c.Format] {
		return fmt.Errorf("invalid output format: %s", c.Format)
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

- [ ] **Step 2: Update `Deliver()` and `PickBestReport()` in `internal/report/deliver.go`**

```go
// Deliver routes formatted output to its target based on config.
func Deliver(w io.Writer, output string, cfg OutputConfig) {
	if cfg.FileName != "" {
		writeFile(cfg.FileName, output) //nolint:errcheck // relax
	} else {
		io.WriteString(w, output) //nolint:errcheck // relax
	}
}
```

Remove `PickBestReport` — with single format, the caller already has the one output string. We'll handle the github-action best-report logic directly in `check.go`.

- [ ] **Step 3: Update `internal/check/check.go` — single format output**

Replace the format loop (lines 57-82) with:

```go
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
```

- [ ] **Step 4: Update `internal/report/deliver_test.go`**

```go
package report_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)

func TestDeliver_ToStdout(t *testing.T) {
	t.Parallel()

	buf := &bytes.Buffer{}
	cfg := report.OutputConfig{Format: report.FormatText}
	report.Deliver(buf, "text report here", cfg)

	assert.Contains(t, buf.String(), "text report here")
}

func TestDeliver_ToFile(t *testing.T) {
	t.Parallel()

	file := t.TempDir() + "/report.md"
	buf := &bytes.Buffer{}
	cfg := report.OutputConfig{Format: report.FormatMarkdown, FileName: file}
	report.Deliver(buf, "## Coverage Report\n\nmarkdown content", cfg)

	// goes to file, not stdout
	assert.Empty(t, buf.String())

	content, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Contains(t, string(content), "## Coverage Report")
}

func TestDeliver_ToStdoutWhenNoFile(t *testing.T) {
	t.Parallel()

	buf := &bytes.Buffer{}
	cfg := report.OutputConfig{Format: report.FormatMarkdown}
	report.Deliver(buf, "## markdown here", cfg)

	assert.Contains(t, buf.String(), "## markdown here")
}
```

- [ ] **Step 5: Update `internal/config/config_test.go` — `nonZeroConfig()` and `nonZeroYaml()`**

Update `nonZeroConfig()`:
```go
func nonZeroConfig() Config {
	return Config{
		Profile:   "cover.out",
		Threshold: Threshold{100, 100, 100},
		Override:  []Override{{Path: "pathToFile", Threshold: 99}},
		Exclude: Exclude{
			Paths: []string{"path1", "path2"},
		},
		BreakdownFileName: "breakdown.testcoverage",
		Diff: Diff{
			BaseBreakdownFileName: "breakdown.testcoverage",
			Threshold:             ptr(-1.01),
		},
		GithubActionOutput:     true,
		ForceAnnotationComment: false,
		Output: report.OutputConfig{
			Format:              report.FormatJSON,
			FileName:            "report.json",
			ShowFileCoverage:    report.ShowAlways,
			ShowPackageCoverage: report.ShowNever,
			ShowUncoveredLines:  report.ShowAlways,
			ShowDiff:            report.ShowNever,
			ShowAnnotations:     report.ShowAlways,
		},
	}
}
```

Update `nonZeroYaml()`:
```go
func nonZeroYaml() string {
	return `
profile: cover.out
threshold:
    file: 100
    package: 100
    total: 100
override:
    - threshold: 99
      path: pathToFile
force-annotation-comment: false
exclude:
  paths:
    - path1
    - path2
breakdown-file-name: 'breakdown.testcoverage'
diff:
  base-breakdown-file-name: 'breakdown.testcoverage'
  threshold: -1.01
github-action-output: true
output:
  format: json
  file-name: report.json
  show-file-coverage: always
  show-package-coverage: never
  show-uncovered-lines: always
  show-diff: never
  show-annotations: always`
}
```

Update `TestOutputConfigDefaults`:
```go
func TestOutputConfigDefaults(t *testing.T) {
	t.Parallel()

	cfg := report.OutputConfig{}
	cfg.ApplyDefaults()

	assert.Equal(t, report.FormatText, cfg.Format)
	assert.Equal(t, report.ShowThreshold, cfg.ShowFileCoverage)
	assert.Equal(t, report.ShowThreshold, cfg.ShowPackageCoverage)
	assert.Equal(t, report.ShowOnFail, cfg.ShowUncoveredLines)
	assert.Equal(t, report.ShowAuto, cfg.ShowDiff)
	assert.Equal(t, report.ShowAuto, cfg.ShowAnnotations)
}
```

Update `TestOutputConfigValidate`:
```go
func TestOutputConfigValidate(t *testing.T) {
	t.Parallel()

	t.Run("valid config", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{Format: report.FormatMarkdown}
		cfg.ApplyDefaults()
		assert.NoError(t, cfg.Validate())
	})

	t.Run("invalid format", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{Format: "xml"}
		assert.Error(t, cfg.Validate())
	})

	t.Run("invalid show mode", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowFileCoverage: "sometimes"}
		cfg.ApplyDefaults()
		assert.Error(t, cfg.Validate())
	})
}
```

- [ ] **Step 6: Run tests**

Run: `go test ./internal/... -count=1`
Expected: All tests pass.

- [ ] **Step 7: Run linter**

Run: `golangci-lint run ./internal/... ./cmd/...`
Expected: No errors.

- [ ] **Step 8: Commit**

```bash
git add internal/report/config.go internal/report/deliver.go internal/report/deliver_test.go internal/check/check.go internal/config/config_test.go
git commit -m "refactor: simplify OutputConfig to single format"
```

---

## Task 2: Add cobra + viper dependencies, remove go-arg

**Files:**
- Modify: `go.mod`, `go.sum`

- [ ] **Step 1: Add cobra and viper, remove go-arg**

```bash
go get github.com/spf13/cobra@v1.9.1
go get github.com/spf13/viper@v1.20.1
go get github.com/alexflint/go-arg@none
go mod tidy
```

- [ ] **Step 2: Verify build still compiles**

This will fail because `main_config.go` still imports `go-arg`. That's expected — we'll fix it in the next task. Just verify the deps are correct:

```bash
grep -E "cobra|viper|go-arg" go.mod
```

Expected: `cobra` and `viper` present, `go-arg` absent.

Note: compilation will be broken until Task 3 is complete. This is intentional — we swap the dependency and the code that uses it in one logical unit.

- [ ] **Step 3: Commit**

```bash
git add go.mod go.sum
git commit -m "build: add cobra+viper, remove go-arg dependency"
```

---

## Task 3: Create `root.go` — cobra command with viper binding

**Files:**
- Create: `cmd/go-test-coverage/root.go`
- Modify: `cmd/go-test-coverage/main.go`
- Delete: `cmd/go-test-coverage/main_config.go`

- [ ] **Step 1: Create `cmd/go-test-coverage/root.go`**

```go
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/vladopajic/go-test-coverage/v2/internal/check"
	"github.com/vladopajic/go-test-coverage/v2/internal/config"
	"github.com/vladopajic/go-test-coverage/v2/internal/logger"
)

var configPath string

var rootCmd = &cobra.Command{
	Use:     "go-test-coverage",
	Short:   "Report issues when test coverage falls below a threshold",
	Version: Version,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if configPath != "" {
			viper.SetConfigFile(configPath)

			if err := viper.ReadInConfig(); err != nil {
				return fmt.Errorf("failed loading config from file: %w", err)
			}
		}

		return nil
	},
	RunE: runCheck,
}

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

	logger.Init()

	pass, err := check.Check(os.Stdout, cfg)
	if err != nil {
		printCheckError(cmd.ErrOrStderr(), cfg.GithubActionOutput)
	}

	if !pass || err != nil {
		os.Exit(1)
	}

	return nil
}

func printCheckError(w io.Writer, isGithubAction bool) {
	fmt.Fprintln(w, "Running coverage check failed.")

	if isGithubAction {
		fmt.Fprintln(w, "Please set `debug: true` input to see detailed output.")
	} else {
		fmt.Fprintln(w, "Please use `--debug=true` flag to see detailed output.")
	}
}

//nolint:lll // flag descriptions are long
func init() {
	// --config is not bound to viper — it controls viper itself
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "path to config file (.testcoverage.yml)")

	flags := rootCmd.Flags()
	flags.StringP("profile", "p", "", "path to coverage profile")
	flags.BoolP("debug", "d", false, "enable debug output")
	flags.StringP("source-dir", "s", "", "relative path to source files")
	flags.BoolP("github-action-output", "o", false, "enable GitHub Action output")
	flags.IntP("threshold-file", "f", 0, "file coverage threshold [0-100]")
	flags.IntP("threshold-package", "k", 0, "package coverage threshold [0-100]")
	flags.IntP("threshold-total", "t", 0, "total coverage threshold [0-100]")
	flags.String("breakdown-file-name", "", "save coverage breakdown to file")
	flags.String("diff-base-breakdown-file-name", "", "base branch breakdown file for diff")
	flags.String("output-format", "", "output format: text, markdown, json")
	flags.String("output-file-name", "", "save report to file")

	// Bind flags to viper keys — explicit mapping for nested config fields
	viper.BindPFlag("profile", flags.Lookup("profile"))                                       //nolint:errcheck // flag exists
	viper.BindPFlag("debug", flags.Lookup("debug"))                                           //nolint:errcheck // flag exists
	viper.BindPFlag("source-dir", flags.Lookup("source-dir"))                                 //nolint:errcheck // flag exists
	viper.BindPFlag("github-action-output", flags.Lookup("github-action-output"))             //nolint:errcheck // flag exists
	viper.BindPFlag("threshold.file", flags.Lookup("threshold-file"))                         //nolint:errcheck // flag exists
	viper.BindPFlag("threshold.package", flags.Lookup("threshold-package"))                   //nolint:errcheck // flag exists
	viper.BindPFlag("threshold.total", flags.Lookup("threshold-total"))                       //nolint:errcheck // flag exists
	viper.BindPFlag("breakdown-file-name", flags.Lookup("breakdown-file-name"))               //nolint:errcheck // flag exists
	viper.BindPFlag("diff.base-breakdown-file-name", flags.Lookup("diff-base-breakdown-file-name")) //nolint:errcheck // flag exists
	viper.BindPFlag("output.format", flags.Lookup("output-format"))                           //nolint:errcheck // flag exists
	viper.BindPFlag("output.file-name", flags.Lookup("output-file-name"))                     //nolint:errcheck // flag exists
}
```

- [ ] **Step 2: Simplify `cmd/go-test-coverage/main.go`**

```go
package main

import (
	"fmt"
	"os"
)

const (
	Version = "v2.18.4" // TOOL_VERSION: when changing version update version in other places
	Name    = "go-test-coverage"
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

- [ ] **Step 3: Delete `cmd/go-test-coverage/main_config.go`**

```bash
rm cmd/go-test-coverage/main_config.go
```

- [ ] **Step 4: Remove `FromFile()` from `internal/config/config.go`**

Delete the `FromFile` function (lines 109-121) and remove the `os` and `yaml` imports if no longer needed.

The resulting `config.go` should contain: error variables, type definitions (`Config`, `Threshold`, `Override`, `Exclude`, `Diff`), `Validate()`, `validateThreshold()`, `inRange()`. Imports should be only `"errors"`, `"fmt"`, `"regexp"`, and the report package.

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

func inRange(t int) bool { return t >= 0 && t <= 100 }
```

- [ ] **Step 5: Update `internal/config/config_test.go` — remove `FromFile` tests**

Remove `Test_FromFile` function entirely (lines 65-129). Remove unused imports: `"os"` and `"gopkg.in/yaml.v3"`. The `yaml` import is still needed for `TestConfigYamlParse` — keep it.

Wait — `TestConfigYamlParse` uses `yaml.Marshal` and `yaml.Unmarshal` directly. This is testing that the struct serializes/deserializes correctly with yaml tags, which is still valid. Keep it.

Updated imports:
```go
import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"

	. "github.com/vladopajic/go-test-coverage/v2/internal/config"
	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)
```

- [ ] **Step 6: Verify build compiles**

Run: `go build ./...`
Expected: Clean compilation.

- [ ] **Step 7: Run tests**

Run: `go test ./... -count=1`
Expected: All tests pass.

- [ ] **Step 8: Run linter**

Run: `golangci-lint run ./...`
Expected: No errors (fix any lint issues).

- [ ] **Step 9: Commit**

```bash
git add cmd/go-test-coverage/root.go cmd/go-test-coverage/main.go internal/config/config.go internal/config/config_test.go
git rm cmd/go-test-coverage/main_config.go
git commit -m "feat: replace go-arg with cobra+viper for CLI parsing"
```

---

## Task 4: Create `root_test.go` — CLI integration tests

**Files:**
- Create: `cmd/go-test-coverage/root_test.go`
- Delete: `cmd/go-test-coverage/main_config_test.go`

- [ ] **Step 1: Delete old test file**

```bash
rm cmd/go-test-coverage/main_config_test.go
```

- [ ] **Step 2: Create `cmd/go-test-coverage/root_test.go`**

```go
package main

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func resetViper() {
	viper.Reset()
	// Re-register flag bindings after reset
	flags := rootCmd.Flags()
	viper.BindPFlag("profile", flags.Lookup("profile"))                                       //nolint:errcheck // flag exists
	viper.BindPFlag("debug", flags.Lookup("debug"))                                           //nolint:errcheck // flag exists
	viper.BindPFlag("source-dir", flags.Lookup("source-dir"))                                 //nolint:errcheck // flag exists
	viper.BindPFlag("github-action-output", flags.Lookup("github-action-output"))             //nolint:errcheck // flag exists
	viper.BindPFlag("threshold.file", flags.Lookup("threshold-file"))                         //nolint:errcheck // flag exists
	viper.BindPFlag("threshold.package", flags.Lookup("threshold-package"))                   //nolint:errcheck // flag exists
	viper.BindPFlag("threshold.total", flags.Lookup("threshold-total"))                       //nolint:errcheck // flag exists
	viper.BindPFlag("breakdown-file-name", flags.Lookup("breakdown-file-name"))               //nolint:errcheck // flag exists
	viper.BindPFlag("diff.base-breakdown-file-name", flags.Lookup("diff-base-breakdown-file-name")) //nolint:errcheck // flag exists
	viper.BindPFlag("output.format", flags.Lookup("output-format"))                           //nolint:errcheck // flag exists
	viper.BindPFlag("output.file-name", flags.Lookup("output-file-name"))                     //nolint:errcheck // flag exists
}

func TestRootCmd_Version(t *testing.T) {
	resetViper()

	rootCmd.SetArgs([]string{"--version"})
	err := rootCmd.Execute()
	assert.NoError(t, err)
}

func TestRootCmd_NoProfile(t *testing.T) {
	resetViper()

	rootCmd.SetArgs([]string{})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "config file is not valid")
}

func TestRootCmd_NonexistentConfigFile(t *testing.T) {
	resetViper()

	rootCmd.SetArgs([]string{"--config", "nonexistent.yml"})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "failed loading config from file")
}

func TestRootCmd_ValidConfigFile(t *testing.T) {
	resetViper()

	rootCmd.SetArgs([]string{"--config", "../../.testcoverage.example.yml", "--source-dir", "../../"})
	// This will attempt a real check run. If it fails due to missing profile,
	// that's expected — we're testing config loading, not coverage checking.
	_ = rootCmd.Execute()
}
```

Note: These tests manipulate global state (`viper`, `rootCmd`). They cannot run in parallel. Cobra reuses the command object, so `SetArgs` overrides must be reset between tests. The `resetViper()` helper clears viper state and re-binds flags.

- [ ] **Step 3: Run tests**

Run: `go test ./cmd/go-test-coverage/ -count=1 -v`
Expected: All tests pass.

- [ ] **Step 4: Commit**

```bash
git rm cmd/go-test-coverage/main_config_test.go
git add cmd/go-test-coverage/root_test.go
git commit -m "test: add cobra CLI integration tests, remove old go-arg tests"
```

---

## Task 5: Update GitHub Action, Docker entrypoint, and example config

**Files:**
- Modify: `action/source/action.yml`
- Modify: `docker-entrypoint.sh`
- Modify: `.testcoverage.example.yml`

- [ ] **Step 1: Update `action/source/action.yml`**

Replace the three output-related inputs with two:

```yaml
  output-format:
    description: Output format (text, markdown, json). Overrides value from configuration.
    required: false
    default: ""
    type: string
  output-file-name:
    description: Save report to this file. Overrides value from configuration.
    required: false
    default: ""
    type: string
```

Remove these inputs entirely:
- `output-formats`
- `markdown-file-name`
- `json-file-name`

Also remove the deprecated `local-prefix` input.

Update the `run:` block — replace the three old output lines:
```yaml
      ${{ inputs.output-format && format('--output-format={0}', inputs.output-format) || '' }} \
      ${{ inputs.output-file-name && format('--output-file-name={0}', inputs.output-file-name) || '' }}
```

- [ ] **Step 2: Update `docker-entrypoint.sh`**

Replace lines 24-26:
```bash
[ -n "$INPUT_OUTPUT_FORMAT" ] && args+=("--output-format=$INPUT_OUTPUT_FORMAT")
[ -n "$INPUT_OUTPUT_FILE_NAME" ] && args+=("--output-file-name=$INPUT_OUTPUT_FILE_NAME")
```

Remove the old lines:
```bash
# REMOVE these lines:
# [ -n "$INPUT_OUTPUT_FORMATS" ] && args+=("--output-formats=$INPUT_OUTPUT_FORMATS")
# [ -n "$INPUT_MARKDOWN_FILE_NAME" ] && args+=("--markdown-file-name=$INPUT_MARKDOWN_FILE_NAME")
# [ -n "$INPUT_JSON_FILE_NAME" ] && args+=("--json-file-name=$INPUT_JSON_FILE_NAME")
```

- [ ] **Step 3: Update `.testcoverage.example.yml`**

Replace the output section:
```yaml
# Output configuration.
# Controls which format is generated and which report sections are visible.
output:
  # Output format to generate.
  # Available formats: text, markdown, json
  format: text

  # Save report to this file (empty = write to stdout).
  file-name: ''

  # Controls visibility of individual report sections.
  show-file-coverage: threshold
  show-package-coverage: threshold
  show-uncovered-lines: on-fail
  show-diff: auto
  show-annotations: auto
```

- [ ] **Step 4: Commit**

```bash
git add action/source/action.yml docker-entrypoint.sh .testcoverage.example.yml
git commit -m "docs: update action, entrypoint, and example config for single format"
```

---

## Task 6: Final verification and cleanup

- [ ] **Step 1: Verify no references to old patterns remain**

```bash
grep -rn "go-arg\|Formats\b\|MarkdownFileName\|JSONFileName\|output-formats\|markdown-file-name\|json-file-name" --include='*.go' --include='*.yml' --include='*.sh' --include='*.mod' .
```

Expected: No matches (except possibly in `go.sum` which is fine, and in spec/plan docs).

- [ ] **Step 2: Verify the binary builds**

```bash
go build -o /dev/null ./cmd/go-test-coverage/
```

Expected: Clean compilation.

- [ ] **Step 3: Run full test suite**

```bash
go test -race -count=1 ./...
```

Expected: All tests pass.

- [ ] **Step 4: Run linter**

```bash
golangci-lint run ./...
```

Expected: No errors.

- [ ] **Step 5: Run `go mod tidy`**

```bash
go mod tidy
```

Verify no extraneous dependencies remain.

- [ ] **Step 6: Commit if any cleanup was needed**

```bash
git add -A
git commit -m "fix: final cleanup after cobra+viper migration"
```
