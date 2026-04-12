package report

import (
	"bytes"
	"fmt"

	"github.com/chelout/go-coverage/internal/coverage"
)

// MarkdownFormatter produces Markdown-formatted output for PR comments.
type MarkdownFormatter struct{}

func (f *MarkdownFormatter) Format(r Report) string {
	buf := &bytes.Buffer{}

	fmt.Fprintf(buf, "## Coverage Report\n\n")
	fmt.Fprintf(buf, "**Total coverage:** %s %d%% (%s)\n",
		statusIcon(r.Pass), r.TotalCoverage.CoveredPercentage(), r.TotalCoverage.Str())

	f.renderFileCoverage(buf, r)
	f.renderPackageCoverage(buf, r)
	f.renderUncoveredLines(buf, r)
	f.renderAnnotations(buf, r)
	f.renderDiff(buf, r)

	return buf.String()
}

func (f *MarkdownFormatter) renderFileCoverage(buf *bytes.Buffer, r Report) {
	if r.FileCoverage == nil {
		return
	}

	s := r.FileCoverage

	fmt.Fprintf(buf, "\n### File Coverage\n\n")
	fmt.Fprintf(buf, "%s Threshold: %d%%\n\n", statusIcon(s.Pass), s.Threshold)

	if len(s.BelowThreshold) == 0 {
		return
	}

	fmt.Fprintf(buf, "| File | Coverage | Threshold |\n")
	fmt.Fprintf(buf, "|------|----------|----------|\n")

	for _, stats := range s.BelowThreshold {
		fmt.Fprintf(buf, "| %s | %s | %d%% |\n", stats.Name, stats.Str(), stats.Threshold)
	}
}

func (f *MarkdownFormatter) renderPackageCoverage(buf *bytes.Buffer, r Report) {
	if r.PackageCoverage == nil {
		return
	}

	s := r.PackageCoverage

	fmt.Fprintf(buf, "\n### Package Coverage\n\n")
	fmt.Fprintf(buf, "%s Threshold: %d%%\n\n", statusIcon(s.Pass), s.Threshold)

	if len(s.BelowThreshold) == 0 {
		return
	}

	fmt.Fprintf(buf, "| Package | Coverage | Threshold |\n")
	fmt.Fprintf(buf, "|---------|----------|----------|\n")

	for _, stats := range s.BelowThreshold {
		fmt.Fprintf(buf, "| %s | %s | %d%% |\n", stats.Name, stats.Str(), stats.Threshold)
	}
}

func (f *MarkdownFormatter) renderUncoveredLines(buf *bytes.Buffer, r Report) {
	if r.UncoveredLines == nil {
		return
	}

	var filtered []coverage.Stats

	for _, s := range r.UncoveredLines {
		if len(s.UncoveredLines) > 0 {
			filtered = append(filtered, s)
		}
	}

	if len(filtered) == 0 {
		return
	}

	fmt.Fprintf(buf, "\n<details><summary>Uncovered lines (%d files)</summary>\n\n", len(filtered))
	fmt.Fprintf(buf, "| File | Coverage | Uncovered Lines |\n")
	fmt.Fprintf(buf, "|------|----------|----------------|\n")

	for _, stats := range filtered {
		linesBuf := &bytes.Buffer{}
		CompressUncoveredLines(linesBuf, stats.UncoveredLines)
		fmt.Fprintf(buf, "| %s | %.1f%% | %s |\n",
			stats.Name, stats.CoveredPercentageF(), linesBuf.String())
	}

	fmt.Fprintf(buf, "\n</details>\n")
}

func (f *MarkdownFormatter) renderAnnotations(buf *bytes.Buffer, r Report) {
	if r.Annotations == nil {
		return
	}

	fmt.Fprintf(buf, "\n### Missing Explanations\n\n")
	fmt.Fprintf(buf, "| File | Line Numbers |\n")
	fmt.Fprintf(buf, "|------|-------------|\n")

	for _, stats := range r.Annotations {
		if len(stats.AnnotationsWithoutComments) == 0 {
			continue
		}

		lines := sliceIntsStr(stats.AnnotationsWithoutComments, ", ")
		fmt.Fprintf(buf, "| %s | %s |\n", stats.Name, lines)
	}
}

func (f *MarkdownFormatter) renderDiff(buf *bytes.Buffer, r Report) {
	if r.Diff == nil {
		return
	}

	fmt.Fprintf(buf, "\n### Coverage Diff\n\n")

	if r.Diff.Threshold != nil {
		fmt.Fprintf(buf, "%s Threshold: %.2f%% (actual: %.2f%%)\n\n",
			statusIcon(r.Diff.MeetsThreshold), *r.Diff.Threshold, r.Diff.Percentage)
	}

	if len(r.Diff.Changes) == 0 {
		fmt.Fprintf(buf, "No coverage changes compared to the base.\n")
		return
	}

	fmt.Fprintf(buf, "| File | Uncovered | Current | Base |\n")
	fmt.Fprintf(buf, "|------|-----------|---------|------|\n")

	for _, d := range r.Diff.Changes {
		baseStr := " / "
		if d.Base != nil {
			baseStr = d.Base.Str()
		}

		fmt.Fprintf(buf, "| %s | %d | %s | %s |\n",
			d.Current.Name, d.Current.UncoveredLinesCount(), d.Current.Str(), baseStr)
	}
}

func statusIcon(pass bool) string {
	if pass {
		return ":white_check_mark:"
	}

	return ":x:"
}
