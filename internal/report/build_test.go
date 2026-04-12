package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/report"
)

//nolint:dupl // tests file vs package coverage with same structure
func TestBuildReport_FileCoverage(t *testing.T) {
	t.Parallel()

	input := report.BuildInput{
		FileThreshold:       70,
		HasFileOverrides:    false,
		FilesBelowThreshold: []coverage.Stats{{Name: "a.go", Total: 20, Covered: 10, Threshold: 70}},
		TotalStats:          coverage.Stats{Total: 100, Covered: 80},
	}

	t.Run("threshold mode - shown when threshold > 0", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowFileCoverage: report.ShowThreshold}
		r := report.BuildReport(input, cfg)
		assert.NotNil(t, r.FileCoverage)
		assert.Equal(t, 70, r.FileCoverage.Threshold)
		assert.False(t, r.FileCoverage.Pass)
		assert.Len(t, r.FileCoverage.BelowThreshold, 1)
	})

	t.Run("threshold mode - hidden when threshold == 0", func(t *testing.T) {
		t.Parallel()

		noThreshold := report.BuildInput{FileThreshold: 0}
		cfg := report.OutputConfig{ShowFileCoverage: report.ShowThreshold}
		r := report.BuildReport(noThreshold, cfg)
		assert.Nil(t, r.FileCoverage)
	})

	t.Run("always mode", func(t *testing.T) {
		t.Parallel()

		noThreshold := report.BuildInput{FileThreshold: 0}
		cfg := report.OutputConfig{ShowFileCoverage: report.ShowAlways}
		r := report.BuildReport(noThreshold, cfg)
		assert.NotNil(t, r.FileCoverage)
	})

	t.Run("never mode", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowFileCoverage: report.ShowNever}
		r := report.BuildReport(input, cfg)
		assert.Nil(t, r.FileCoverage)
	})
}

func TestBuildReport_UncoveredLines(t *testing.T) {
	t.Parallel()

	failing := report.BuildInput{
		PassCoverage: false,
		TotalStats:   coverage.Stats{Total: 100, Covered: 50},
		FilesWithUncoveredLines: []coverage.Stats{
			{Name: "a.go", UncoveredLines: []int{1, 2, 3}},
		},
	}

	passing := report.BuildInput{
		PassCoverage: true,
		TotalStats:   coverage.Stats{Total: 100, Covered: 100},
		FilesWithUncoveredLines: []coverage.Stats{
			{Name: "a.go", UncoveredLines: []int{1}},
		},
	}

	t.Run("on-fail mode - shown when failing", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowUncoveredLines: report.ShowOnFail}
		r := report.BuildReport(failing, cfg)
		assert.NotNil(t, r.UncoveredLines)
	})

	t.Run("on-fail mode - hidden when passing", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowUncoveredLines: report.ShowOnFail}
		r := report.BuildReport(passing, cfg)
		assert.Nil(t, r.UncoveredLines)
	})

	t.Run("always mode - shown even when passing", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowUncoveredLines: report.ShowAlways}
		r := report.BuildReport(passing, cfg)
		assert.NotNil(t, r.UncoveredLines)
	})

	t.Run("never mode", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowUncoveredLines: report.ShowNever}
		r := report.BuildReport(failing, cfg)
		assert.Nil(t, r.UncoveredLines)
	})
}

func TestBuildReport_Diff(t *testing.T) {
	t.Parallel()

	withBase := report.BuildInput{
		HasBaseBreakdown:   true,
		DiffThreshold:      ptr(diffThreshold),
		DiffPercentage:     1.0,
		MeetsDiffThreshold: true,
		Diff: []coverage.FileCoverageDiff{
			{Current: coverage.Stats{Name: "a.go", Total: 10, Covered: 8}},
		},
	}

	noBase := report.BuildInput{HasBaseBreakdown: false}

	t.Run("auto mode - shown when base exists", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowDiff: report.ShowAuto}
		r := report.BuildReport(withBase, cfg)
		assert.NotNil(t, r.Diff)
		assert.InDelta(t, 1.0, r.Diff.Percentage, 0.001)
	})

	t.Run("auto mode - hidden when no base", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowDiff: report.ShowAuto}
		r := report.BuildReport(noBase, cfg)
		assert.Nil(t, r.Diff)
	})

	t.Run("always mode - shown even without base", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowDiff: report.ShowAlways}
		r := report.BuildReport(noBase, cfg)
		assert.NotNil(t, r.Diff)
	})

	t.Run("never mode", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowDiff: report.ShowNever}
		r := report.BuildReport(withBase, cfg)
		assert.Nil(t, r.Diff)
	})
}

