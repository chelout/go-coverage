package pipeline_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/chelout/go-coverage/internal/config"
	"github.com/chelout/go-coverage/internal/pipeline"
)

const (
	testdataDir = "../../testdata/"
	profileOK   = testdataDir + "ok.profile"
	profileNOK  = testdataDir + "nok.profile"
	sourceDir   = "../../"
)

func TestGenerateStats(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		return
	}

	t.Run("valid profile returns stats", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{Profile: profileOK, SourceDir: sourceDir}
		stats, err := pipeline.GenerateStats(zap.NewNop(), cfg)
		assert.NoError(t, err)
		assert.NotEmpty(t, stats)
	})

	t.Run("invalid profile returns error", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{Profile: profileNOK}
		_, err := pipeline.GenerateStats(zap.NewNop(), cfg)
		assert.Error(t, err)
	})

	t.Run("empty profile returns error", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{}
		_, err := pipeline.GenerateStats(zap.NewNop(), cfg)
		assert.Error(t, err)
	})
}
