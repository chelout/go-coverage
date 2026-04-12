package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/report"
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

		thr := diffThreshold
		r := report.Report{
			Diff: &report.DiffSection{
				Threshold:      &thr,
				MeetsThreshold: true,
				Percentage:     1.5,
			},
		}
		assert.NotNil(t, r.Diff)
		assert.InDelta(t, 1.5, r.Diff.Percentage, 1e-9)
	})
}
