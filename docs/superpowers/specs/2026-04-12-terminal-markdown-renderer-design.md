# Terminal Markdown Renderer

## Summary

Add a terminal rendering layer that transforms markdown report output into styled terminal output using `charmbracelet/glamour`. The renderer activates automatically when stdout is a terminal, the output format is `markdown`, and the report is going to stdout (not a file).

## Motivation

The `MarkdownFormatter` produces raw markdown designed for GitHub PR comments. When viewed in a terminal, raw markdown tables and shortcodes (`:white_check_mark:`) are hard to read. A rendering layer transforms this into styled output with box-drawing table borders, colored headers, bold text, and unicode emoji.

## Architecture

### New package: `internal/render`

A standalone package with a single public function. It has no knowledge of the report domain — it accepts and returns strings.

```
internal/render/
├── render.go   # RenderMarkdown() + glamour renderer
└── emoji.go    # GitHub shortcode → unicode replacement
```

#### Public API

```go
// RenderMarkdown renders a markdown string for terminal display.
// If rendering fails, returns the original markdown unchanged.
func RenderMarkdown(md string, noColor bool) string
```

#### Internal components

**Emoji preprocessor** (`emoji.go`):
- Replaces GitHub shortcodes with unicode equivalents before glamour processes the markdown
- Mapping covers only shortcodes used by `statusIcon()`: `:white_check_mark:` → `✅`, `:x:` → `❌`
- Simple `strings.ReplaceAll` — no regex needed

**Glamour renderer** (`render.go`):
- Creates a `glamour.TermRenderer` with auto-detected style (dark/light based on terminal)
- If `noColor` is true, uses `glamour.WithStyles(glamour.NoTTYStyleConfig)` for plain ASCII output
- Graceful degradation: if glamour returns an error, return the original markdown string

### Integration point

In `cmd/go-test-coverage/report.go` and `cmd/go-test-coverage/check.go`, between `formatter.Format()` and `report.Deliver()`:

```go
output := formatter.Format(rpt)

if shouldRenderForTerminal(outputCfg) {
    output = render.RenderMarkdown(output, noColor)
}

report.Deliver(w, output, outputCfg)
```

#### Render conditions (`shouldRenderForTerminal`)

All three must be true:
1. `outputCfg.Format == "markdown"`
2. `outputCfg.FileName == ""` (output goes to stdout, not file)
3. `term.IsTerminal(int(os.Stdout.Fd()))` (stdout is a terminal)

This helper function lives in a new file `cmd/go-test-coverage/render.go` alongside the commands that use it (it depends on `os.Stdout` and `term`).

### NO_COLOR / --no-color support

- The existing `noColor` persistent flag and `NO_COLOR` env var are already parsed in `cmd/`
- Passed through to `render.RenderMarkdown(output, noColor)` 
- When true: glamour uses `NoTTYStyleConfig` (no ANSI escape codes)
- When false: glamour auto-detects dark/light style

## What does NOT change

- `MarkdownFormatter` — generates markdown as before
- `TextFormatter`, `JSONFormatter` — untouched
- `report.Deliver()` — untouched
- `report.OutputConfig` — no new fields
- `report.Format` — no new format variants

## Dependencies

- `github.com/charmbracelet/glamour` — new direct dependency (markdown terminal renderer)
- Transitive: `charmbracelet/lipgloss`, `muesli/termenv`, `yuin/goldmark` (glamour's parser)

## Error handling

`RenderMarkdown` never returns an error. If glamour fails, the original markdown is returned unchanged. This ensures the output pipeline is never broken by a rendering failure.

## Testing

- Unit test `RenderMarkdown` with a sample markdown string, verify output contains table characters (`│`, `─`) and no raw `|---|` separators
- Unit test emoji replacement: input with `:white_check_mark:` → output contains `✅`
- Unit test `noColor=true`: verify output has no ANSI escape sequences
- Unit test graceful degradation: not strictly needed (would require mocking glamour internals), but verify that an empty string input returns empty string
