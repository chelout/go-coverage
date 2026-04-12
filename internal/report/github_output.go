package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

const (
	gaOutputFileEnv       = "GITHUB_OUTPUT"
	gaOutputTotalCoverage = "total-coverage"
	gaOutputReport        = "report"
)

// SetGithubActionOutput writes total coverage and report to the GITHUB_OUTPUT file.
func SetGithubActionOutput(totalCoveragePercent int, bestReport string) error {
	file, err := openGitHubOutput(os.Getenv(gaOutputFileEnv))
	if err != nil {
		return fmt.Errorf("could not open GitHub output file: %w", err)
	}

	totalStr := strconv.Itoa(totalCoveragePercent)

	return errors.Join(
		setOutputValue(file, gaOutputTotalCoverage, totalStr),
		setOutputValue(file, gaOutputReport, marshalReportValue(bestReport)),
		file.Close(),
	)
}

func openGitHubOutput(p string) (io.WriteCloser, error) {
	//nolint:mnd,wrapcheck,gosec // error is wrapped at level above
	return os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
}

func setOutputValue(w io.Writer, name, value string) error {
	data := []byte(fmt.Sprintf("%s=%s\n", name, value))

	_, err := w.Write(data)
	if err != nil {
		return fmt.Errorf("set output for [%s]: %w", name, err)
	}

	return nil
}

func marshalReportValue(s string) string {
	resp, _ := json.Marshal(s) //nolint:errcheck,errchkjson // relax
	return string(resp)
}
