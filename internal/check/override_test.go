package check_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/chelout/go-coverage/internal/check"
	"github.com/chelout/go-coverage/internal/config"
	"github.com/chelout/go-coverage/internal/coverage"
)

func TestDetectOverrides(t *testing.T) {
	t.Parallel()

	t.Run("empty overrides", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{}
		result := Analyze(cfg, []coverage.Stats{{Name: "pkg/foo.go", Total: 10, Covered: 10}}, nil)
		assert.False(t, result.HasFileOverrides)
		assert.False(t, result.HasPackageOverrides)
	})

	t.Run("only file overrides", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{
			Override: []config.Override{
				{Path: "pkg/foo.go$", Threshold: 50},
			},
		}
		result := Analyze(cfg, []coverage.Stats{{Name: "pkg/foo.go", Total: 10, Covered: 10}}, nil)
		assert.True(t, result.HasFileOverrides)
		assert.False(t, result.HasPackageOverrides)
	})

	t.Run("only package overrides", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{
			Override: []config.Override{
				{Path: "pkg/internal", Threshold: 80},
			},
		}
		result := Analyze(cfg, []coverage.Stats{{Name: "pkg/internal/a.go", Total: 10, Covered: 10}}, nil)
		assert.False(t, result.HasFileOverrides)
		assert.True(t, result.HasPackageOverrides)
	})

	t.Run("mixed overrides", func(t *testing.T) {
		t.Parallel()

		cfg := config.Config{
			Override: []config.Override{
				{Path: "pkg/foo.go$", Threshold: 50},
				{Path: "pkg/internal", Threshold: 80},
			},
		}
		result := Analyze(cfg, []coverage.Stats{{Name: "pkg/foo.go", Total: 10, Covered: 10}}, nil)
		assert.True(t, result.HasFileOverrides)
		assert.True(t, result.HasPackageOverrides)
	})
}
