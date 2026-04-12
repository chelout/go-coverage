package check_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/chelout/go-coverage/internal/check"
	"github.com/chelout/go-coverage/internal/config"
	"github.com/chelout/go-coverage/internal/coverage"
)

func TestBuildInput(t *testing.T) {
	t.Parallel()

	diffThreshold := 5.0
	analyzeResult := AnalyzeResult{
		Threshold:              config.Threshold{Total: 80, File: 60, Package: 70},
		DiffThreshold:          &diffThreshold,
		FilesBelowThreshold:    []coverage.Stats{{Name: "low-file.go", Total: 10, Covered: 1}},
		PackagesBelowThreshold: []coverage.Stats{{Name: "low-pkg", Total: 20, Covered: 2}},
		FilesWithUncoveredLines: []coverage.Stats{
			{Name: "uncovered.go", Total: 10, Covered: 5, UncoveredLines: []int{1, 2}},
		},
		FilesWithMissingExplanations: []coverage.Stats{
			{Name: "missing.go", Total: 10, Covered: 10, AnnotationsWithoutComments: []int{3}},
		},
		TotalStats:          coverage.Stats{Name: "", Total: 100, Covered: 75},
		HasBaseBreakdown:    true,
		Diff: []coverage.FileCoverageDiff{
			{Current: coverage.Stats{Name: "f.go", Total: 10, Covered: 8}},
		},
		DiffPercentage:      12.5,
		HasFileOverrides:    true,
		HasPackageOverrides: true,
	}

	input := BuildInput(analyzeResult)

	assert.Equal(t, analyzeResult.Pass(), input.Pass)
	assert.Equal(t, analyzeResult.PassCoverage(), input.PassCoverage)
	assert.Equal(t, analyzeResult.TotalStats, input.TotalStats)
	assert.Equal(t, analyzeResult.Threshold.File, input.FileThreshold)
	assert.Equal(t, analyzeResult.Threshold.Package, input.PackageThreshold)
	assert.Equal(t, analyzeResult.HasFileOverrides, input.HasFileOverrides)
	assert.Equal(t, analyzeResult.HasPackageOverrides, input.HasPackageOverrides)
	assert.Equal(t, analyzeResult.FilesBelowThreshold, input.FilesBelowThreshold)
	assert.Equal(t, analyzeResult.PackagesBelowThreshold, input.PackagesBelowThreshold)
	assert.Equal(t, analyzeResult.FilesWithUncoveredLines, input.FilesWithUncoveredLines)
	assert.Equal(t, analyzeResult.FilesWithMissingExplanations, input.FilesWithMissingExplanations)
	assert.Equal(t, analyzeResult.HasBaseBreakdown, input.HasBaseBreakdown)
	assert.Equal(t, analyzeResult.DiffThreshold, input.DiffThreshold)
	assert.Equal(t, analyzeResult.MeetsDiffThreshold(), input.MeetsDiffThreshold)
	assert.InDelta(t, analyzeResult.DiffPercentage, input.DiffPercentage, 0.001)
	assert.Equal(t, analyzeResult.Diff, input.Diff)
}

