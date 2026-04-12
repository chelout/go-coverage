package render_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/render"
)

func TestColorizeDiffTable_ColorsApplied(t *testing.T) {
	t.Parallel()

	// Simulate glamour-rendered diff table with │ separators.
	input := strings.Join([]string{
		"  ## Coverage Report",
		"",
		" File                              │ Uncovered │ Current       │ Base          ",
		"───────────────────────────────────┼───────────┼───────────────┼───────────────",
		" cmd/go-coverage/breakdown.go │ 5         │ 80.8% (21/26) │ 46.2% (12/26) ",
		" cmd/go-coverage/check.go     │ 16        │ 79.7% (63/79) │ 29.1% (23/79) ",
		" internal/report/markdown.go       │ 7         │ 90.7% (68/75) │ 80.0% (60/75) ",
	}, "\n")

	result := render.ColorizeDiffTable(input)

	// Green (>=80%) applied to 80.8% and 90.7% Current cells.
	assert.Contains(t, result, "\033[32m80.8% (21/26)")
	assert.Contains(t, result, "\033[32m90.7% (68/75)")

	// Yellow (50-80%) applied to 79.7% Current cell.
	assert.Contains(t, result, "\033[33m79.7% (63/79)")

	// Red (<50%) applied to Base cells 46.2% and 29.1%.
	assert.Contains(t, result, "\033[31m46.2% (12/26)")
	assert.Contains(t, result, "\033[31m29.1% (23/79)")

	// Green applied to Base 80.0%.
	assert.Contains(t, result, "\033[32m80.0% (60/75)")

	// Header row is not colored.
	assert.Contains(t, result, "│ Current       │")
}

func TestColorizeDiffTable_ArrowIndicators(t *testing.T) {
	t.Parallel()

	input := strings.Join([]string{
		" File   │ Current       │ Base          ",
		"────────┼───────────────┼───────────────",
		" foo.go │ 80.0% (8/10)  │ 60.0% (6/10)  ",
		" bar.go │ 40.0% (4/10)  │ 70.0% (7/10)  ",
		" baz.go │ 50.0% (5/10)  │ 50.0% (5/10)  ",
	}, "\n")

	result := render.ColorizeDiffTable(input)

	// foo.go: Current (80%) > Base (60%) → ↑ (with or without leading space depending on cell width)
	assert.Contains(t, result, "↑")

	// bar.go: Current (40%) < Base (70%) → ↓
	assert.Contains(t, result, "↓")

	// baz.go: Current == Base → no arrow
	assert.Contains(t, result, "50.0% (5/10)\033[0m")
	// Verify no arrow in the equal case
	assert.NotContains(t, result, "50.0% (5/10) ↑")
	assert.NotContains(t, result, "50.0% (5/10) ↓")
}

func TestColorizeDiffTable_NoTable(t *testing.T) {
	t.Parallel()

	input := "## Coverage Report\n\nTotal coverage: 85%\n"
	result := render.ColorizeDiffTable(input)

	assert.Equal(t, input, result)
}

func TestColorizeDiffTable_NoDiffColumns(t *testing.T) {
	t.Parallel()

	// A table without Current/Base headers should not be modified.
	input := strings.Join([]string{
		" File   │ Coverage │ Threshold ",
		"────────┼──────────┼───────────",
		" foo.go │ 80.0%    │ 70%       ",
	}, "\n")

	result := render.ColorizeDiffTable(input)
	assert.Equal(t, input, result)
}

func TestColorizeDiffTable_WithANSI(t *testing.T) {
	t.Parallel()

	// Simulate real glamour dark-style output with ANSI codes wrapping cell content.
	ansi := "\x1b[38;5;252m"
	reset := "\x1b[0m"

	headerRow := " " + ansi + "File" + reset + "   │ " +
		ansi + "Current" + reset + "      │ " +
		ansi + "Base" + reset + "         "
	dataRow := " " + ansi + "foo.go" + reset + " │ " +
		ansi + "80.0% " + reset + ansi + "(8/10)" + reset +
		" │ " + ansi + "40.0% " + reset + ansi + "(4/10)" + reset + " "

	input := strings.Join([]string{
		headerRow,
		"────────┼──────────────┼──────────────",
		dataRow,
	}, "\n")

	result := render.ColorizeDiffTable(input)

	// Should find headers despite ANSI wrapping and apply colors.
	assert.Contains(t, result, "\033[32m80.0% (8/10)")
	assert.Contains(t, result, "\033[31m40.0% (4/10)")
	// Arrow: current > base.
	assert.Contains(t, result, "↑")
}

func TestColorizeDiffTable_BaseSlash(t *testing.T) {
	t.Parallel()

	// When Base is " / " (no base data), no arrow and no coloring for Base.
	input := strings.Join([]string{
		" File   │ Current       │ Base ",
		"────────┼───────────────┼──────",
		" foo.go │ 80.0% (8/10)  │  /   ",
	}, "\n")

	result := render.ColorizeDiffTable(input)

	// Current should be colored but no arrow (no valid base to compare).
	assert.Contains(t, result, "\033[32m80.0% (8/10)")
	assert.NotContains(t, result, "↑")
	assert.NotContains(t, result, "↓")

	// Base " / " should remain uncolored.
	assert.Contains(t, result, "│  /   ")
}
