// cmd/go-coverage/diff.go
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/pipeline"
	"github.com/chelout/go-coverage/internal/report"
)

var diffCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:   "diff",
	Short: "Compare coverage against a baseline breakdown",
	RunE:  runDiff,
}

func runDiff(cmd *cobra.Command, _ []string) error { //nolint:cyclop // orchestration function
	// Bind local flags to viper (must be done here, not init, to avoid cross-subcommand collisions)
	flags := cmd.Flags()

	//nolint:errcheck // flag bindings always succeed
	viper.BindPFlag("diff.base", flags.Lookup("base"))
	viper.BindPFlag("diff.threshold", flags.Lookup("threshold"))
	viper.BindPFlag("github-action-output", flags.Lookup("github-action-output"))
	viper.BindPFlag("output.format", flags.Lookup("output-format"))
	viper.BindPFlag("output.file-name", flags.Lookup("output-file-name"))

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

	basePath := viper.GetString("diff.base")
	if basePath == "" {
		return errors.New("--base flag is required for diff command")
	}

	log, err := newLogger(cfg.Debug, logFormat, noColor)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	log.Info("running diff...")

	currentStats, err := pipeline.GenerateStats(log, cfg)
	if err != nil {
		return fmt.Errorf("failed to generate coverage statistics: %w", err)
	}

	baseStats, err := pipeline.LoadBreakdown(basePath)
	if err != nil {
		return fmt.Errorf("failed to load base breakdown: %w", err)
	}

	diff := pipeline.CalculateDiff(currentStats, baseStats)
	diffPercentage := pipeline.TotalPercentageDiff(currentStats, baseStats)

	// Read threshold from flag (nil if not set)
	var diffThreshold *float64

	if cmd.Flags().Changed("threshold") {
		v := viper.GetFloat64("diff.threshold")
		diffThreshold = &v
	}

	meetsThreshold := true
	if diffThreshold != nil {
		meetsThreshold = *diffThreshold <= diffPercentage
	}

	// Build a Report with only the Diff section
	rpt := report.Report{
		Pass:          meetsThreshold,
		TotalCoverage: coverage.StatsCalcTotal(currentStats),
		Diff: &report.DiffSection{
			Threshold:      diffThreshold,
			MeetsThreshold: meetsThreshold,
			Percentage:     diffPercentage,
			Changes:        diff,
		},
	}

	outputCfg := cfg.Output
	outputCfg.ApplyDefaults()

	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)
	output = renderForTerminal(output, outputCfg)

	buffer := &bytes.Buffer{}
	w := bufio.NewWriter(buffer)

	report.Deliver(w, output, outputCfg)

	w.Flush()
	os.Stdout.Write(buffer.Bytes())

	if viper.GetBool("github-action-output") {
		if err := report.SetGithubActionOutput(
			rpt.TotalCoverage.CoveredPercentage(), output,
		); err != nil {
			return fmt.Errorf("failed setting github action output: %w", err)
		}
	}

	if !meetsThreshold {
		return &CheckFailedError{}
	}

	return nil
}

//nolint:gochecknoinits // init is cobra pattern
func init() {
	flags := diffCmd.Flags()

	flags.String("base", "", "path to base branch breakdown file (required)")
	flags.Float64("threshold", 0, "coverage diff threshold (exit 1 if not met)")
	flags.BoolP("github-action-output", "o", false, "enable GitHub Action output")
	flags.String("output-format", "", "output format: text, markdown, json, csv")
	flags.String("output-file-name", "", "save report to file")

	rootCmd.AddCommand(diffCmd)
}
