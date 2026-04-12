// cmd/go-test-coverage/check.go
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"github.com/chelout/go-coverage/internal/check"
	"github.com/chelout/go-coverage/internal/config"
	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/pipeline"
	"github.com/chelout/go-coverage/internal/report"
)

var checkCmd = &cobra.Command{ //nolint:gochecknoglobals // cobra pattern
	Use:   "check",
	Short: "Check test coverage against thresholds",
	RunE:  runCheck,
}

func runCheck(cmd *cobra.Command, _ []string) error { //nolint:maintidx // orchestration function
	// Bind local flags to viper (must be done here, not init, to avoid cross-subcommand collisions)
	flags := cmd.Flags()

	//nolint:errcheck // flag bindings always succeed
	viper.BindPFlag("github-action-output", flags.Lookup("github-action-output"))
	viper.BindPFlag("threshold.file", flags.Lookup("threshold-file"))
	viper.BindPFlag("threshold.package", flags.Lookup("threshold-package"))
	viper.BindPFlag("threshold.total", flags.Lookup("threshold-total"))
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

	if err = cfg.ValidateThresholds(); err != nil {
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

	log.Info("running check...")
	log.Info("using configuration", zap.Any("config", cfg))

	buffer := &bytes.Buffer{}
	w := bufio.NewWriter(buffer)

	pass, err := executeCheck(w, log, cfg)

	w.Flush()
	os.Stdout.Write(buffer.Bytes())

	if err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "Error: %v\n", err)
		printCheckError(cmd.ErrOrStderr(), cfg.GithubActionOutput)

		return fmt.Errorf("check failed: %w", err)
	}

	if !pass {
		fmt.Fprintln(cmd.ErrOrStderr(), "\nCoverage check failed: one or more thresholds not met.")
		return &CheckFailedError{}
	}

	return nil
}

func executeCheck(w *bufio.Writer, log *zap.Logger, cfg config.Config) (bool, error) {
	currentStats, err := pipeline.GenerateStats(log, cfg)
	if err != nil {
		return false, fmt.Errorf("failed to generate coverage statistics: %w", err)
	}

	if cfg.BreakdownFileName != "" {
		if err = pipeline.SaveBreakdown(cfg.BreakdownFileName, currentStats); err != nil {
			return false, fmt.Errorf("failed to save coverage breakdown: %w", err)
		}
	}

	var baseStats []coverage.Stats
	if cfg.Diff.BaseBreakdownFileName != "" {
		baseStats, err = pipeline.LoadBreakdown(cfg.Diff.BaseBreakdownFileName)
		if err != nil {
			return false, fmt.Errorf("failed to load base coverage breakdown: %w", err)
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

	if cfg.GithubActionOutput {
		emitter := &report.GithubActionEmitter{}
		emitter.Emit(w, rpt)
	}

	report.Deliver(w, output, outputCfg)

	if cfg.GithubActionOutput {
		err := report.SetGithubActionOutput(
			result.TotalStats.CoveredPercentage(), output,
		)
		if err != nil {
			return false, fmt.Errorf("failed setting github action output: %w", err)
		}
	}

	return result.Pass(), nil
}

func printCheckError(w io.Writer, isGithubAction bool) {
	fmt.Fprintln(w, "Running coverage check failed.")

	if isGithubAction {
		fmt.Fprintln(w, "Please set `debug: true` input to see detailed output.")
	} else {
		fmt.Fprintln(w, "Please use `--debug=true` flag to see detailed output.")
	}
}

//nolint:gochecknoinits // init is cobra pattern
func init() {
	flags := checkCmd.Flags()

	flags.BoolP("github-action-output", "o", false, "enable GitHub Action output")
	flags.IntP("threshold-file", "f", 0, "file coverage threshold [0-100]")
	flags.IntP("threshold-package", "k", 0, "package coverage threshold [0-100]")
	flags.IntP("threshold-total", "t", 0, "total coverage threshold [0-100]")
	flags.String("breakdown-file-name", "", "save coverage breakdown to file")
	flags.String("diff-base-breakdown-file-name", "", "base branch breakdown file for diff")
	flags.String("output-format", "", "output format: text, markdown, json, csv")
	flags.String("output-file-name", "", "save report to file")

	rootCmd.AddCommand(checkCmd)
}
