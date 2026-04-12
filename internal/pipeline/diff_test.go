package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/pipeline"
)

func TestCalculateDiff(t *testing.T) {
	t.Parallel()

	t.Run("identical stats produce empty diff", func(t *testing.T) {
		t.Parallel()

		stats := []coverage.Stats{
			{Name: "foo.go", Total: 10, Covered: 10},
		}
		diff := pipeline.CalculateDiff(stats, stats)
		assert.Empty(t, diff)
	})

	t.Run("new file not in base appears in diff", func(t *testing.T) {
		t.Parallel()

		current := []coverage.Stats{
			{Name: "new.go", Total: 10, Covered: 5, UncoveredLines: []int{1, 2}},
		}
		diff := pipeline.CalculateDiff(current, nil)
		assert.Len(t, diff, 1)
		assert.Equal(t, "new.go", diff[0].Current.Name)
		assert.Nil(t, diff[0].Base)
	})

	t.Run("changed uncovered lines appear in diff", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{
			{Name: "foo.go", Total: 10, Covered: 8, UncoveredLines: []int{1}},
		}
		current := []coverage.Stats{
			{Name: "foo.go", Total: 10, Covered: 5, UncoveredLines: []int{1, 2, 3}},
		}
		diff := pipeline.CalculateDiff(current, base)
		assert.Len(t, diff, 1)
		assert.NotNil(t, diff[0].Base)
	})

	t.Run("fully covered file excluded from diff", func(t *testing.T) {
		t.Parallel()

		current := []coverage.Stats{
			{Name: "foo.go", Total: 10, Covered: 10},
		}
		diff := pipeline.CalculateDiff(current, nil)
		assert.Empty(t, diff)
	})
}

func TestTotalPercentageDiff(t *testing.T) {
	t.Parallel()

	t.Run("same stats produce zero diff", func(t *testing.T) {
		t.Parallel()

		stats := []coverage.Stats{{Name: "foo.go", Total: 100, Covered: 50}}
		assert.Equal(t, 0.0, pipeline.TotalPercentageDiff(stats, stats)) //nolint:testifylint //relax
	})

	t.Run("increased coverage produces positive diff", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{{Name: "foo.go", Total: 10, Covered: 1}}
		current := []coverage.Stats{{Name: "foo.go", Total: 10, Covered: 8}}
		assert.InDelta(t, 70.0, pipeline.TotalPercentageDiff(current, base), 0.001)
	})

	t.Run("empty base", func(t *testing.T) {
		t.Parallel()

		current := []coverage.Stats{{Name: "foo.go", Total: 10, Covered: 5}}
		diff := pipeline.TotalPercentageDiff(current, nil)
		assert.InDelta(t, 50.0, diff, 0.001)
	})
}

func TestTotalLinesMissingCoverage(t *testing.T) {
	t.Parallel()

	diff := []coverage.FileCoverageDiff{
		{Current: coverage.Stats{Total: 10, Covered: 8}},
		{Current: coverage.Stats{Total: 5, Covered: 4}},
	}
	assert.Equal(t, 3, pipeline.TotalLinesMissingCoverage(diff))
}
