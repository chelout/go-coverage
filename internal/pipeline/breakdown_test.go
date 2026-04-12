package pipeline_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/pipeline"
)

func TestSaveBreakdown(t *testing.T) {
	t.Parallel()

	t.Run("writes serialized stats to file", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "breakdown.testcoverage")
		stats := []coverage.Stats{
			{Name: "pkg/foo.go", Total: 100, Covered: 80},
			{Name: "pkg/bar.go", Total: 50, Covered: 25},
		}

		err := pipeline.SaveBreakdown(path, stats)
		assert.NoError(t, err)

		data, err := os.ReadFile(path)
		assert.NoError(t, err)
		assert.Equal(t, coverage.StatsSerialize(stats), data)
	})

	t.Run("returns error for invalid path", func(t *testing.T) {
		t.Parallel()

		err := pipeline.SaveBreakdown(t.TempDir(), []coverage.Stats{})
		assert.Error(t, err)
	})
}

func TestLoadBreakdown(t *testing.T) {
	t.Parallel()

	t.Run("roundtrip save then load", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "breakdown.testcoverage")
		original := []coverage.Stats{
			{Name: "pkg/foo.go", Total: 100, Covered: 80},
		}

		err := pipeline.SaveBreakdown(path, original)
		assert.NoError(t, err)

		loaded, err := pipeline.LoadBreakdown(path)
		assert.NoError(t, err)
		assert.Equal(t, original, loaded)
	})

	t.Run("returns error for nonexistent file", func(t *testing.T) {
		t.Parallel()

		_, err := pipeline.LoadBreakdown("/nonexistent/path")
		assert.Error(t, err)
	})

	t.Run("returns error for corrupted data", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "bad.testcoverage")
		err := os.WriteFile(path, []byte("not valid data"), 0o600)
		assert.NoError(t, err)

		_, err = pipeline.LoadBreakdown(path)
		assert.Error(t, err)
	})
}
