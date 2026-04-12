# Output Pipeline Design

4-layer pipeline for coverage report output: separating "what to show" from "how to show it."

## Problem

Current output system has three tightly-coupled functions (`ReportForHuman`, `ReportForGithubAction`, `SetGithubActionOutput`) that each receive raw `AnalyzeResult` and independently decide what to show and how to format it. This makes it hard to:

- Add new output formats (Markdown, JSON) without duplicating visibility logic
- Give users control over which sections appear in the report
- Use the tool as a library with structured output
- Post rich PR comments (current output is plain text only)

## Goals

1. **Markdown output** for PR comments — as stdout, file, and GitHub Action output variable
2. **Structured JSON output** for integrations (CI pipelines, dashboards, programmatic access)
3. **Granular visibility control** — per-section flags (`always`, `on-fail`, `never`, etc.)
4. **Full backward compatibility** — default config produces identical output to current behavior

## Non-Goals

- Built-in PR comment posting (users bring their own action, e.g. `thollander/actions-comment-pull-request`)
- HTML output format
- Custom user templates

## Architecture: 4-Layer Pipeline

```
AnalyzeResult                          "what happened"
      |
   [OutputConfig + filtering]          "what to show"  — once
      |
    Report                             "view model"
      |
   Formatter(s)                        "in what format"  — pure transformation
      |                    \
    string(s)            Emitter(s)    CI side-channel
      |                    |
   Delivery              stdout
      |
   stdout / file / GITHUB_OUTPUT
```

### Layer 1: AnalyzeResult (unchanged)

Existing `AnalyzeResult` struct remains the single source of truth for coverage analysis data. No changes to analysis logic.

### Layer 2: BuildReport — filtering

`BuildReport(result AnalyzeResult, cfg OutputConfig) Report` is the single place where all visibility decisions happen.

**Report** is a view model — it contains only what should be displayed:

```go
type Report struct {
    Pass          bool
    TotalCoverage coverage.Stats

    FileCoverage    *CoverageSection  // nil = section hidden
    PackageCoverage *CoverageSection  // nil = section hidden
    UncoveredLines  []coverage.Stats  // nil = section hidden
    Diff            *DiffSection      // nil = section hidden
    Annotations     []coverage.Stats  // nil = section hidden
}

type CoverageSection struct {
    Threshold      int
    HasOverrides   bool
    Pass           bool
    BelowThreshold []coverage.Stats
}

type DiffSection struct {
    Threshold      *float64
    MeetsThreshold bool
    Percentage     float64
    Changes        []FileCoverageDiff
}
```

Visibility logic per section:

| Section | Config key | Values | Default |
|---------|-----------|--------|---------|
| File coverage | `show-file-coverage` | `always`, `threshold`, `never` | `threshold` |
| Package coverage | `show-package-coverage` | `always`, `threshold`, `never` | `threshold` |
| Uncovered lines | `show-uncovered-lines` | `always`, `on-fail`, `never` | `on-fail` |
| Diff | `show-diff` | `always`, `auto`, `never` | `auto` |
| Annotations | `show-annotations` | `always`, `auto`, `never` | `auto` |

Default values reproduce current behavior exactly:

- `threshold`: show section when threshold > 0 or overrides exist (current `reportCoverage` logic)
- `on-fail`: show only when coverage check fails and uncovered lines exist (current `reportUncoveredLines` logic)
- `auto`: show when relevant data is present (e.g. `HasBaseBreakdown` for diff, `ForceAnnotationComment` for annotations)

### Layer 3a: Formatter interface

```go
type Formatter interface {
    Format(report Report) string
}
```

Formatter is a pure function: Report in, string out. No access to config, no visibility decisions.

**TextFormatter** — refactored from current `ReportForHuman()`. Same tabwriter output. Instead of checking `if thr.File > 0 || result.HasFileOverrides`, checks `if report.FileCoverage != nil`.

**MarkdownFormatter** — Markdown tables, status icons, collapsible `<details>` for uncovered lines. Structure:

