package report_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/report"
)

func TestNewFormatter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		format   string
		wantType interface{}
	}{
		{name: "text", format: "text", wantType: &report.TextFormatter{}},
		{name: "markdown", format: "markdown", wantType: &report.MarkdownFormatter{}},
		{name: "json", format: "json", wantType: &report.JSONFormatter{}},
		{name: "csv", format: "csv", wantType: &report.CSVFormatter{}},
		{name: "unknown falls back to text", format: "unknown", wantType: &report.TextFormatter{}},
		{name: "empty falls back to text", format: "", wantType: &report.TextFormatter{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			f := report.NewFormatter(tc.format)
			assert.IsType(t, tc.wantType, f)
		})
	}
}
