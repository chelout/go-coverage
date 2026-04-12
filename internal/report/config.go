package report

import "fmt"

// ShowMode controls when a report section is displayed.
type ShowMode string

const (
	ShowAlways    ShowMode = "always"
	ShowNever     ShowMode = "never"
	ShowThreshold ShowMode = "threshold" // default for file/package coverage
	ShowOnFail    ShowMode = "on-fail"   // default for uncovered lines
	ShowAuto      ShowMode = "auto"      // default for diff, annotations
)

// Format specifies an output format.
type Format string

const (
	FormatText     Format = "text"
	FormatMarkdown Format = "markdown"
	FormatJSON     Format = "json"
	FormatCSV      Format = "csv"
)

// OutputConfig controls output format and section visibility.
type OutputConfig struct {
	Format              Format   `yaml:"format"`
	FileName            string   `yaml:"file-name"`
	ShowFileCoverage    ShowMode `yaml:"show-file-coverage"`
	ShowPackageCoverage ShowMode `yaml:"show-package-coverage"`
	ShowUncoveredLines  ShowMode `yaml:"show-uncovered-lines"`
	ShowDiff            ShowMode `yaml:"show-diff"`
	ShowAnnotations     ShowMode `yaml:"show-annotations"`
}

// ApplyDefaults sets zero-value fields to their defaults.
func (c *OutputConfig) ApplyDefaults() {
	if c.Format == "" {
		c.Format = FormatText
	}

	if c.ShowFileCoverage == "" {
		c.ShowFileCoverage = ShowThreshold
	}

	if c.ShowPackageCoverage == "" {
		c.ShowPackageCoverage = ShowThreshold
	}

	if c.ShowUncoveredLines == "" {
		c.ShowUncoveredLines = ShowOnFail
	}

	if c.ShowDiff == "" {
		c.ShowDiff = ShowAuto
	}

	if c.ShowAnnotations == "" {
		c.ShowAnnotations = ShowAuto
	}
}

// Validate checks that all OutputConfig values are valid.
func (c *OutputConfig) Validate() error {
	validFormats := map[Format]bool{
		FormatText: true, FormatMarkdown: true, FormatJSON: true, FormatCSV: true,
	}
	if !validFormats[c.Format] {
		return fmt.Errorf("invalid output format: %s", c.Format)
	}

	validShowModes := map[ShowMode]bool{
		ShowAlways: true, ShowNever: true, ShowThreshold: true, ShowOnFail: true, ShowAuto: true,
	}

	for _, mode := range []ShowMode{
		c.ShowFileCoverage, c.ShowPackageCoverage, c.ShowUncoveredLines, c.ShowDiff, c.ShowAnnotations,
	} {
		if !validShowModes[mode] {
			return fmt.Errorf("invalid show mode: %s", mode)
		}
	}

	return nil
}
