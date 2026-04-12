package pipeline

import (
	"math"

	"github.com/chelout/go-coverage/internal/coverage"
)

// CalculateDiff compares current and base coverage stats, returning files
// where uncovered lines have changed.
func CalculateDiff(current, base []coverage.Stats) []coverage.FileCoverageDiff {
	var res []coverage.FileCoverageDiff

	baseSearchMap := coverage.StatsSearchMap(base)

	for _, s := range current {
		sul := s.UncoveredLinesCount()
		if sul == 0 {
			continue
		}

		if b, found := baseSearchMap[s.Name]; found {
			if sul != b.UncoveredLinesCount() {
				res = append(res, coverage.FileCoverageDiff{Current: s, Base: &b})
			}
		} else {
			res = append(res, coverage.FileCoverageDiff{Current: s})
		}
	}

	return res
}

// TotalPercentageDiff calculates the total coverage percentage difference
// between current and base stats, rounded to two decimal places.
func TotalPercentageDiff(current, base []coverage.Stats) float64 {
	currentStats := coverage.StatsCalcTotal(current)
	baseStats := coverage.StatsCalcTotal(base)

	cp := currentStats.CoveredPercentageFNR()
	bp := baseStats.CoveredPercentageFNR()

	p := cp - bp

	// round to %.2f
	return float64(int(math.Round(p*100))) / 100 //nolint:mnd //relax
}

// TotalLinesMissingCoverage sums up uncovered lines across all diff entries.
func TotalLinesMissingCoverage(diff []coverage.FileCoverageDiff) int {
	r := 0
	for _, d := range diff {
		r += d.Current.UncoveredLinesCount()
	}

	return r
}
