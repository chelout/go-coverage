// cmd/go-test-coverage/report.go
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/chelout/go-coverage/internal/check"
	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/pipeline"
	"github.com/chelout/go-coverage/internal/report"
)

var reportCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:   "report",
	Short: "Generate coverage report without threshold checking",
	RunE:  runReport,
}

func runReport(cmd *cobra.Command, _ []string) error { //nolint:cyclop // orchestration function
	// Bind local flags to viper (must be done here, not init, to avoid cross-subcommand collisions)
	flags := cmd.Flags()

	//nolint:errcheck // flag bindings always succeed
	viper.BindPFlag("breakdown-file-name", flags.Lookup("breakdown-file-name"))
	viper.BindPFlag("output.format", flags.Lookup("output-format"))
	viper.BindPFlag("output.file-name", flags.Lookup("output-file-name"))
	viper.BindPFlag( //nolint:errcheck // flag bindings always succeed
		"diff.base-breakdown-file-name",
		flags.Lookup("diff-base-breakdown-file-name"),
	)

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

	if err = cfg.ValidateOutput(); err != nil {
		return fmt.Errorf("config is not valid: %w", err)
	}

	log, err := newLogger(cfg.Debug, logFormat, noColor)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	log.Info("generating report...")

	currentStats, err := pipeline.GenerateStats(log, cfg)
	if err != nil {
		return fmt.Errorf("failed to generate coverage statistics: %w", err)
	}

	if cfg.BreakdownFileName != "" {
		if err = pipeline.SaveBreakdown(cfg.BreakdownFileName, currentStats); err != nil {
			return fmt.Errorf("failed to save coverage breakdown: %w", err)
		}
	}

	var baseStats []coverage.Stats
	if cfg.Diff.BaseBreakdownFileName != "" {
		baseStats, err = pipeline.LoadBreakdown(cfg.Diff.BaseBreakdownFileName)
		if err != nil {
			return fmt.Errorf("failed to load base coverage breakdown: %w", err)
		}
	}

	result := check.Analyze(cfg, currentStats, baseStats)

	outputCfg := cfg.Output
	outputCfg.ApplyDefaults()

	input := check.BuildInput(result)
	rpt := report.BuildReport(input, outputCfg)

	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)
	output = renderForTerminal(output, outputCfg)

	buffer := &bytes.Buffer{}
	w := bufio.NewWriter(buffer)

	report.Deliver(w, output, outputCfg)

	w.Flush()
	os.Stdout.Write(buffer.Bytes())

	return nil // always exit 0
}

//nolint:gochecknoinits // init is cobra pattern
func init() {
	flags := reportCmd.Flags()

	flags.String("breakdown-file-name", "", "save coverage breakdown to file")
	flags.String("diff-base-breakdown-file-name", "", "base branch breakdown file for diff")
	flags.String("output-format", "", "output format: text, markdown, json, csv")
	flags.String("output-file-name", "", "save report to file")

	rootCmd.AddCommand(reportCmd)
}
