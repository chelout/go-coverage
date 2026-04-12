package config

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/chelout/go-coverage/internal/report"
)

var (
	ErrThresholdNotInRange         = errors.New("threshold must be in range [0 - 100]")
	ErrCoverageProfileNotSpecified = errors.New("coverage profile file not specified")
	ErrRegExpNotValid              = errors.New("regular expression is not valid")
)

type Config struct {
	Profile                string              `yaml:"profile"`
	Debug                  bool                `yaml:"-"`
	SourceDir              string              `yaml:"-"`
	Threshold              Threshold           `yaml:"threshold"`
	Override               []Override          `yaml:"override,omitempty"`
	Exclude                Exclude             `yaml:"exclude"`
	BreakdownFileName      string              `yaml:"breakdown-file-name"`
	GithubActionOutput     bool                `yaml:"github-action-output"`
	Diff                   Diff                `yaml:"diff"`
	ForceAnnotationComment bool                `yaml:"force-annotation-comment"`
	Output                 report.OutputConfig `yaml:"output"`
}

type Threshold struct {
	File    int `yaml:"file"`
	Package int `yaml:"package"`
	Total   int `yaml:"total"`
}

type Override struct {
	Threshold int    `yaml:"threshold"`
	Path      string `yaml:"path"`
}

type Exclude struct {
	Paths []string `yaml:"paths,omitempty"`
}

type Diff struct {
	BaseBreakdownFileName string   `yaml:"base-breakdown-file-name"`
	Threshold             *float64 `yaml:"threshold,omitempty"`
}

// ValidateProfile checks that a coverage profile is specified.
func (c *Config) ValidateProfile() error {
	if c.Profile == "" {
		return ErrCoverageProfileNotSpecified
	}

	return nil
}

// ValidateThresholds checks threshold ranges and override validity.
func (c *Config) ValidateThresholds() error {
	if err := c.validateThresholdRanges(); err != nil {
		return err
	}

	for i, o := range c.Override {
		if !inRange(o.Threshold) {
			return fmt.Errorf("override element[%d] %w", i, ErrThresholdNotInRange)
		}

		if err := validateRegexp(o.Path); err != nil {
			return fmt.Errorf("%w for override element[%d]: %w", ErrRegExpNotValid, i, err)
		}
	}

	return nil
}

// ValidateExclude checks that all exclude path patterns are valid regexps.
func (c *Config) ValidateExclude() error {
	for i, pattern := range c.Exclude.Paths {
		if err := validateRegexp(pattern); err != nil {
			return fmt.Errorf("%w for excluded paths element[%d]: %w", ErrRegExpNotValid, i, err)
		}
	}

	return nil
}

// ValidateOutput checks that the output configuration is valid.
func (c *Config) ValidateOutput() error {
	c.Output.ApplyDefaults()

	if err := c.Output.Validate(); err != nil {
		return fmt.Errorf("output config: %w", err)
	}

	return nil
}

// Validate runs all validators. Backward-compatible aggregate.
func (c *Config) Validate() error {
	c.Output.ApplyDefaults()

	for _, v := range []func() error{
		c.ValidateProfile,
		c.ValidateThresholds,
		c.ValidateExclude,
		c.ValidateOutput,
	} {
		if err := v(); err != nil {
			return err
		}
	}

	return nil
}

func (c *Config) validateThresholdRanges() error {
	if !inRange(c.Threshold.File) {
		return fmt.Errorf("file %w", ErrThresholdNotInRange)
	}

	if !inRange(c.Threshold.Package) {
		return fmt.Errorf("package %w", ErrThresholdNotInRange)
	}

	if !inRange(c.Threshold.Total) {
		return fmt.Errorf("total %w", ErrThresholdNotInRange)
	}

	return nil
}

func validateRegexp(s string) error {
	_, err := regexp.Compile("(?i)" + s)
	return err //nolint:wrapcheck // error is wrapped at level above
}

func inRange(t int) bool { return t >= 0 && t <= 100 }
