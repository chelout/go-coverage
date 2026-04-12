package report

import (
	"github.com/chelout/go-coverage/internal/coverage"
)

// Report is a view model containing only sections that should be displayed.
// nil pointer fields indicate a section is hidden.
type Report struct {
	Pass          bool           `json:"pass"`
	TotalCoverage coverage.Stats `json:"total_coverage"`

	FileCoverage    *CoverageSection `json:"file_coverage,omitempty"`
	PackageCoverage *CoverageSection `json:"package_coverage,omitempty"`
	UncoveredLines  []coverage.Stats `json:"uncovered_lines,omitempty"`
	Diff            *DiffSection     `json:"diff,omitempty"`
	Annotations     []coverage.Stats `json:"annotations,omitempty"`
}

// CoverageSection holds threshold check results for files or packages.
type CoverageSection struct {
	Threshold      int              `json:"threshold"`
	HasOverrides   bool             `json:"has_overrides,omitempty"`
	Pass           bool             `json:"pass"`
	BelowThreshold []coverage.Stats `json:"below_threshold,omitempty"`
}

// DiffSection holds coverage difference data between current and base branches.
type DiffSection struct {
	Threshold      *float64                    `json:"threshold,omitempty"`
	MeetsThreshold bool                        `json:"meets_threshold"`
	Percentage     float64                     `json:"percentage"`
	Changes        []coverage.FileCoverageDiff `json:"changes,omitempty"`
}
