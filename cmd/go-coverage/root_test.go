package main

import (
	"testing"

	flag "github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

//nolint:errcheck // test helper — flag bindings always succeed
func resetViper() {
	viper.Reset()

	// Reset cobra flag state so flags are not carried over between tests.
	rootCmd.Flags().VisitAll(func(f *flag.Flag) {
		f.Changed = false
		_ = f.Value.Set(f.DefValue)
	})
	rootCmd.PersistentFlags().VisitAll(func(f *flag.Flag) {
		f.Changed = false
		_ = f.Value.Set(f.DefValue)
	})

	// Reset subcommand flags
	for _, cmd := range rootCmd.Commands() {
		cmd.Flags().VisitAll(func(f *flag.Flag) {
			f.Changed = false
			_ = f.Value.Set(f.DefValue)
		})
	}

	configPath = ""
	logFormat = "auto"
	noColor = false

	// Re-register persistent flag bindings (these are on rootCmd, so no collision)
	pf := rootCmd.PersistentFlags()
	viper.BindPFlag("profile", pf.Lookup("profile"))
	viper.BindPFlag("debug", pf.Lookup("debug"))
	viper.BindPFlag("source-dir", pf.Lookup("source-dir"))
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestRootWithoutSubcommand_ShowsHelp(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{})
	err := rootCmd.Execute()
	assert.NoError(t, err) // help is not an error
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestRootCmd_Version(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"--version"})
	err := rootCmd.Execute()
	assert.NoError(t, err)
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_NoProfile(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"check"})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "config is not valid")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestCheckSubcommand_NonexistentConfigFile(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"check", "--config", "nonexistent.yml"})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "failed loading config from file")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestBreakdownSubcommand_RequiresOutput(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"breakdown", "--profile", "cover.out"})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "--output flag is required")
}

//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestDiffSubcommand_RequiresBase(t *testing.T) {
	resetViper()
	rootCmd.SetArgs([]string{"diff", "--profile", "cover.out"})
	err := rootCmd.Execute()
	assert.ErrorContains(t, err, "--base flag is required")
}

func TestCheckFailedError_Error(t *testing.T) {
	t.Parallel()

	err := &CheckFailedError{}
	assert.Contains(t, err.Error(), "coverage check failed")
}
