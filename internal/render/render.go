package render

import (
	"fmt"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/styles"
)

// Markdown renders a markdown string for terminal display.
// Replaces GitHub emoji shortcodes and applies glamour styling.
// If rendering fails, returns the original markdown unchanged.
func Markdown(md string, noColor bool) string {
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
		r, err := glamour.NewTermRenderer(
			glamour.WithStandardStyle(styles.NoTTYStyle),
			glamour.WithWordWrap(0),
		)
		if err != nil {
			return nil, fmt.Errorf("new term renderer: %w", err)
		}

		return r, nil
	}

	r, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(0),
	)
	if err != nil {
		return nil, fmt.Errorf("new term renderer: %w", err)
	}

	return r, nil
}
