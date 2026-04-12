# CSV Output Format Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add `csv` as a fourth output format that produces a multi-section CSV file with `# comment` section headers.

**Architecture:** New `CSVFormatter` implements the existing `Formatter` interface. Uses `encoding/csv` for data rows and `fmt.Fprintf` for section comment lines. A shared `writeCSVSection` helper writes each section (comment + header + rows). No changes to the report pipeline — pure addition via the existing formatter factory.

**Tech Stack:** Go stdlib `encoding/csv`, `bytes`, `fmt`, `strconv`

---

### Task 1: Register `FormatCSV` constant and wire into factory

**Files:**
- Modify: `internal/report/config.go:17-23` (add constant)
- Modify: `internal/report/config.go:65` (add to validFormats)
- Modify: `internal/report/formatter.go:9-18` (add case)
- Modify: `internal/report/config_test.go:49` (add to valid formats list)
- Modify: `internal/report/config_test.go:64-78` (update invalid format test)
- Modify: `internal/report/formatter_test.go:18-24` (add csv case)

- [ ] **Step 1: Write failing test — formatter factory returns CSVFormatter**

Add to `internal/report/formatter_test.go`, inside the `tests` slice (after the json case, before the "unknown" case):

```go
{name: "csv", format: "csv", wantType: &report.CSVFormatter{}},
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run TestNewFormatter -v`
Expected: compilation error — `CSVFormatter` undefined.

- [ ] **Step 3: Write failing test — config validates csv format**

In `internal/report/config_test.go`, update `TestOutputConfig_Validate_ValidCombinations` to include csv:

```go
formats := []report.Format{report.FormatText, report.FormatMarkdown, report.FormatJSON, report.FormatCSV}
```

Update `TestOutputConfig_Validate_InvalidFormat` to use a truly invalid format instead of `"csv"`:

```go
cfg := report.OutputConfig{
    Format:              "xml",
    ShowFileCoverage:    report.ShowAlways,
    ShowPackageCoverage: report.ShowAlways,
    ShowUncoveredLines:  report.ShowAlways,
    ShowDiff:            report.ShowAlways,
    ShowAnnotations:     report.ShowAlways,
}
err := cfg.Validate()
assert.Error(t, err)
assert.Contains(t, err.Error(), "invalid output format")
```

- [ ] **Step 4: Run tests to verify they fail**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestOutputConfig_Validate|TestNewFormatter" -v`
Expected: `FormatCSV` undefined, `CSVFormatter` undefined.

- [ ] **Step 5: Add FormatCSV constant to config.go**

In `internal/report/config.go`, add the constant after `FormatJSON`:

```go
const (
	FormatText     Format = "text"
	FormatMarkdown Format = "markdown"
	FormatJSON     Format = "json"
	FormatCSV      Format = "csv"
)
```

Add `FormatCSV` to `validFormats` in `Validate()`:

```go
validFormats := map[Format]bool{FormatText: true, FormatMarkdown: true, FormatJSON: true, FormatCSV: true}
```

- [ ] **Step 6: Create minimal CSVFormatter stub and wire into factory**

Create `internal/report/csv.go`:

```go
package report

// CSVFormatter produces CSV output with multi-section layout.
type CSVFormatter struct{}

func (f *CSVFormatter) Format(r Report) string {
	return ""
}
```

In `internal/report/formatter.go`, add the case before `default`:

```go
func NewFormatter(format string) Formatter {
	switch format {
	case "markdown":
		return &MarkdownFormatter{}
	case "json":
		return &JSONFormatter{}
	case "csv":
		return &CSVFormatter{}
	default:
		return &TextFormatter{}
	}
}
```

- [ ] **Step 7: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestOutputConfig_Validate|TestNewFormatter" -v`
Expected: all PASS.

- [ ] **Step 8: Commit**

```bash
git add internal/report/config.go internal/report/formatter.go internal/report/csv.go internal/report/config_test.go internal/report/formatter_test.go
git commit -m "feat: register FormatCSV constant and wire into formatter factory"
```

---

### Task 2: Implement `writeCSVSection` helper and Summary section

