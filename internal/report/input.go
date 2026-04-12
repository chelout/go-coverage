package report

import "github.com/chelout/go-coverage/internal/coverage"

// BuildInput contains all the data needed to build a report.
// This replaces the direct dependency on check.AnalyzeResult.
type BuildInput struct {
	Pass                         bool
	PassCoverage                 bool
	TotalStats                   coverage.Stats
	FileThreshold                int
	PackageThreshold             int
	HasFileOverrides             bool
	HasPackageOverrides          bool
	FilesBelowThreshold          []coverage.Stats
	PackagesBelowThreshold       []coverage.Stats
	FilesWithUncoveredLines      []coverage.Stats
	FilesWithMissingExplanations []coverage.Stats
	HasBaseBreakdown             bool
	DiffThreshold                *float64
	MeetsDiffThreshold           bool
	DiffPercentage               float64
	Diff                         []coverage.FileCoverageDiff
}
