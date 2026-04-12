package main

import (
	"fmt"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/chelout/go-coverage/internal/config"
)

var configPath string //nolint:gochecknoglobals // cobra pattern

var (
	logFormat string //nolint:gochecknoglobals // cobra pattern
	noColor   bool   //nolint:gochecknoglobals // cobra pattern
)

var rootCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:     "go-coverage",
	Short:   "Go test coverage analysis tool",
	Version: Version,
	PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
		if configPath != "" {
			viper.SetConfigFile(configPath)

			if err := viper.ReadInConfig(); err != nil {
				return fmt.Errorf("failed loading config from file: %w", err)
			}
		}

		return nil
	},
	// No RunE — root command shows help when no subcommand is given.
}

// bindFlag binds a cobra flag to a viper key.
func bindFlag(key string, f *pflag.Flag) {
	viper.BindPFlag(key, f) //nolint:errcheck // always succeeds for registered flags
}

// parseConfig unmarshals viper state into a Config struct.
// Shared by all subcommands.
func parseConfig() (config.Config, error) {
	var cfg config.Config

	if err := viper.Unmarshal(&cfg, func(dc *mapstructure.DecoderConfig) {
		dc.TagName = "yaml"
	}); err != nil {
		return cfg, fmt.Errorf("failed to parse config: %w", err)
	}

	// CLI-only fields (yaml:"-") are not set by Unmarshal — set manually
	cfg.Debug = viper.GetBool("debug")
	cfg.SourceDir = viper.GetString("source-dir")

	return cfg, nil
}

//nolint:errcheck,gochecknoinits // flag bindings always succeed; init is cobra pattern
func init() {
	pf := rootCmd.PersistentFlags()

	// --config is not bound to viper — it controls viper itself
	pf.StringVarP(&configPath, "config", "c", "", "path to config file (.testcoverage.yml)")

	// Shared flags — inherited by all subcommands
	pf.StringP("profile", "p", "", "path to coverage profile")
	pf.BoolP("debug", "d", false, "enable debug output")
	pf.StringP("source-dir", "s", "", "relative path to source files")
	pf.StringVar(&logFormat, "log-format", "auto", "log output format: auto, console, json")
	pf.BoolVar(&noColor, "no-color", false, "disable colored log output")

	// Bind shared flags to viper keys
	viper.BindPFlag("profile", pf.Lookup("profile"))
	viper.BindPFlag("debug", pf.Lookup("debug"))
	viper.BindPFlag("source-dir", pf.Lookup("source-dir"))
}
