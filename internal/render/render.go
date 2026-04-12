package render

import (
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/styles"
)

// RenderMarkdown renders a markdown string for terminal display.
// Replaces GitHub emoji shortcodes and applies glamour styling.
// If rendering fails, returns the original markdown unchanged.
func RenderMarkdown(md string, noColor bool) string {
	if md == "" {
		return ""
	}

	md = ReplaceEmoji(md)

	renderer, err := newRenderer(noColor)
	if err != nil {
		return md
	}

	rendered, err := renderer.Render(md)
	if err != nil {
		return md
	}

	if !noColor {
		rendered = ColorizeDiffTable(rendered)
	}

	return rendered
}

func newRenderer(noColor bool) (*glamour.TermRenderer, error) {
	if noColor {
		return glamour.NewTermRenderer(
			glamour.WithStandardStyle(styles.NoTTYStyle),
			glamour.WithWordWrap(0),
		)
	}

	return glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(0),
	)
}
