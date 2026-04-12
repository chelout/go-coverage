package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/report"
)

const diffThreshold = 0.5

func TestTextFormatter_AllPass(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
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
		Pass:          false,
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

	thr := diffThreshold
	r := report.Report{
		TotalCoverage: coverage.Stats{Total: 100, Covered: 80},
		Diff: &report.DiffSection{
			Threshold:      &thr,
			MeetsThreshold: true,
			Percentage:     1.50,
			Changes: []coverage.FileCoverageDiff{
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