**Files:**
- Modify: `internal/report/csv.go`
- Create: `internal/report/csv_test.go`

- [ ] **Step 1: Write failing test — Summary section output**

Create `internal/report/csv_test.go`:

```go
package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
	"github.com/vladopajic/go-test-coverage/v2/internal/report"
)

func TestCSVFormatter_Summary(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 200, Covered: 170},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# Summary")
	assert.Contains(t, output, "pass,total_coverage_%,total_lines,covered_lines")
	assert.Contains(t, output, "true,85.0,200,170")
}

func TestCSVFormatter_SummaryOnly_NilSections(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          false,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 50},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# Summary")
	assert.Contains(t, output, "false,50.0,100,50")
	assert.NotContains(t, output, "# File Coverage")
	assert.NotContains(t, output, "# Package Coverage")
	assert.NotContains(t, output, "# Uncovered Lines")
	assert.NotContains(t, output, "# Annotations")
	assert.NotContains(t, output, "# Diff")
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_Summary" -v`
Expected: FAIL — output is empty string, doesn't contain `# Summary`.

- [ ] **Step 3: Implement writeCSVSection helper and Summary rendering**

Replace `internal/report/csv.go` with:

```go
package report

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"

	"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
)

// CSVFormatter produces CSV output with multi-section layout.
// Each section starts with a `# Comment` line, followed by a CSV header and data rows.
// Sections are separated by blank lines.
type CSVFormatter struct{}

func (f *CSVFormatter) Format(r Report) string {
	buf := &bytes.Buffer{}

	f.renderSummary(buf, r)
	f.renderCoverageSection(buf, "File Coverage", "file_threshold", r.FileCoverage)
	f.renderCoverageSection(buf, "Package Coverage", "package_threshold", r.PackageCoverage)
	f.renderUncoveredLines(buf, r.UncoveredLines)
	f.renderAnnotations(buf, r.Annotations)
	f.renderDiff(buf, r.Diff)

	return buf.String()
}

func (f *CSVFormatter) renderSummary(buf *bytes.Buffer, r Report) {
	writeCSVSection(buf, "Summary",
		[]string{"pass", "total_coverage_%", "total_lines", "covered_lines"},
		[][]string{{
			strconv.FormatBool(r.Pass),
			formatFloat(r.TotalCoverage.CoveredPercentageF()),
			strconv.FormatInt(r.TotalCoverage.Total, 10),
			strconv.FormatInt(r.TotalCoverage.Covered, 10),
		}},
	)
}

func (f *CSVFormatter) renderCoverageSection(buf *bytes.Buffer, _ string, _ string, _ *CoverageSection) {
}

func (f *CSVFormatter) renderUncoveredLines(buf *bytes.Buffer, _ []coverage.Stats) {
}

func (f *CSVFormatter) renderAnnotations(buf *bytes.Buffer, _ []coverage.Stats) {
}

func (f *CSVFormatter) renderDiff(buf *bytes.Buffer, _ *DiffSection) {
}

// writeCSVSection writes a comment line, CSV header, and data rows to buf.
func writeCSVSection(buf *bytes.Buffer, comment string, header []string, rows [][]string) {
	fmt.Fprintf(buf, "# %s\n", comment)

	w := csv.NewWriter(buf)
	w.Write(header)  //nolint:errcheck // writing to bytes.Buffer
	w.WriteAll(rows) //nolint:errcheck // writing to bytes.Buffer
}

// formatFloat formats a float64 with one decimal place (for coverage percentages).
func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}