```markdown
## Coverage Report

**Total coverage:** :white_check_mark: 85.3% (200/235)

### File Coverage

Threshold: 70%

| File | Coverage | Threshold |
|------|----------|-----------|
| pkg/foo/bar.go | 65.2% (13/20) | 70% |

<details><summary>Uncovered lines (3 files)</summary>

| File | Coverage | Uncovered Lines |
|------|----------|-----------------|
| pkg/foo/bar.go | 65.2% | 1-5, 7, 10-12 |

</details>

### Coverage Diff

| File | Uncovered | Current | Base |
|------|-----------|---------|------|
| pkg/foo/bar.go | 3 | 65.2% (13/20) | 68.5% (14/20) |
```

**JSONFormatter** — `json.MarshalIndent(report)`. Report struct tags with `omitempty` control which fields appear. nil sections are omitted automatically.

```json
{
  "pass": false,
  "total_coverage": { "total": 235, "covered": 200, "percentage": 85.3 },
  "file_coverage": {
    "threshold": 70,
    "pass": false,
    "below_threshold": [
      { "name": "pkg/foo/bar.go", "total": 20, "covered": 13, "percentage": 65.2, "threshold": 70 }
    ]
  },
  "uncovered_lines": [
    { "name": "pkg/foo/bar.go", "percentage": 65.2, "lines": [1, 2, 3, 4, 5, 7, 10, 11, 12] }
  ]
}
```

### Layer 3b: Emitter interface

```go
type Emitter interface {
    Emit(w io.Writer, report Report)
}
```

Emitter is a separate abstraction for CI side-channel output. It writes directly to a writer because its output (`::error` annotations) is consumed by the GitHub Actions runner from stdout — it is not a "report" for reuse.

**GithubActionEmitter** — refactored from current `ReportForGithubAction()`. Emits:

- `::error` for files below threshold (with file + line annotation)
- `::error` for packages below threshold
- `::error` for total coverage below threshold
- `::error` for missing annotation explanations

Note: `::warning` annotations for near-threshold files are out of scope for this iteration. They can be added as a follow-up enhancement to GithubActionEmitter.

### Layer 4: Delivery

Delivery is a simple routing function — not an interface. Each formatted string goes to one or more targets based on config:

| Source | Target | Condition |
|--------|--------|-----------|
| TextFormatter output | stdout | when text in formats (always by default) |
| MarkdownFormatter output | stdout | when markdown in formats and no file target set |
| MarkdownFormatter output | file | when `markdown-file-name` set |
| JSONFormatter output | stdout | when json in formats and no file target set |
| JSONFormatter output | file | when `json-file-name` set |
| GithubActionEmitter output | stdout | when `github-action-output` is true |
| Best report (markdown preferred, text fallback) | `$GITHUB_OUTPUT` | when `github-action-output` is true |

**Stdout deduplication rule:** When a format has a file target set, it is written to file only (not duplicated to stdout). This prevents noisy CI logs when both text and markdown are enabled. If the user wants both stdout and file output for the same format, they can use shell redirection on the file.

## Configuration

### OutputConfig struct

```go
type ShowMode string

const (
    Always    ShowMode = "always"
    Never     ShowMode = "never"
    Threshold ShowMode = "threshold"  // default for file/package coverage
    OnFail    ShowMode = "on-fail"    // default for uncovered lines
    Auto      ShowMode = "auto"       // default for diff, annotations
)

type Format string

const (
    FormatText     Format = "text"
    FormatMarkdown Format = "markdown"
    FormatJSON     Format = "json"
)

type OutputConfig struct {
    Formats             []Format `yaml:"formats"`              // default: [text]
    MarkdownFileName    string   `yaml:"markdown-file-name"`
    JSONFileName        string   `yaml:"json-file-name"`
    ShowFileCoverage    ShowMode `yaml:"show-file-coverage"`    // default: threshold
    ShowPackageCoverage ShowMode `yaml:"show-package-coverage"` // default: threshold
    ShowUncoveredLines  ShowMode `yaml:"show-uncovered-lines"`  // default: on-fail
    ShowDiff            ShowMode `yaml:"show-diff"`             // default: auto
    ShowAnnotations     ShowMode `yaml:"show-annotations"`      // default: auto
}
```

