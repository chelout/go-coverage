package render

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	ansiRed    = "\033[31m"
	ansiYellow = "\033[33m"
	ansiGreen  = "\033[32m"
	ansiReset  = "\033[0m"
)

var (
	percentRe = regexp.MustCompile(`(\d+\.?\d*)%`)
	ansiRe    = regexp.MustCompile(`\x1b\[[0-9;]*m`)
)

// ColorizeDiffTable post-processes glamour-rendered output to add ANSI colors
// to the Current and Base columns of a coverage diff table.
//
// Color logic (absolute thresholds):
//   - >= 80%: green
//   - >= 50%: yellow
//   - < 50%: red
//
// Relative indicator on Current column:
//   - ↑ if Current > Base
//   - ↓ if Current < Base
//
//nolint:gocognit,cyclop,funlen,maintidx // string transformation with clear linear flow
func ColorizeDiffTable(rendered string) string {
	lines := strings.Split(rendered, "\n")

	currentCol, baseCol := -1, -1
	inTable := false

	for i, line := range lines {
		isTableRow := strings.Contains(line, "│") || strings.Contains(line, "┼")
		if !isTableRow {
			if inTable {
				break // exited the table
			}

			continue
		}

		// Skip separator rows (───┼───).
		if strings.Contains(line, "┼") {
			continue
		}

		cells := strings.Split(line, "│")

		// Detect header row by looking for "Current" and "Base" column names.
		// Strip ANSI codes first — glamour wraps cell content in escape sequences.
		if !inTable {
			for j, cell := range cells {
				trimmed := strings.TrimSpace(stripANSI(cell))
				if trimmed == "Current" {
					currentCol = j
				}

				if trimmed == "Base" {
					baseCol = j
				}
			}

			if currentCol >= 0 && baseCol >= 0 {
				inTable = true
			}

			continue
		}

		if currentCol >= len(cells) || baseCol >= len(cells) {
			continue
		}

		currentPct := extractPercent(cells[currentCol])
		basePct := extractPercent(cells[baseCol])

		if currentPct >= 0 {
			arrow := ""
			if basePct >= 0 {
				arrow = diffArrow(currentPct, basePct)
			}

			cells[currentCol] = colorizeCell(cells[currentCol], currentPct, arrow)
		}

		if basePct >= 0 {
			cells[baseCol] = colorizeCell(cells[baseCol], basePct, "")
		}

		lines[i] = strings.Join(cells, "│")
	}

	return strings.Join(lines, "\n")
}

func stripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

func extractPercent(cell string) float64 {
	clean := stripANSI(cell)

	match := percentRe.FindStringSubmatch(clean)
	if match == nil {
		return -1
	}

	val, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return -1
	}

	return val
}

func colorForPercent(pct float64) string {
	switch {
	case pct >= 80: //nolint:mnd // threshold: green
		return ansiGreen
	case pct >= 50: //nolint:mnd // threshold: yellow
		return ansiYellow
	default:
		return ansiRed
	}
}

func diffArrow(current, base float64) string {
	switch {
	case current > base:
		return " ↑"
	case current < base:
		return " ↓"
	default:
		return ""
	}
}

func colorizeCell(cell string, pct float64, arrow string) string {
	color := colorForPercent(pct)

	// Strip existing ANSI codes from glamour styling, then re-apply our colors.
	clean := stripANSI(cell)
	content := strings.TrimRight(clean, " ")

	// Preserve leading whitespace for alignment.
	trimmed := strings.TrimLeft(content, " ")
	leading := content[:len(content)-len(trimmed)]

	// Fit arrow into available trailing space to preserve table alignment.
	originalWidth := len(clean)
	trailing := originalWidth - len(leading) - len(trimmed)
	arrowWidth := utf8.RuneCountInString(arrow)

	if arrowWidth > trailing {
		// Try without the leading space (e.g., "↑" instead of " ↑").
		arrow = strings.TrimLeft(arrow, " ")
		arrowWidth = utf8.RuneCountInString(arrow)
	}

	if arrowWidth > trailing {
		arrow = ""
		arrowWidth = 0
	}

	pad := trailing - arrowWidth

	return leading + color + trimmed + arrow + ansiReset + strings.Repeat(" ", pad)
}
