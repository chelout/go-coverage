package pipeline

import (
	"fmt"
	"os"

	"github.com/chelout/go-coverage/internal/coverage"
)

// SaveBreakdown serializes coverage stats and writes them to a file.
func SaveBreakdown(path string, stats []coverage.Stats) error {
	//nolint:mnd,wrapcheck,gosec // relax
	return os.WriteFile(path, coverage.StatsSerialize(stats), 0o644)
}

// LoadBreakdown reads a breakdown file and deserializes coverage stats.
func LoadBreakdown(path string) ([]coverage.Stats, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading breakdown file failed: %w", err)
	}

	stats, err := coverage.StatsDeserialize(data)
	if err != nil {
		return nil, fmt.Errorf("deserializing breakdown file failed: %w", err)
	}

	return stats, nil
}