// formatFloat2 formats a float64 with two decimal places (for diff threshold/percentage).
func formatFloat2(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_Summary" -v`
Expected: all PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/report/csv.go internal/report/csv_test.go
git commit -m "feat: implement CSV writeCSVSection helper and Summary section"
```

---

### Task 3: Implement File Coverage and Package Coverage sections

**Files:**
- Modify: `internal/report/csv.go`
- Modify: `internal/report/csv_test.go`

- [ ] **Step 1: Write failing test — File Coverage section**

Add to `internal/report/csv_test.go`:

```go
func TestCSVFormatter_FileCoverage(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 65},
		FileCoverage: &report.CoverageSection{
			Threshold: 80,
			Pass:      false,
			BelowThreshold: []coverage.Stats{
				{Name: "pkg/foo.go", Total: 120, Covered: 111, Threshold: 80},
				{Name: "pkg/bar.go", Total: 200, Covered: 130, Threshold: 90},
			},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# File Coverage")
	assert.Contains(t, output, "threshold,pass,name,coverage_%,total_lines,covered_lines,file_threshold")
	assert.Contains(t, output, "80,false,pkg/foo.go,92.5,120,111,80")
	assert.Contains(t, output, "80,false,pkg/bar.go,65.0,200,130,90")
}

func TestCSVFormatter_PackageCoverage(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 65},
		PackageCoverage: &report.CoverageSection{
			Threshold: 70,
			Pass:      true,
			BelowThreshold: []coverage.Stats{
				{Name: "pkg/foo", Total: 500, Covered: 440, Threshold: 70},
			},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# Package Coverage")
	assert.Contains(t, output, "threshold,pass,name,coverage_%,total_lines,covered_lines,package_threshold")
	assert.Contains(t, output, "70,true,pkg/foo,88.0,500,440,70")
}

func TestCSVFormatter_CoverageSection_EmptyBelowThreshold(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		FileCoverage: &report.CoverageSection{
			Threshold:      80,
			Pass:           true,
			BelowThreshold: nil,
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# File Coverage")
	assert.Contains(t, output, "threshold,pass,name,coverage_%,total_lines,covered_lines,file_threshold")
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_(File|Package)Coverage|TestCSVFormatter_CoverageSection" -v`
Expected: FAIL — output doesn't contain `# File Coverage`.

- [ ] **Step 3: Implement renderCoverageSection**

In `internal/report/csv.go`, replace the stub `renderCoverageSection`:

```go
func (f *CSVFormatter) renderCoverageSection(buf *bytes.Buffer, sectionName string, thresholdCol string, s *CoverageSection) {
	if s == nil {
		return
	}

	header := []string{"threshold", "pass", "name", "coverage_%", "total_lines", "covered_lines", thresholdCol}

	var rows [][]string
	for _, st := range s.BelowThreshold {
		rows = append(rows, []string{
			strconv.Itoa(s.Threshold),
			strconv.FormatBool(s.Pass),
			st.Name,
			formatFloat(st.CoveredPercentageF()),
			strconv.FormatInt(st.Total, 10),
			strconv.FormatInt(st.Covered, 10),
			strconv.Itoa(st.Threshold),
		})
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, sectionName, header, rows)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_(File|Package)Coverage|TestCSVFormatter_CoverageSection" -v`
Expected: all PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/report/csv.go internal/report/csv_test.go
git commit -m "feat: implement CSV File Coverage and Package Coverage sections"
```

---

### Task 4: Implement Uncovered Lines section

**Files:**
- Modify: `internal/report/csv.go`
- Modify: `internal/report/csv_test.go`

- [ ] **Step 1: Write failing test — Uncovered Lines section**

Add to `internal/report/csv_test.go`:

```go
func TestCSVFormatter_UncoveredLines(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 50},
		UncoveredLines: []coverage.Stats{
			{Name: "a.go", Total: 10, Covered: 5, UncoveredLines: []int{1, 2, 3, 5, 7, 8, 9}},
			{Name: "b.go", Total: 20, Covered: 18, UncoveredLines: []int{10, 15}},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# Uncovered Lines")
	assert.Contains(t, output, "name,coverage_%,uncovered_lines")
	assert.Contains(t, output, "a.go,50.0,1-3 5 7-9")
	assert.Contains(t, output, "b.go,90.0,10 15")
}

func TestCSVFormatter_UncoveredLines_SkipsFilesWithoutUncoveredLines(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		UncoveredLines: []coverage.Stats{
			{Name: "fully_covered.go", Total: 10, Covered: 10, UncoveredLines: nil},
			{Name: "partial.go", Total: 10, Covered: 5, UncoveredLines: []int{1, 2}},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "partial.go")
	assert.NotContains(t, output, "fully_covered.go")
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_UncoveredLines" -v`
Expected: FAIL — output doesn't contain `# Uncovered Lines`.

- [ ] **Step 3: Implement renderUncoveredLines**

In `internal/report/csv.go`, replace the stub `renderUncoveredLines`:

```go
func (f *CSVFormatter) renderUncoveredLines(buf *bytes.Buffer, stats []coverage.Stats) {
	if stats == nil {
		return
	}

	header := []string{"name", "coverage_%", "uncovered_lines"}

	var rows [][]string
	for _, s := range stats {
		if len(s.UncoveredLines) == 0 {
			continue
		}

		linesBuf := &bytes.Buffer{}
		CompressUncoveredLines(linesBuf, s.UncoveredLines)

		rows = append(rows, []string{
			s.Name,
			formatFloat(s.CoveredPercentageF()),
			linesBuf.String(),
		})
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, "Uncovered Lines", header, rows)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_UncoveredLines" -v`
Expected: all PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/report/csv.go internal/report/csv_test.go
git commit -m "feat: implement CSV Uncovered Lines section"
```

---

### Task 5: Implement Annotations section

**Files:**
- Modify: `internal/report/csv.go`
- Modify: `internal/report/csv_test.go`

- [ ] **Step 1: Write failing test — Annotations section**

Add to `internal/report/csv_test.go`:

```go
func TestCSVFormatter_Annotations(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		Annotations: []coverage.Stats{
			{Name: "test.go", AnnotationsWithoutComments: []int{10, 25, 42}},
			{Name: "empty.go", AnnotationsWithoutComments: nil},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# Annotations")
	assert.Contains(t, output, "name,line_numbers")
	assert.Contains(t, output, "test.go,\"10, 25, 42\"")
	assert.NotContains(t, output, "empty.go")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_Annotations" -v`
Expected: FAIL — output doesn't contain `# Annotations`.

- [ ] **Step 3: Implement renderAnnotations**

In `internal/report/csv.go`, replace the stub `renderAnnotations`:

```go
func (f *CSVFormatter) renderAnnotations(buf *bytes.Buffer, stats []coverage.Stats) {
	if stats == nil {
		return
	}

	header := []string{"name", "line_numbers"}

	var rows [][]string
	for _, s := range stats {
		if len(s.AnnotationsWithoutComments) == 0 {
			continue
		}

		rows = append(rows, []string{
			s.Name,
			sliceIntsStr(s.AnnotationsWithoutComments, ", "),
		})
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, "Annotations", header, rows)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_Annotations" -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/report/csv.go internal/report/csv_test.go
git commit -m "feat: implement CSV Annotations section"
```

---

### Task 6: Implement Diff section

**Files:**
- Modify: `internal/report/csv.go`
- Modify: `internal/report/csv_test.go`

- [ ] **Step 1: Write failing tests — Diff section**

Add to `internal/report/csv_test.go`:

```go
func TestCSVFormatter_Diff_WithThreshold(t *testing.T) {
	t.Parallel()

	threshold := 0.5

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 80},
		Diff: &report.DiffSection{
			Threshold:      &threshold,
			MeetsThreshold: true,
			Percentage:     0.25,
			Changes: []coverage.FileCoverageDiff{
				{
					Current: coverage.Stats{Name: "a.go", Total: 200, Covered: 170},
					Base:    &coverage.Stats{Name: "a.go", Total: 180, Covered: 144},
				},
			},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# Diff")
	assert.Contains(t, output, "threshold,meets_threshold,percentage")
	assert.Contains(t, output, "0.50,true,0.25")
	assert.Contains(t, output, "# Diff Changes")
	assert.Contains(t, output, "name,current_coverage_%,current_total,current_covered,base_coverage_%,base_total,base_covered")
	assert.Contains(t, output, "a.go,85.0,200,170,80.0,180,144")
}

func TestCSVFormatter_Diff_NilThreshold(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 80},
		Diff: &report.DiffSection{
			Threshold:  nil,
			Percentage: 1.5,
			Changes: []coverage.FileCoverageDiff{
				{
					Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8},
					Base:    &coverage.Stats{Name: "a.go", Total: 10, Covered: 7},
				},
			},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# Diff")
	assert.Contains(t, output, ",,1.50")
}

func TestCSVFormatter_Diff_NilBase(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 50},
		Diff: &report.DiffSection{
			Percentage: 5.0,
			Changes: []coverage.FileCoverageDiff{
				{
					Current: coverage.Stats{Name: "new.go", Total: 100, Covered: 50},
					Base:    nil,
				},
			},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "new.go,50.0,100,50,,,")
}

func TestCSVFormatter_Diff_NoChanges(t *testing.T) {
	t.Parallel()

	threshold := 0.5

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 80},
		Diff: &report.DiffSection{
			Threshold:      &threshold,
			MeetsThreshold: true,
			Percentage:     0.0,
			Changes:        nil,
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "# Diff")
	assert.Contains(t, output, "0.50,true,0.00")
	assert.NotContains(t, output, "# Diff Changes")
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_Diff" -v`
Expected: FAIL — output doesn't contain `# Diff`.

- [ ] **Step 3: Implement renderDiff**

In `internal/report/csv.go`, replace the stub `renderDiff`:

```go
func (f *CSVFormatter) renderDiff(buf *bytes.Buffer, d *DiffSection) {
	if d == nil {
		return
	}

	// Diff meta sub-section
	thresholdStr := ""
	meetsStr := ""

	if d.Threshold != nil {
		thresholdStr = formatFloat2(*d.Threshold)
		meetsStr = strconv.FormatBool(d.MeetsThreshold)
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, "Diff",
		[]string{"threshold", "meets_threshold", "percentage"},
		[][]string{{thresholdStr, meetsStr, formatFloat2(d.Percentage)}},
	)

	// Diff Changes sub-section
	if len(d.Changes) == 0 {
		return
	}

	header := []string{
		"name", "current_coverage_%", "current_total", "current_covered",
		"base_coverage_%", "base_total", "base_covered",
	}

	var rows [][]string
	for _, ch := range d.Changes {
		row := []string{
			ch.Current.Name,
			formatFloat(ch.Current.CoveredPercentageF()),
			strconv.FormatInt(ch.Current.Total, 10),
			strconv.FormatInt(ch.Current.Covered, 10),
		}

		if ch.Base != nil {
			row = append(row,
				formatFloat(ch.Base.CoveredPercentageF()),
				strconv.FormatInt(ch.Base.Total, 10),
				strconv.FormatInt(ch.Base.Covered, 10),
			)
		} else {
			row = append(row, "", "", "")
		}

		rows = append(rows, row)
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, "Diff Changes", header, rows)
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_Diff" -v`
Expected: all PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/report/csv.go internal/report/csv_test.go
git commit -m "feat: implement CSV Diff section"
```

---

### Task 7: Full Report test and escaping test

**Files:**
- Modify: `internal/report/csv_test.go`

- [ ] **Step 1: Write full report test**

Add to `internal/report/csv_test.go`:

```go
func TestCSVFormatter_FullReport(t *testing.T) {
	t.Parallel()

	threshold := 0.5

	r := report.Report{
		Pass:          false,
		TotalCoverage: coverage.Stats{Total: 500, Covered: 350},
		FileCoverage: &report.CoverageSection{
			Threshold: 80,
			Pass:      false,
			BelowThreshold: []coverage.Stats{
				{Name: "pkg/foo.go", Total: 100, Covered: 60, Threshold: 80},
			},
		},
		PackageCoverage: &report.CoverageSection{
			Threshold:      70,
			Pass:           true,
			BelowThreshold: nil,
		},
		UncoveredLines: []coverage.Stats{
			{Name: "pkg/foo.go", Total: 100, Covered: 60, UncoveredLines: []int{5, 6, 7, 10}},
		},
		Annotations: []coverage.Stats{
			{Name: "pkg/bar.go", AnnotationsWithoutComments: []int{15}},
		},
		Diff: &report.DiffSection{
			Threshold:      &threshold,
			MeetsThreshold: true,
			Percentage:     0.3,
			Changes: []coverage.FileCoverageDiff{
				{
					Current: coverage.Stats{Name: "pkg/foo.go", Total: 100, Covered: 60},
					Base:    &coverage.Stats{Name: "pkg/foo.go", Total: 100, Covered: 55},
				},
			},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	// Verify all sections present in order
	sections := []string{
		"# Summary",
		"# File Coverage",
		"# Package Coverage",
		"# Uncovered Lines",
		"# Annotations",
		"# Diff",
		"# Diff Changes",
	}

	lastIdx := -1
	for _, section := range sections {
		idx := strings.Index(output, section)
		assert.Greater(t, idx, lastIdx, "section %q should appear after previous section", section)
		lastIdx = idx
	}
}
```

Note: Add `"strings"` to the import block.

- [ ] **Step 2: Write escaping test**

Add to `internal/report/csv_test.go`:

```go
func TestCSVFormatter_Escaping(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 50},
		Annotations: []coverage.Stats{
			{Name: "file,with,commas.go", AnnotationsWithoutComments: []int{1, 2}},
		},
	}

	f := &report.CSVFormatter{}
	output := f.Format(r)

	// encoding/csv should quote the field with commas
	assert.Contains(t, output, "\"file,with,commas.go\"")
}
```

- [ ] **Step 3: Run tests to verify they pass**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ -run "TestCSVFormatter_(FullReport|Escaping)" -v`
Expected: all PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/report/csv_test.go
git commit -m "test: add CSV full report and escaping tests"
```

---

### Task 8: Update CLI help text and example config

**Files:**
- Modify: `cmd/go-test-coverage/check.go:167`
- Modify: `cmd/go-test-coverage/report.go:109`
- Modify: `cmd/go-test-coverage/diff.go:129`
- Modify: `.testcoverage.example.yml:82`

- [ ] **Step 1: Update --output-format help text in all three commands**

In `cmd/go-test-coverage/check.go`, change line 167:

```go
flags.String("output-format", "", "output format: text, markdown, json, csv")
```

In `cmd/go-test-coverage/report.go`, change line 109:

```go
flags.String("output-format", "", "output format: text, markdown, json, csv")
```

In `cmd/go-test-coverage/diff.go`, change line 129:

```go
flags.String("output-format", "", "output format: text, markdown, json, csv")
```

- [ ] **Step 2: Update example config**

In `.testcoverage.example.yml`, change line 82:

```yaml
  # Available formats: text, markdown, json, csv
```

- [ ] **Step 3: Run existing tests to verify nothing broken**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./internal/report/ ./cmd/go-test-coverage/ -v -short`
Expected: all PASS.

- [ ] **Step 4: Commit**

```bash
git add cmd/go-test-coverage/check.go cmd/go-test-coverage/report.go cmd/go-test-coverage/diff.go .testcoverage.example.yml
git commit -m "docs: add csv to output-format help text and example config"
```

---

### Task 9: Integration test

**Files:**
- Modify: `cmd/go-test-coverage/integration_test.go`

- [ ] **Step 1: Add CSV format integration tests**

Add to `cmd/go-test-coverage/integration_test.go`, after `TestCheckSubcommand_MarkdownFormat`:

```go
//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_CSVFormat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "report.csv")

	err := executeCmd(
		"check",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--threshold-total", "0",
		"--output-format", "csv",
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "# Summary")
	assert.Contains(t, string(data), "pass,total_coverage_%,total_lines,covered_lines")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestReportSubcommand_CSVFormat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "report.csv")

	err := executeCmd(
		"report",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--output-format", "csv",
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "# Summary")
}
```

- [ ] **Step 2: Run integration tests**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./cmd/go-test-coverage/ -run "TestCheckSubcommand_CSVFormat|TestReportSubcommand_CSVFormat" -v`
Expected: all PASS.

- [ ] **Step 3: Run full test suite**

Run: `cd /Users/chelout/code/go-test-coverage && go test ./...`
Expected: all PASS.

- [ ] **Step 4: Commit**

```bash
git add cmd/go-test-coverage/integration_test.go
git commit -m "test: add CSV format integration tests for check and report commands"
```
