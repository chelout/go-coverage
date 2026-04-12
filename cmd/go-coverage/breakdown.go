// cmd/go-test-coverage/breakdown.go
package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"github.com/chelout/go-coverage/internal/pipeline"
)

var breakdownCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:   "breakdown",
	Short: "Generate coverage breakdown file",
	RunE:  runBreakdown,
}

func runBreakdown(cmd *cobra.Command, _ []string) error {
	// Bind local flags to viper (must be done here, not init, to avoid cross-subcommand collisions)
	flags := cmd.Flags()
	//nolint:errcheck // flag bindings always succeed
	viper.BindPFlag("breakdown.output", flags.Lookup("output"))

	cfg, err := parseConfig()
	if err != nil {
		return err
	}

	if err = cfg.ValidateProfile(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	if err = cfg.ValidateExclude(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	outputPath := viper.GetString("breakdown.output")
	if outputPath == "" {
		return errors.New("--output flag is required for breakdown command")
	}

	log, err := newLogger(cfg.Debug, logFormat, noColor)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	log.Info("generating breakdown...")

	stats, err := pipeline.GenerateStats(log, cfg)
	if err != nil {
		return fmt.Errorf("failed to generate coverage statistics: %w", err)
	}

	if err = pipeline.SaveBreakdown(outputPath, stats); err != nil {
		return fmt.Errorf("failed to save breakdown: %w", err)
	}

	log.Info("breakdown saved", zap.String("path", outputPath))

	return nil
}

//nolint:gochecknoinits // init is cobra pattern
func init() {
	flags := breakdownCmd.Flags()

	flags.StringP("output", "o", "", "output file path (required)")

	rootCmd.AddCommand(breakdownCmd)
}
