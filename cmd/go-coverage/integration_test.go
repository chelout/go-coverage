package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testdataDir   = "../../testdata/"
	testProfile   = testdataDir + "ok.profile"
	testSourceDir = "../../"
	testBaseline  = testdataDir + "breakdown_ok.testcoverage"
)

// executeCmd runs rootCmd with given args after resetting viper.
// Returns the error from Execute (not the stderr content).
func executeCmd(args ...string) error {
	resetViper()
	rootCmd.SetArgs(args)

	return rootCmd.Execute()
}

// --- check subcommand integration tests ---

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_PassingThresholds(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	err := executeCmd(
		"check",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--threshold-total", "0",
	)
	assert.NoError(t, err)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_FailingThresholds(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	err := executeCmd(
		"check",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--threshold-total", "100",
	)
	require.Error(t, err)

	var checkErr *CheckFailedError
	assert.True(t, errors.As(err, &checkErr), "expected CheckFailedError, got: %T", err)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_WithBreakdown(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "breakdown.out")

	err := executeCmd(
		"check",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--threshold-total", "0",
		"--breakdown-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.NotEmpty(t, data, "breakdown file should not be empty")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_WithOutputFile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "report.txt")

	err := executeCmd(
		"check",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--threshold-total", "0",
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.NotEmpty(t, data, "report file should not be empty")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_MarkdownFormat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "report.md")

	err := executeCmd(
		"check",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--threshold-total", "0",
		"--output-format", "markdown",
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "## Coverage Report")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_WithDiffBase(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	err := executeCmd(
		"check",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--threshold-total", "0",
		"--diff-base-breakdown-file-name", testBaseline,
	)
	assert.NoError(t, err)
}

// --- report subcommand integration tests ---

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestReportSubcommand_ValidProfile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	err := executeCmd(
		"report",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
	)
	assert.NoError(t, err)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestReportSubcommand_NoProfile(t *testing.T) {
	err := executeCmd("report")
	assert.ErrorContains(t, err, "config is not valid")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestReportSubcommand_WithOutputFile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "report.txt")

	err := executeCmd(
		"report",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.NotEmpty(t, data)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestReportSubcommand_MarkdownFormat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "report.md")

	err := executeCmd(
		"report",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--output-format", "markdown",
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "## Coverage Report")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestReportSubcommand_WithBreakdownAndDiff(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	breakdownPath := filepath.Join(t.TempDir(), "breakdown.out")

	err := executeCmd(
		"report",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--breakdown-file-name", breakdownPath,
		"--diff-base-breakdown-file-name", testBaseline,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(breakdownPath)
	require.NoError(t, err)
	assert.NotEmpty(t, data)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_CSVFormat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "report.csv")

	err := executeCmd(
		"check",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--threshold-total", "0",
		"--output-format", "csv",
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "# Summary")
	assert.Contains(t, string(data), "pass,total_coverage_%,total_lines,covered_lines")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestReportSubcommand_CSVFormat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "report.csv")

	err := executeCmd(
		"report",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--output-format", "csv",
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "# Summary")
}

// --- diff subcommand integration tests ---

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestDiffSubcommand_ValidDiff(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	err := executeCmd(
		"diff",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--base", testBaseline,
	)
	assert.NoError(t, err)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestDiffSubcommand_FailingThreshold(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	err := executeCmd(
		"diff",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--base", testBaseline,
		"--threshold", "999",
	)
	require.Error(t, err)

	var checkErr *CheckFailedError
	assert.True(t, errors.As(err, &checkErr), "expected CheckFailedError, got: %T", err)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestDiffSubcommand_WithOutputFile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "diff.txt")

	err := executeCmd(
		"diff",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--base", testBaseline,
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.NotEmpty(t, data)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestDiffSubcommand_InvalidBasePath(t *testing.T) {
	err := executeCmd(
		"diff",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--base", "/nonexistent/path",
	)
	assert.ErrorContains(t, err, "failed to load base breakdown")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestDiffSubcommand_CSVFormat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "report.csv")

	err := executeCmd(
		"diff",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--base", testBaseline,
		"--output-format", "csv",
		"--output-file-name", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Contains(t, string(data), "# Summary")
	assert.Contains(t, string(data), "# Diff")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestDiffSubcommand_GithubActionOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outputFile := filepath.Join(t.TempDir(), "github_output")
	require.NoError(t, os.WriteFile(outputFile, nil, 0o644))
	t.Setenv("GITHUB_OUTPUT", outputFile)

	err := executeCmd(
		"diff",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--base", testBaseline,
		"--github-action-output",
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outputFile)
	require.NoError(t, err)

	content := string(data)
	assert.Contains(t, content, "total-coverage=")
	assert.Contains(t, content, "report=")
}

// --- breakdown subcommand integration tests ---

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestBreakdownSubcommand_ValidProfile(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outPath := filepath.Join(t.TempDir(), "breakdown.out")

	err := executeCmd(
		"breakdown",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"-o", outPath,
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.NotEmpty(t, data, "breakdown output should not be empty")
	assert.Contains(t, string(data), ";", "breakdown should contain serialized stats")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestBreakdownSubcommand_NoProfile(t *testing.T) {
	err := executeCmd(
		"breakdown",
		"-o", filepath.Join(t.TempDir(), "out"),
	)
	assert.ErrorContains(t, err, "config is not valid")
}

// --- printCheckError unit test ---

func TestPrintCheckError(t *testing.T) {
	t.Parallel()

	t.Run("non-github-action", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		printCheckError(&buf, false)
		assert.Contains(t, buf.String(), "--debug=true")
		assert.NotContains(t, buf.String(), "debug: true")
	})

	t.Run("github-action", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		printCheckError(&buf, true)
		assert.Contains(t, buf.String(), "debug: true")
	})
}
