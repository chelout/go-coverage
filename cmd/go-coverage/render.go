package main

import (
	"os"

	"golang.org/x/term"

	"github.com/chelout/go-coverage/internal/render"
	"github.com/chelout/go-coverage/internal/report"
)

// renderForTerminal applies glamour markdown rendering if conditions are met:
// format is markdown, output goes to stdout (no file), and stdout is a terminal.
func renderForTerminal(output string, cfg report.OutputConfig) string {
	if cfg.Format != report.FormatMarkdown {
		return output
	}

	if cfg.FileName != "" {
		return output
	}

	if !term.IsTerminal(int(os.Stdout.Fd())) { //nolint:gosec // fd fits in int
		return output
	}

	return render.RenderMarkdown(output, noColor)
}
