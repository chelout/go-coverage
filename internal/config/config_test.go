package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"

	. "github.com/chelout/go-coverage/internal/config"
	"github.com/chelout/go-coverage/internal/report"
)

func ptr[T any](t T) *T {
	return &t
}

func Test_Config_Validate(t *testing.T) {
	t.Parallel()

	cfg := newValidCfg()
	assert.NoError(t, cfg.Validate())

	cfg = newValidCfg()
	cfg.Profile = ""
	assert.ErrorIs(t, cfg.Validate(), ErrCoverageProfileNotSpecified)

	cfg = newValidCfg()
	cfg.Threshold.File = 101
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.File = -1
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.Package = 101
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.Package = -1
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.Total = 101
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.Total = -1
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Override = []Override{{Threshold: 101}}
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Override = []Override{{Threshold: 100, Path: "("}}
	assert.ErrorIs(t, cfg.Validate(), ErrRegExpNotValid)

	cfg = newValidCfg()
	cfg.Exclude.Paths = []string{"("}
	assert.ErrorIs(t, cfg.Validate(), ErrRegExpNotValid)
}

func TestConfigYamlParse(t *testing.T) {
	t.Parallel()

	zeroCfg := nonZeroConfig()
	data, err := yaml.Marshal(zeroCfg)
	assert.NoError(t, err)
	assert.YAMLEq(t, string(data), nonZeroYaml())

	cfg := Config{}
	err = yaml.Unmarshal([]byte(nonZeroYaml()), &cfg)
	assert.NoError(t, err)
	assert.Equal(t, nonZeroConfig(), cfg)
}

func nonZeroConfig() Config {
	return Config{
		Profile:   "cover.out",
		Threshold: Threshold{100, 100, 100},
		Override:  []Override{{Path: "pathToFile", Threshold: 99}},
		Exclude: Exclude{
			Paths: []string{"path1", "path2"},
		},
		BreakdownFileName: "breakdown.testcoverage",
		Diff: Diff{
			BaseBreakdownFileName: "breakdown.testcoverage",
			Threshold:             ptr(-1.01),
		},
		GithubActionOutput:     true,
		ForceAnnotationComment: false,
		Output: report.OutputConfig{
			Format:              report.FormatJSON,
			FileName:            "report.json",
			ShowFileCoverage:    report.ShowAlways,
			ShowPackageCoverage: report.ShowNever,
			ShowUncoveredLines:  report.ShowAlways,
			ShowDiff:            report.ShowNever,
			ShowAnnotations:     report.ShowAlways,
		},
	}
}

func nonZeroYaml() string {
	return `
profile: cover.out
threshold:
    file: 100
    package: 100
    total: 100
override:
    - threshold: 99
      path: pathToFile
force-annotation-comment: false
exclude:
  paths:
    - path1
    - path2
breakdown-file-name: 'breakdown.testcoverage'
diff:
  base-breakdown-file-name: 'breakdown.testcoverage'
  threshold: -1.01
github-action-output: true
output:
  format: json
  file-name: report.json
  show-file-coverage: always
  show-package-coverage: never
  show-uncovered-lines: always
  show-diff: never
  show-annotations: always`
}

func newValidCfg() Config {
	return Config{Profile: "cover.out"}
}

func TestValidateProfile(t *testing.T) {
	t.Parallel()

	cfg := Config{Profile: "cover.out"}
	assert.NoError(t, cfg.ValidateProfile())

	cfg = Config{}
	assert.ErrorIs(t, cfg.ValidateProfile(), ErrCoverageProfileNotSpecified)
}

func TestValidateThresholds(t *testing.T) {
	t.Parallel()

	cfg := Config{Threshold: Threshold{File: 50, Package: 50, Total: 50}}
	assert.NoError(t, cfg.ValidateThresholds())

	cfg = Config{Threshold: Threshold{File: 101}}
	assert.ErrorIs(t, cfg.ValidateThresholds(), ErrThresholdNotInRange)

	cfg = Config{Override: []Override{{Threshold: 101}}}
	assert.ErrorIs(t, cfg.ValidateThresholds(), ErrThresholdNotInRange)

	cfg = Config{Override: []Override{{Threshold: 80, Path: "("}}}
	assert.ErrorIs(t, cfg.ValidateThresholds(), ErrRegExpNotValid)
}

func TestValidateExclude(t *testing.T) {
	t.Parallel()

	cfg := Config{Exclude: Exclude{Paths: []string{`\.go$`}}}
	assert.NoError(t, cfg.ValidateExclude())

	cfg = Config{Exclude: Exclude{Paths: []string{"("}}}
	assert.ErrorIs(t, cfg.ValidateExclude(), ErrRegExpNotValid)
}

func TestValidateOutput(t *testing.T) {
	t.Parallel()

	cfg := Config{}
	cfg.Output.ApplyDefaults()
	assert.NoError(t, cfg.ValidateOutput())

	cfg = Config{}
	cfg.Output.Format = "xml"
	assert.Error(t, cfg.ValidateOutput())
}

func TestOutputConfigDefaults(t *testing.T) {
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

func TestOutputConfigValidate(t *testing.T) {
	t.Parallel()

	t.Run("valid config", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{Format: report.FormatMarkdown}
		cfg.ApplyDefaults()
		assert.NoError(t, cfg.Validate())
	})

	t.Run("invalid format", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{Format: "xml"}
		assert.Error(t, cfg.Validate())
	})

	t.Run("invalid show mode", func(t *testing.T) {
		t.Parallel()

		cfg := report.OutputConfig{ShowFileCoverage: "sometimes"}
		cfg.ApplyDefaults()
		assert.Error(t, cfg.Validate())
	})
}
