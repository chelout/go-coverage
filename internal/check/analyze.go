package check

import (
	"maps"
	"slices"
	"strings"

	"github.com/chelout/go-coverage/internal/config"
	"github.com/chelout/go-coverage/internal/coverage"
)

type AnalyzeResult struct {
	Threshold                    config.Threshold
	DiffThreshold                *float64
	FilesBelowThreshold          []coverage.Stats
	PackagesBelowThreshold       []coverage.Stats
	FilesWithUncoveredLines      []coverage.Stats
	FilesWithMissingExplanations []coverage.Stats
	TotalStats                   coverage.Stats
	HasBaseBreakdown             bool
	Diff                         []coverage.FileCoverageDiff
	DiffPercentage               float64
	HasFileOverrides             bool
	HasPackageOverrides          bool
}

func (r *AnalyzeResult) Pass() bool {
	return r.PassCoverage() &&
		len(r.FilesWithMissingExplanations) == 0
}

// PassCoverage returns true if all coverage thresholds are met, ignoring annotation completeness.
func (r *AnalyzeResult) PassCoverage() bool {
	return r.MeetsTotalCoverage() &&
		len(r.FilesBelowThreshold) == 0 &&
		len(r.PackagesBelowThreshold) == 0 &&
		r.MeetsDiffThreshold()
}

func (r *AnalyzeResult) MeetsDiffThreshold() bool {
	if r.DiffThreshold == nil || !r.HasBaseBreakdown {
		return true
	}

	return *r.DiffThreshold <= r.DiffPercentage
}

func (r *AnalyzeResult) MeetsTotalCoverage() bool {
	return r.TotalStats.Total == 0 || r.TotalStats.CoveredPercentage() >= r.Threshold.Total
}

func packageForFile(filename string) string {
	i := strings.LastIndex(filename, "/")
	if i == -1 {
		return filename
	}

	return filename[:i]
}

func checkCoverageStatsBelowThreshold(
	coverageStats []coverage.Stats,
	threshold int,
	overrideRules []regRule,
) []coverage.Stats {
	var belowThreshold []coverage.Stats

	for _, s := range coverageStats {
		thr := threshold
		if override, ok := matches(overrideRules, s.Name); ok {
			thr = override
		}

		if s.CoveredPercentage() < thr {
			s.Threshold = thr
			belowThreshold = append(belowThreshold, s)
		}
	}

	return belowThreshold
}

func makePackageStats(coverageStats []coverage.Stats) []coverage.Stats {
	packageStats := make(map[string]coverage.Stats)

	for _, stats := range coverageStats {
		pkg := packageForFile(stats.Name)

		var pkgStats coverage.Stats
		if s, ok := packageStats[pkg]; ok {
			pkgStats = s
		} else {
			pkgStats = coverage.Stats{Name: pkg}
		}

		pkgStats.Total += stats.Total
		pkgStats.Covered += stats.Covered
		packageStats[pkg] = pkgStats
	}

	return slices.Collect(maps.Values(packageStats))
}
