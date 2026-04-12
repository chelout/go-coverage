package check

import (
	"strings"

	"github.com/chelout/go-coverage/internal/config"
	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/pipeline"
	"github.com/chelout/go-coverage/internal/report"
)

// BuildInput converts an AnalyzeResult to a report.BuildInput.
func BuildInput(result AnalyzeResult) report.BuildInput {
	return report.BuildInput{
		Pass:                         result.Pass(),
		PassCoverage:                 result.PassCoverage(),
		TotalStats:                   result.TotalStats,
		FileThreshold:                result.Threshold.File,
		PackageThreshold:             result.Threshold.Package,
		HasFileOverrides:             result.HasFileOverrides,
		HasPackageOverrides:          result.HasPackageOverrides,
		FilesBelowThreshold:          result.FilesBelowThreshold,
		PackagesBelowThreshold:       result.PackagesBelowThreshold,
		FilesWithUncoveredLines:      result.FilesWithUncoveredLines,
		FilesWithMissingExplanations: result.FilesWithMissingExplanations,
		HasBaseBreakdown:             result.HasBaseBreakdown,
		DiffThreshold:                result.DiffThreshold,
		MeetsDiffThreshold:           result.MeetsDiffThreshold(),
		DiffPercentage:               result.DiffPercentage,
		Diff:                         result.Diff,
	}
}

func Analyze(cfg config.Config, current, base []coverage.Stats) AnalyzeResult {
	thr := cfg.Threshold
	overrideRules := compileOverridePathRules(cfg)
	hasFileOverrides, hasPackageOverrides := detectOverrides(cfg.Override)

	var filesWithMissingExplanations []coverage.Stats
	if cfg.ForceAnnotationComment {
		filesWithMissingExplanations = coverage.StatsFilterWithMissingExplanations(current)
	}

	return AnalyzeResult{
		Threshold:           thr,
		DiffThreshold:       cfg.Diff.Threshold,
		HasFileOverrides:    hasFileOverrides,
		HasPackageOverrides: hasPackageOverrides,
		FilesBelowThreshold: checkCoverageStatsBelowThreshold(current, thr.File, overrideRules),
		PackagesBelowThreshold: checkCoverageStatsBelowThreshold(
			makePackageStats(current), thr.Package, overrideRules,
		),
		FilesWithUncoveredLines:      coverage.StatsFilterWithUncoveredLines(current),
		FilesWithMissingExplanations: filesWithMissingExplanations,
		TotalStats:                   coverage.StatsCalcTotal(current),
		HasBaseBreakdown:             len(base) > 0,
		Diff:                         pipeline.CalculateDiff(current, base),
		DiffPercentage:               pipeline.TotalPercentageDiff(current, base),
	}
}

func detectOverrides(overrides []config.Override) (bool, bool) {
	hasFileOverrides := false
	hasPackageOverrides := false

	for _, override := range overrides {
		if strings.HasSuffix(override.Path, ".go") || strings.HasSuffix(override.Path, ".go$") {
			hasFileOverrides = true
		} else {
			hasPackageOverrides = true
		}
	}

	return hasFileOverrides, hasPackageOverrides
}