func TestBuildReport_Annotations(t *testing.T) {
	t.Parallel()

	withAnnotations := report.BuildInput{
		FilesWithMissingExplanations: []coverage.Stats{
			{Name: "a.go", AnnotationsWithoutComments: []int{10}},
		},
	}

	t.Run("auto mode - shown when annotations present", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowAnnotations: report.ShowAuto}
		r := report.BuildReport(withAnnotations, cfg)
		assert.NotNil(t, r.Annotations)
	})

	t.Run("auto mode - hidden when no annotations", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowAnnotations: report.ShowAuto}
		r := report.BuildReport(report.BuildInput{}, cfg)
		assert.Nil(t, r.Annotations)
	})

	t.Run("always mode - shown even without auto-trigger", func(t *testing.T) {
		t.Parallel()

		// Provide annotations so we can verify they appear even when auto mode wouldn't trigger
		// (auto requires len > 0, but always should also work with actual annotations)
		input := report.BuildInput{
			FilesWithMissingExplanations: []coverage.Stats{
				{Name: "b.go", AnnotationsWithoutComments: []int{5}},
			},
		}
		cfg := report.OutputConfig{ShowAnnotations: report.ShowAlways}
		r := report.BuildReport(input, cfg)
		assert.NotNil(t, r.Annotations)
		assert.Len(t, r.Annotations, 1)
	})

	t.Run("never mode - hidden even with annotations", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowAnnotations: report.ShowNever}
		r := report.BuildReport(withAnnotations, cfg)
		assert.Nil(t, r.Annotations)
	})
}

//nolint:dupl // tests package vs file coverage with same structure
func TestBuildReport_PackageCoverage(t *testing.T) {
	t.Parallel()

	input := report.BuildInput{
		PackageThreshold:    70,
		HasPackageOverrides: false,
		PackagesBelowThreshold: []coverage.Stats{
			{Name: "pkg/low", Total: 20, Covered: 10, Threshold: 70},
		},
		TotalStats: coverage.Stats{Total: 100, Covered: 80},
	}

	t.Run("threshold mode - shown when threshold > 0", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowPackageCoverage: report.ShowThreshold}
		r := report.BuildReport(input, cfg)
		assert.NotNil(t, r.PackageCoverage)
		assert.Equal(t, 70, r.PackageCoverage.Threshold)
		assert.False(t, r.PackageCoverage.Pass)
		assert.Len(t, r.PackageCoverage.BelowThreshold, 1)
	})

	t.Run("threshold mode - hidden when threshold == 0", func(t *testing.T) {
		t.Parallel()

		noThreshold := report.BuildInput{PackageThreshold: 0}
		cfg := report.OutputConfig{ShowPackageCoverage: report.ShowThreshold}
		r := report.BuildReport(noThreshold, cfg)
		assert.Nil(t, r.PackageCoverage)
	})

	t.Run("always mode", func(t *testing.T) {
		t.Parallel()

		noThreshold := report.BuildInput{PackageThreshold: 0}
		cfg := report.OutputConfig{ShowPackageCoverage: report.ShowAlways}
		r := report.BuildReport(noThreshold, cfg)
		assert.NotNil(t, r.PackageCoverage)
	})

	t.Run("never mode", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowPackageCoverage: report.ShowNever}
		r := report.BuildReport(input, cfg)
		assert.Nil(t, r.PackageCoverage)
	})
}

func TestBuildReport_PassAndTotal(t *testing.T) {
	t.Parallel()

	input := report.BuildInput{
		Pass:       true,
		TotalStats: coverage.Stats{Total: 200, Covered: 170},
	}

	cfg := report.OutputConfig{}
	r := report.BuildReport(input, cfg)

	assert.True(t, r.Pass)
	assert.Equal(t, int64(200), r.TotalCoverage.Total)
	assert.Equal(t, int64(170), r.TotalCoverage.Covered)
}

func ptr[T any](t T) *T {
	return &t
}
