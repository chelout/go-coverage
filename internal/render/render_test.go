package render_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/render"
)

const sampleMarkdown = `## Coverage Report

**Total coverage:** :white_check_mark: 93% (93.7% (898/958))

### Coverage Diff

| File | Uncovered | Current | Base |
|------|-----------|---------|------|
| cmd/go-test-coverage/breakdown.go | 5 | 80.8% (21/26) | 46.2% (12/26) |
| cmd/go-test-coverage/check.go | 16 | 79.7% (63/79) | 29.1% (23/79) |
`

func TestRenderMarkdown_RendersTable(t *testing.T) {
	t.Parallel()

	result := render.RenderMarkdown(sampleMarkdown, false)

	// Glamour renders markdown tables with box-drawing or styled characters.
	// The raw markdown pipe-dash separator should be gone.
	assert.NotContains(t, result, "|------|")
	// Should contain actual table content
	assert.Contains(t, result, "Coverage Report")
	assert.Contains(t, result, "breakdown.go")
}

func TestRenderMarkdown_ReplacesEmoji(t *testing.T) {
	t.Parallel()

	result := render.RenderMarkdown(sampleMarkdown, false)

	assert.Contains(t, result, "✅")
	assert.NotContains(t, result, ":white_check_mark:")
}

func TestRenderMarkdown_NoColor(t *testing.T) {
	t.Parallel()

	result := render.RenderMarkdown(sampleMarkdown, true)

	// No ANSI escape sequences when noColor is true
	assert.NotContains(t, result, "\x1b[")
	// Content should still be present
	assert.Contains(t, result, "Coverage Report")
	assert.Contains(t, result, "breakdown.go")
}

func TestRenderMarkdown_EmptyInput(t *testing.T) {
	t.Parallel()

	result := render.RenderMarkdown("", false)

	assert.Equal(t, "", strings.TrimSpace(result))
}
