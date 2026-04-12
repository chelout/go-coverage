package report_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/report"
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
			Changes: []coverage.FileCoverageDiff{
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
