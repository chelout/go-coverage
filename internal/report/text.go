package report

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/chelout/go-coverage/internal/coverage"
)

// TextFormatter produces plain-text output identical to the previous ReportForHuman.
type TextFormatter struct{}

func (f *TextFormatter) Format(r Report) string {
	buf := &bytes.Buffer{}

	f.renderCoverage(buf, r)
	f.renderUncoveredLines(buf, r)
	f.renderAnnotations(buf, r)
	f.renderDiff(buf, r)

	return buf.String()
}

func (f *TextFormatter) renderCoverage(w io.Writer, r Report) {
	tabber := tabwriter.NewWriter(w, 1, 8, 2, '\t', 0) //nolint:mnd // relax
	defer tabber.Flush()

	if s := r.FileCoverage; s != nil {
		fmt.Fprintf(tabber, "File coverage threshold (%d%%) satisfied:\t", s.Threshold)
		fmt.Fprint(tabber, statusStr(s.Pass))
		renderIssuesText(tabber, s.BelowThreshold)
		fmt.Fprint(tabber, "\n")
	}

	if s := r.PackageCoverage; s != nil {
		fmt.Fprintf(tabber, "Package coverage threshold (%d%%) satisfied:\t", s.Threshold)
		fmt.Fprint(tabber, statusStr(s.Pass))
		renderIssuesText(tabber, s.BelowThreshold)
		fmt.Fprint(tabber, "\n")
	}

	fmt.Fprintf(tabber, "Total test coverage: %s\n", r.TotalCoverage.Str())
}

func renderIssuesText(w io.Writer, stats []coverage.Stats) {
	if len(stats) == 0 {
		return
	}

	fmt.Fprintf(w, "\n  below threshold:\tcoverage:\tthreshold:")

	for _, s := range stats {
		fmt.Fprintf(w, "\n  %s\t%s\t%d%%", s.Name, s.Str(), s.Threshold)
	}

	fmt.Fprintf(w, "\n")
}

func (f *TextFormatter) renderUncoveredLines(w io.Writer, r Report) {
	if r.UncoveredLines == nil {
		return
	}

	tabber := tabwriter.NewWriter(w, 1, 8, 2, '\t', 0) //nolint:mnd // relax
	defer tabber.Flush()

	fmt.Fprintf(tabber, "\nFiles with uncovered lines:")
	fmt.Fprintf(tabber, "\n  file:\tcoverage:\tuncovered lines:")

	for _, stats := range r.UncoveredLines {
		if len(stats.UncoveredLines) > 0 {
			fmt.Fprintf(tabber, "\n  %s\t", stats.Name)
			fmt.Fprintf(tabber, "%v%%\t", stats.CoveredPercentageF())
			CompressUncoveredLines(tabber, stats.UncoveredLines)
		}
	}

	fmt.Fprintf(tabber, "\n")
}

func (f *TextFormatter) renderAnnotations(w io.Writer, r Report) {
	if r.Annotations == nil {
		return
	}

	tabber := tabwriter.NewWriter(w, 1, 8, 2, '\t', 0) //nolint:mnd // relax
	defer tabber.Flush()

	fmt.Fprintf(tabber, "\nFiles with missing explanation for coverage-ignore annotation:")
	fmt.Fprintf(tabber, "\n  file:\tline numbers:")

	for _, stats := range r.Annotations {
		if len(stats.AnnotationsWithoutComments) == 0 { // coverage-ignore
			continue
		}

		lines := sliceIntsStr(stats.AnnotationsWithoutComments, ", ")
		fmt.Fprintf(tabber, "\n  %s\t%s", stats.Name, lines)
	}

	fmt.Fprintf(tabber, "\n")
}

//nolint:lll // relax
func (f *TextFormatter) renderDiff(w io.Writer, r Report) {
	if r.Diff == nil {
		return
	}

	tabber := tabwriter.NewWriter(w, 1, 8, 2, '\t', 0) //nolint:mnd // relax
	defer tabber.Flush()

	if r.Diff.Threshold != nil {
		status := statusStr(r.Diff.MeetsThreshold)
		fmt.Fprintf(tabber, "\nCoverage difference threshold (%.2f%%) satisfied:\t %s", *r.Diff.Threshold, status)
		fmt.Fprintf(tabber, "\nCoverage difference: %.2f%%\n", r.Diff.Percentage)
	}

	if len(r.Diff.Changes) == 0 {
		fmt.Fprintf(tabber, "\nNo coverage changes in any files compared to the base.\n")
		return
	}

	td := totalLinesMissing(r.Diff.Changes)
	fmt.Fprintf(tabber, "\nTest coverage has changed in the current files, with %d lines missing coverage.", td)
	fmt.Fprintf(tabber, "\n  file:\tuncovered:\tcurrent coverage:\tbase coverage:")

	for _, d := range r.Diff.Changes {
		var baseStr string
		if d.Base == nil {
			baseStr = " / "
		} else {
			baseStr = d.Base.Str()
		}

		c := d.Current
		fmt.Fprintf(tabber, "\n  %s\t%3d\t%s\t%s", c.Name, c.UncoveredLinesCount(), c.Str(), baseStr)
	}

	fmt.Fprintf(tabber, "\n")
}

func totalLinesMissing(changes []coverage.FileCoverageDiff) int {
	r := 0
	for _, d := range changes {
		r += d.Current.UncoveredLinesCount()
	}

	return r
}

// CompressUncoveredLines writes uncovered line ranges in compressed format (e.g., "1-3 5 7").
func CompressUncoveredLines(w io.Writer, ull []int) {
	separator := ""
	printRange := func(a, b int) {
		if a == b {
			fmt.Fprintf(w, "%v%v", separator, a)
		} else {
			fmt.Fprintf(w, "%v%v-%v", separator, a, b)
		}

		separator = " "
	}

	last := -1
	for i := range ull {
		if last == -1 {
			last = ull[i]
		} else if ull[i-1]+1 != ull[i] {
			printRange(last, ull[i-1])
			last = ull[i]
		}
	}

	if last != -1 {
		printRange(last, ull[len(ull)-1])
	}
}

func statusStr(passing bool) string {
	if passing {
		return "PASS"
	}

	return "FAIL"
}

func sliceIntsStr(s []int, sep string) string {
	strs := make([]string, len(s))
	for i, v := range s {
		strs[i] = strconv.Itoa(v)
	}

	return strings.Join(strs, sep)
}
