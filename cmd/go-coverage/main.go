package main

import (
	"errors"
	"fmt"
	"os"
)

const (
	Version = "v0.1.0" // TOOL_VERSION: when changing version update version in other places
	Name    = "go-coverage"
)

//nolint:forbidigo // intentional exit on failure
func main() {
	rootCmd.SilenceErrors = true
	rootCmd.SilenceUsage = true

	if err := rootCmd.Execute(); err != nil {
		var checkErr *CheckFailedError
		if errors.As(err, &checkErr) {
			os.Exit(1)
		}

		fmt.Fprintln(os.Stderr, err)
		os.Exit(2) //nolint:mnd,forbidigo // exit code 2 = runtime error
	}
}