func Test_Analyze(t *testing.T) {
	t.Parallel()

	prefix := "organization.org/" + randName()

	t.Run("nil coverage stats", func(t *testing.T) {
		t.Parallel()

		result := Analyze(config.Config{}, nil, nil)
		assert.Empty(t, result.FilesBelowThreshold)
		assert.Empty(t, result.PackagesBelowThreshold)
		assert.Equal(t, 0, result.TotalStats.CoveredPercentage())
	})

	t.Run("total coverage above threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{Total: 10}},
			randStats(prefix, 10, 100),
			nil,
		)
		assert.True(t, result.Pass())
		assertPrefix(t, result, prefix, false)

		result = Analyze(
			config.Config{Threshold: config.Threshold{Total: 10}},
			randStats(prefix, 10, 100),
			nil,
		)
		assert.True(t, result.Pass())
		assertPrefix(t, result, prefix, true)
	})

	t.Run("total coverage below threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{Total: 10}},
			randStats(prefix, 0, 9),
			nil,
		)
		assert.False(t, result.Pass())
	})

	t.Run("files coverage above threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{File: 10}},
			randStats(prefix, 10, 100),
			nil,
		)
		assert.True(t, result.Pass())
		assertPrefix(t, result, prefix, false)
	})

	t.Run("files coverage below threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{File: 10}},
			mergeStats(
				randStats(prefix, 0, 9),
				randStats(prefix, 10, 100),
			),
			nil,
		)
		assert.NotEmpty(t, result.FilesBelowThreshold)
		assert.Empty(t, result.PackagesBelowThreshold)
		assert.False(t, result.Pass())
		assertPrefix(t, result, prefix, true)
	})

	t.Run("package coverage above threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{Package: 10}},
			randStats(prefix, 10, 100),
			nil,
		)
		assert.True(t, result.Pass())
		assertPrefix(t, result, prefix, false)
	})

	t.Run("package coverage below threshold", func(t *testing.T) {
		t.Parallel()

		result := Analyze(
			config.Config{Threshold: config.Threshold{Package: 10}},
			mergeStats(
				randStats(prefix, 0, 9),
				randStats(prefix, 10, 100),
			),
			nil,
		)
		assert.Empty(t, result.FilesBelowThreshold)
		assert.NotEmpty(t, result.PackagesBelowThreshold)
		assert.False(t, result.Pass())
		assertPrefix(t, result, prefix, true)
	})

	t.Run("diff stats", func(t *testing.T) {
		t.Parallel()

		stats := randStats(prefix, 10, 100)

		cfg := config.Config{}
		result := Analyze(cfg, stats, stats)
		assert.Empty(t, result.Diff)
		assert.True(t, result.Pass())
		assert.Equal(t, 0.0, result.DiffPercentage) //nolint:testifylint //relax
	})

	t.Run("diff below threshold", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{{Name: "foo", Total: 10, Covered: 1}}
		stats := []coverage.Stats{{Name: "foo", Total: 10, Covered: 8}}

		cfg := config.Config{
			Diff: config.Diff{Threshold: ptr(999.0)},
		}
		result := Analyze(cfg, stats, base)
		assert.NotEmpty(t, result.Diff)
		assert.False(t, result.Pass())
		assert.False(t, result.MeetsDiffThreshold())
		assert.Equal(t, 70.0, result.DiffPercentage) //nolint:testifylint //relax
	})

	t.Run("diff above threshold", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{{Name: "foo", Total: 10, Covered: 1}}
		stats := []coverage.Stats{{Name: "foo", Total: 10, Covered: 8}}

		cfg := config.Config{
			Diff: config.Diff{Threshold: ptr(1.0)},
		}
		result := Analyze(cfg, stats, base)
		assert.NotEmpty(t, result.Diff)
		assert.True(t, result.Pass())
		assert.True(t, result.MeetsDiffThreshold())
		assert.Equal(t, 70.0, result.DiffPercentage) //nolint:testifylint //relax
	})

	t.Run("diff above threshold (small diff)", func(t *testing.T) {
		t.Parallel()

		base := []coverage.Stats{{Name: "foo", Total: 10000, Covered: 9999}}
		stats := []coverage.Stats{{Name: "foo", Total: 10000, Covered: 10000}}

		cfg := config.Config{
			Diff: config.Diff{Threshold: ptr(0.0)},
		}
		result := Analyze(cfg, stats, base)
		assert.True(t, result.Pass())
		assert.True(t, result.MeetsDiffThreshold())
		assert.Equal(t, 0.01, result.DiffPercentage) //nolint:testifylint //relax
	})

	t.Run("missing explanations for coverage-ignore", func(t *testing.T) {
		t.Parallel()

		// Create a stat with missing explanations
		stats := []coverage.Stats{
			{
				Name:                       prefix + "/foo.go",
				Total:                      100,
				Covered:                    100,
				AnnotationsWithoutComments: []int{10},
			},
		}

		// When explanations are not required, the check should pass
		cfg := config.Config{
			ForceAnnotationComment: false,
		}
		result := Analyze(cfg, stats, nil)
		assert.True(t, result.Pass())
		assert.Empty(t, result.FilesWithMissingExplanations)

		// When explanations are required, the check should fail
		cfg = config.Config{
			ForceAnnotationComment: true,
		}
		result = Analyze(cfg, stats, nil)
		assert.False(t, result.Pass())
		assert.True(t, result.PassCoverage())
		assert.NotEmpty(t, result.FilesWithMissingExplanations)
	})
}