### YAML config

```yaml
# All optional. Defaults reproduce current behavior exactly.
output:
  formats: [text]
  markdown-file-name: ''
  json-file-name: ''
  show-file-coverage: threshold
  show-package-coverage: threshold
  show-uncovered-lines: on-fail
  show-diff: auto
  show-annotations: auto
```

### Action inputs

New inputs that override config values (same pattern as existing threshold overrides):

| Input | Type | Default | Description |
|-------|------|---------|-------------|
| `output-formats` | string | `""` | Comma-separated: text, markdown, json |
| `markdown-file-name` | string | `""` | Save markdown report to file |
| `json-file-name` | string | `""` | Save JSON report to file |

### CLI flags

New flags that override config values (same pattern as existing `--profile`, `--threshold-*`):

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--output-formats` | string | `""` | Comma-separated: text, markdown, json |
| `--markdown-file-name` | string | `""` | Save markdown report to file |
| `--json-file-name` | string | `""` | Save JSON report to file |

## Integration with Check()

```go
func Check(wout io.Writer, cfg Config) (bool, error) {
    // ... existing: debug output, GenerateCoverageStats, saveCoverageBreakdown,
    //     loadBaseCoverageBreakdown ...

    result := Analyze(cfg, currentStats, baseStats)

    // 1. Filter: build view model
    report := BuildReport(result, cfg.Output)

    // 2. Format: run each configured formatter
    outputs := make(map[Format]string)
    for _, format := range cfg.Output.Formats {
        formatter := NewFormatter(format)
        outputs[format] = formatter.Format(report)
    }

    // 3. Emit: CI annotations (side-channel)
    if cfg.GithubActionOutput {
        emitter := &GithubActionEmitter{}
        emitter.Emit(w, report)
    }

    // 4. Deliver: route outputs to targets
    deliver(w, outputs, cfg)

    return result.Pass(), nil
}
```

## Backward Compatibility

With zero configuration changes:

- `OutputConfig.Formats` defaults to `[text]`
- All `ShowMode` defaults reproduce current `report.go` behavior
- `GithubActionOutput` flag continues to control emitter and output variables
- `SetGithubActionOutput` continues to write `total-coverage` and `report` to `$GITHUB_OUTPUT`
- Text output is byte-for-byte identical to current `ReportForHuman()` output

## File Structure

New and modified files:

```
pkg/testcoverage/
  config.go           # add OutputConfig, ShowMode, Format types
  report.go           # replace with BuildReport + deliver orchestration
  report/
    report.go         # Report, CoverageSection, DiffSection types
    build.go          # BuildReport() + shouldShow* functions
    formatter.go      # Formatter interface + NewFormatter factory
    text.go           # TextFormatter (refactored from ReportForHuman)
    markdown.go       # MarkdownFormatter (new)
    json.go           # JSONFormatter (new)
    emitter.go        # Emitter interface
    github_action.go  # GithubActionEmitter (refactored from ReportForGithubAction)
    deliver.go        # deliver() function
  check.go            # update Check() to use new pipeline
```

## Testing Strategy

- **BuildReport tests**: verify each ShowMode value produces correct nil/non-nil sections
- **TextFormatter tests**: refactor existing `Test_ReportForHuman` to test formatter in isolation, verify output matches current behavior
- **MarkdownFormatter tests**: verify Markdown table structure, collapsible sections, status icons
- **JSONFormatter tests**: verify JSON schema, omitempty behavior for nil sections
- **GithubActionEmitter tests**: refactor existing `Test_ReportForGithubAction`
- **Integration tests**: end-to-end through `Check()` with various OutputConfig combinations
- **Backward compatibility test**: run current test suite with default OutputConfig, verify identical output
