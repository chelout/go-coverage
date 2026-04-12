# Terminal Markdown Renderer Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a glamour-based rendering layer that automatically transforms markdown report output into styled terminal output when stdout is a terminal.

**Architecture:** New `internal/render` package with a single public function `RenderMarkdown(md string, noColor bool) string`. Emoji preprocessing replaces GitHub shortcodes before glamour renders. Integration in `cmd/` commands (`report.go`, `check.go`) via a `shouldRenderForTerminal` helper in a new `cmd/go-test-coverage/render.go` file.

**Tech Stack:** `charmbracelet/glamour` for markdown rendering, `golang.org/x/term` (already a dependency) for terminal detection.

---

## File Structure

| Action | File | Responsibility |
|--------|------|---------------|
| Create | `internal/render/emoji.go` | GitHub shortcode → unicode emoji mapping |
| Create | `internal/render/emoji_test.go` | Tests for emoji replacement |
| Create | `internal/render/render.go` | `RenderMarkdown()` — glamour wrapper with graceful degradation |
| Create | `internal/render/render_test.go` | Tests for full markdown rendering |
| Create | `cmd/go-test-coverage/render.go` | `shouldRenderForTerminal()` helper |
| Modify | `cmd/go-test-coverage/report.go:88-91` | Insert render call between Format and Deliver |
| Modify | `cmd/go-test-coverage/check.go:124-127` | Insert render call between Format and Deliver |
| Modify | `go.mod` | Add `charmbracelet/glamour` dependency |

---

### Task 1: Add glamour dependency

**Files:**
- Modify: `go.mod`

- [ ] **Step 1: Add glamour dependency**

```bash
cd /Users/chelout/code/go-test-coverage && go get github.com/charmbracelet/glamour
```

- [ ] **Step 2: Tidy modules**

```bash
cd /Users/chelout/code/go-test-coverage && go mod tidy
```

- [ ] **Step 3: Verify dependency was added**

```bash
cd /Users/chelout/code/go-test-coverage && grep glamour go.mod
```

Expected: a line like `github.com/charmbracelet/glamour v0.x.x`

- [ ] **Step 4: Commit**

```bash
cd /Users/chelout/code/go-test-coverage
git add go.mod go.sum
git commit -m "deps: add charmbracelet/glamour for terminal markdown rendering"
```

---

### Task 2: Emoji preprocessor

**Files:**
- Create: `internal/render/emoji.go`
- Create: `internal/render/emoji_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/render/emoji_test.go`:

```go
package render_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/internal/render"
)

func TestReplaceEmoji(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "white_check_mark replaced",
			input:    ":white_check_mark: 93%",
			expected: "✅ 93%",
		},
		{
			name:     "x replaced",
			input:    ":x: 40%",
			expected: "❌ 40%",
		},
		{
			name:     "multiple replacements",
			input:    ":white_check_mark: file1\n:x: file2\n:white_check_mark: file3",
			expected: "✅ file1\n❌ file2\n✅ file3",
		},
		{
			name:     "no shortcodes unchanged",
			input:    "plain text with no emoji",
			expected: "plain text with no emoji",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := render.ReplaceEmoji(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./internal/render/ -run TestReplaceEmoji -v
```

Expected: compilation error — package/function does not exist yet.

- [ ] **Step 3: Write minimal implementation**

Create `internal/render/emoji.go`:

```go
package render

import "strings"

// emojiMap maps GitHub markdown shortcodes to unicode emoji.
var emojiMap = map[string]string{
	":white_check_mark:": "✅",
	":x:":                "❌",
}

// ReplaceEmoji replaces GitHub emoji shortcodes with unicode equivalents.
func ReplaceEmoji(md string) string {
	for shortcode, emoji := range emojiMap {
		md = strings.ReplaceAll(md, shortcode, emoji)
	}

	return md
}
```

- [ ] **Step 4: Run test to verify it passes**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./internal/render/ -run TestReplaceEmoji -v
```

Expected: all 5 subtests PASS.

- [ ] **Step 5: Commit**

```bash
cd /Users/chelout/code/go-test-coverage
git add internal/render/emoji.go internal/render/emoji_test.go
git commit -m "feat: add emoji shortcode preprocessor for terminal rendering"
```

---

### Task 3: Glamour markdown renderer

**Files:**
- Create: `internal/render/render.go`
- Create: `internal/render/render_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/render/render_test.go`:

```go
package render_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/vladopajic/go-test-coverage/v2/internal/render"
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
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./internal/render/ -run TestRenderMarkdown -v
```

Expected: compilation error — `RenderMarkdown` does not exist.

- [ ] **Step 3: Write minimal implementation**

Create `internal/render/render.go`:

```go
package render

