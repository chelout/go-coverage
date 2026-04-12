package report_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/chelout/go-coverage/internal/report"
)

func TestDeliver_ToStdout(t *testing.T) {
	t.Parallel()

	buf := &bytes.Buffer{}
	cfg := report.OutputConfig{Format: report.FormatText}
	report.Deliver(buf, "text report here", cfg)

	assert.Contains(t, buf.String(), "text report here")
}

func TestDeliver_ToFile(t *testing.T) {
	t.Parallel()

	file := t.TempDir() + "/report.md"
	buf := &bytes.Buffer{}
	cfg := report.OutputConfig{Format: report.FormatMarkdown, FileName: file}
	report.Deliver(buf, "## Coverage Report\n\nmarkdown content", cfg)

	assert.Empty(t, buf.String())

	content, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Contains(t, string(content), "## Coverage Report")
}

func TestDeliver_ToStdoutWhenNoFile(t *testing.T) {
	t.Parallel()

	buf := &bytes.Buffer{}
	cfg := report.OutputConfig{Format: report.FormatMarkdown}
	report.Deliver(buf, "## markdown here", cfg)

	assert.Contains(t, buf.String(), "## markdown here")
}
