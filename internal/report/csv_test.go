package report_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/report"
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

	fileHeader := "threshold,pass,name,coverage_%,total_lines,covered_lines,file_threshold"

	assert.Contains(t, output, "# File Coverage")
	assert.Contains(t, output, fileHeader)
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

	pkgHeader := "threshold,pass,name,coverage_%,total_lines,covered_lines,package_threshold"

	assert.Contains(t, output, "# Package Coverage")
	assert.Contains(t, output, pkgHeader)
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

	fileHeader := "threshold,pass,name,coverage_%,total_lines,covered_lines,file_threshold"

	assert.Contains(t, output, "# File Coverage")
	assert.Contains(t, output, fileHeader)
}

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

func TestCSVFormatter_Diff_WithThreshold(t *testing.T) {
	t.Parallel()

	threshold := diffThreshold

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

	diffHeader := "name,current_coverage_%,current_total," +
		"current_covered,base_coverage_%,base_total,base_covered"

	assert.Contains(t, output, "# Diff")
	assert.Contains(t, output, "threshold,meets_threshold,percentage")
	assert.Contains(t, output, "0.50,true,0.25")
	assert.Contains(t, output, "# Diff Changes")
	assert.Contains(t, output, diffHeader)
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

	threshold := diffThreshold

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

func TestCSVFormatter_FullReport(t *testing.T) {
	t.Parallel()

	threshold := diffThreshold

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
