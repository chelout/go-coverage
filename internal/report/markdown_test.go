package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/report"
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

func TestMarkdownFormatter_PackageTable(t *testing.T) {
	t.Parallel()

	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 65},
		PackageCoverage: &report.CoverageSection{
			Threshold: 70,
			Pass:      false,
			BelowThreshold: []coverage.Stats{
				{Name: "pkg/foo", Total: 20, Covered: 10, Threshold: 70},
				{Name: "pkg/bar", Total: 30, Covered: 15, Threshold: 70},
			},
		},
	}

	f := &report.MarkdownFormatter{}
	output := f.Format(r)

	assert.Contains(t, output, "### Package Coverage")
	assert.Contains(t, output, "| Package | Coverage | Threshold |")
	assert.Contains(t, output, "pkg/foo")
	assert.Contains(t, output, "pkg/bar")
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
			Changes: []coverage.FileCoverageDiff{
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
