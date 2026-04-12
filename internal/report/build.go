package report

// BuildReport filters BuildInput through OutputConfig to produce
// a Report containing only sections that should be displayed.
func BuildReport(input BuildInput, cfg OutputConfig) Report {
	r := Report{
		Pass:          input.Pass,
		TotalCoverage: input.TotalStats,
	}

	if shouldShowFileCoverage(input, cfg) {
		r.FileCoverage = &CoverageSection{
			Threshold:      input.FileThreshold,
			HasOverrides:   input.HasFileOverrides,
			Pass:           len(input.FilesBelowThreshold) == 0,
			BelowThreshold: input.FilesBelowThreshold,
		}
	}

	if shouldShowPackageCoverage(input, cfg) {
		r.PackageCoverage = &CoverageSection{
			Threshold:      input.PackageThreshold,
			HasOverrides:   input.HasPackageOverrides,
			Pass:           len(input.PackagesBelowThreshold) == 0,
			BelowThreshold: input.PackagesBelowThreshold,
		}
	}

	if shouldShowUncoveredLines(input, cfg) {
		r.UncoveredLines = input.FilesWithUncoveredLines
	}

	if shouldShowDiff(input, cfg) {
		r.Diff = &DiffSection{
			Threshold:      input.DiffThreshold,
			MeetsThreshold: input.MeetsDiffThreshold,
			Percentage:     input.DiffPercentage,
			Changes:        input.Diff,
		}
	}

	if shouldShowAnnotations(input, cfg) {
		r.Annotations = input.FilesWithMissingExplanations
	}

	return r
}

func shouldShowFileCoverage(input BuildInput, cfg OutputConfig) bool {
	switch cfg.ShowFileCoverage { //nolint:exhaustive // default handles remaining modes
	case ShowAlways:
		return true
	case ShowNever:
		return false
	default: // ShowThreshold
		return input.FileThreshold > 0 || input.HasFileOverrides
	}
}

func shouldShowPackageCoverage(input BuildInput, cfg OutputConfig) bool {
	switch cfg.ShowPackageCoverage { //nolint:exhaustive // default handles remaining modes
	case ShowAlways:
		return true
	case ShowNever:
		return false
	default: // ShowThreshold
		return input.PackageThreshold > 0 || input.HasPackageOverrides
	}
}

func shouldShowUncoveredLines(input BuildInput, cfg OutputConfig) bool {
	switch cfg.ShowUncoveredLines { //nolint:exhaustive // default handles remaining modes
	case ShowAlways:
		return true
	case ShowNever:
		return false
	default: // ShowOnFail
		return !input.PassCoverage && len(input.FilesWithUncoveredLines) > 0
	}
}

func shouldShowDiff(input BuildInput, cfg OutputConfig) bool {
	switch cfg.ShowDiff { //nolint:exhaustive // default handles remaining modes
	case ShowAlways:
		return true
	case ShowNever:
		return false
	default: // ShowAuto
		return input.HasBaseBreakdown
	}
}

func shouldShowAnnotations(input BuildInput, cfg OutputConfig) bool {
	switch cfg.ShowAnnotations { //nolint:exhaustive // default handles remaining modes
	case ShowAlways:
		return true
	case ShowNever:
		return false
	default: // ShowAuto
		return len(input.FilesWithMissingExplanations) > 0
	}
}
