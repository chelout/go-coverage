package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/report"
)

func TestOutputConfig_ApplyDefaults_Empty(t *testing.T) {
	t.Parallel()

	cfg := report.OutputConfig{}
	cfg.ApplyDefaults()

	assert.Equal(t, report.FormatText, cfg.Format)
	assert.Equal(t, report.ShowThreshold, cfg.ShowFileCoverage)
	assert.Equal(t, report.ShowThreshold, cfg.ShowPackageCoverage)
	assert.Equal(t, report.ShowOnFail, cfg.ShowUncoveredLines)
	assert.Equal(t, report.ShowAuto, cfg.ShowDiff)
	assert.Equal(t, report.ShowAuto, cfg.ShowAnnotations)
}

func TestOutputConfig_ApplyDefaults_PreservesExisting(t *testing.T) {
	t.Parallel()

	cfg := report.OutputConfig{
		Format:              report.FormatJSON,
		ShowFileCoverage:    report.ShowAlways,
		ShowPackageCoverage: report.ShowNever,
		ShowUncoveredLines:  report.ShowAlways,
		ShowDiff:            report.ShowNever,
		ShowAnnotations:     report.ShowAlways,
	}
	cfg.ApplyDefaults()

	assert.Equal(t, report.FormatJSON, cfg.Format)
	assert.Equal(t, report.ShowAlways, cfg.ShowFileCoverage)
	assert.Equal(t, report.ShowNever, cfg.ShowPackageCoverage)
	assert.Equal(t, report.ShowAlways, cfg.ShowUncoveredLines)
	assert.Equal(t, report.ShowNever, cfg.ShowDiff)
	assert.Equal(t, report.ShowAlways, cfg.ShowAnnotations)
}

func TestOutputConfig_Validate_ValidCombinations(t *testing.T) {
	t.Parallel()

	formats := []report.Format{
		report.FormatText, report.FormatMarkdown, report.FormatJSON, report.FormatCSV,
	}

	for _, f := range formats {
		cfg := report.OutputConfig{
			Format:              f,
			ShowFileCoverage:    report.ShowAlways,
			ShowPackageCoverage: report.ShowAlways,
			ShowUncoveredLines:  report.ShowAlways,
			ShowDiff:            report.ShowAlways,
			ShowAnnotations:     report.ShowAlways,
		}
		assert.NoError(t, cfg.Validate(), "format %s should be valid", f)
	}
}

func TestOutputConfig_Validate_InvalidFormat(t *testing.T) {
	t.Parallel()

	cfg := report.OutputConfig{
		Format:              "xml",
		ShowFileCoverage:    report.ShowAlways,
		ShowPackageCoverage: report.ShowAlways,
		ShowUncoveredLines:  report.ShowAlways,
		ShowDiff:            report.ShowAlways,
		ShowAnnotations:     report.ShowAlways,
	}
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid output format")
}

func TestOutputConfig_Validate_InvalidShowMode(t *testing.T) {
	t.Parallel()

	cfg := report.OutputConfig{
		Format:              report.FormatText,
		ShowFileCoverage:    "bad",
		ShowPackageCoverage: report.ShowAlways,
		ShowUncoveredLines:  report.ShowAlways,
		ShowDiff:            report.ShowAlways,
		ShowAnnotations:     report.ShowAlways,
	}
	err := cfg.Validate()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid show mode")
}
