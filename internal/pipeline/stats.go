package pipeline

import (
	"strings"

	"go.uber.org/zap"

	"github.com/chelout/go-coverage/internal/config"
	"github.com/chelout/go-coverage/internal/coverage"
)

// GenerateStats parses coverage profiles and calculates per-file statistics.
func GenerateStats(log *zap.Logger, cfg config.Config) ([]coverage.Stats, error) {
	return coverage.GenerateCoverageStats(log, coverage.Config{ //nolint:wrapcheck,lll // err wrapped by caller
		Profiles:               strings.Split(cfg.Profile, ","),
		ExcludePaths:           cfg.Exclude.Paths,
		SourceDir:              cfg.SourceDir,
		ForceAnnotationComment: cfg.ForceAnnotationComment,
	})
}