import (
	"github.com/charmbracelet/glamour"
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

	return rendered
}

func newRenderer(noColor bool) (*glamour.TermRenderer, error) {
	if noColor {
		return glamour.NewTermRenderer(
			glamour.WithStyles(glamour.NoTTYStyleConfig),
			glamour.WithWordWrap(0),
		)
	}

	return glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(0),
	)
}
```

- [ ] **Step 4: Run test to verify it passes**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./internal/render/ -run TestRenderMarkdown -v
```

Expected: all 4 subtests PASS.

- [ ] **Step 5: Run all render tests together**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./internal/render/ -v
```

Expected: all tests PASS (emoji + render).

- [ ] **Step 6: Commit**

```bash
cd /Users/chelout/code/go-test-coverage
git add internal/render/render.go internal/render/render_test.go
git commit -m "feat: add glamour-based terminal markdown renderer"
```

---

### Task 4: Terminal detection helper and command integration

**Files:**
- Create: `cmd/go-test-coverage/render.go`
- Modify: `cmd/go-test-coverage/report.go:88-91`
- Modify: `cmd/go-test-coverage/check.go:124-127`

- [ ] **Step 1: Create the terminal detection helper**

Create `cmd/go-test-coverage/render.go`:

```go
package main

import (
	"os"

	"golang.org/x/term"

	"github.com/vladopajic/go-test-coverage/v2/internal/render"
	"github.com/vladopajic/go-test-coverage/v2/internal/report"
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
```

- [ ] **Step 2: Integrate into report command**

In `cmd/go-test-coverage/report.go`, replace lines 89-91:

```go
	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)

	buffer := &bytes.Buffer{}
```

with:

```go
	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)
	output = renderForTerminal(output, outputCfg)

	buffer := &bytes.Buffer{}
```

- [ ] **Step 3: Integrate into check command**

In `cmd/go-test-coverage/check.go`, in the `executeCheck` function, replace lines 125-127:

```go
	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)

	if cfg.GithubActionOutput {
```

with:

```go
	formatter := report.NewFormatter(string(outputCfg.Format))
	output := formatter.Format(rpt)
	output = renderForTerminal(output, outputCfg)

	if cfg.GithubActionOutput {
```

- [ ] **Step 4: Verify the project compiles**

```bash
cd /Users/chelout/code/go-test-coverage && go build ./cmd/go-test-coverage/
```

Expected: no errors.

- [ ] **Step 5: Run all existing tests**

```bash
cd /Users/chelout/code/go-test-coverage && go test ./...
```

Expected: all tests PASS — no regressions. Existing tests use `text` or `markdown` format but write to buffers (not terminals), so `renderForTerminal` returns the output unchanged.

- [ ] **Step 6: Commit**

```bash
cd /Users/chelout/code/go-test-coverage
git add cmd/go-test-coverage/render.go cmd/go-test-coverage/report.go cmd/go-test-coverage/check.go
git commit -m "feat: auto-render markdown reports in terminal via glamour"
```

---

### Task 5: Manual smoke test

- [ ] **Step 1: Generate a markdown report in the terminal**

```bash
cd /Users/chelout/code/go-test-coverage && go run ./cmd/go-test-coverage/ report --profile cover.out --output-format markdown
```

Expected: styled output with box-drawing table borders, colored headers, unicode emoji (✅ or ❌) instead of `:white_check_mark:` / `:x:`.

- [ ] **Step 2: Verify pipe output is raw markdown**

```bash
cd /Users/chelout/code/go-test-coverage && go run ./cmd/go-test-coverage/ report --profile cover.out --output-format markdown | cat
```

Expected: raw markdown — no ANSI codes, no box-drawing characters. `|------|` separators present. `:white_check_mark:` shortcodes present.

- [ ] **Step 3: Verify --no-color disables ANSI**

```bash
cd /Users/chelout/code/go-test-coverage && go run ./cmd/go-test-coverage/ report --profile cover.out --output-format markdown --no-color
```

Expected: rendered table structure (box-drawing) but no color ANSI escape sequences.

- [ ] **Step 4: Verify text format is unchanged**

```bash
cd /Users/chelout/code/go-test-coverage && go run ./cmd/go-test-coverage/ report --profile cover.out --output-format text
```

Expected: same tabwriter output as before — no glamour rendering.

- [ ] **Step 5: Verify file output is raw markdown**

```bash
cd /Users/chelout/code/go-test-coverage && go run ./cmd/go-test-coverage/ report --profile cover.out --output-format markdown --output-file-name /tmp/test-report.md && cat /tmp/test-report.md
```

Expected: raw markdown in the file — no ANSI codes, shortcodes intact.
