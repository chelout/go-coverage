package report

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"

	"github.com/chelout/go-coverage/internal/coverage"
)

// CSVFormatter produces CSV output with multi-section layout.
// Each section starts with a `# Comment` line, followed by a CSV header and data rows.
// Sections are separated by blank lines.
type CSVFormatter struct{}

func (f *CSVFormatter) Format(r Report) string {
	buf := &bytes.Buffer{}

	f.renderSummary(buf, r)
	f.renderCoverageSection(buf, "File Coverage", "file_threshold", r.FileCoverage)
	f.renderCoverageSection(buf, "Package Coverage", "package_threshold", r.PackageCoverage)
	f.renderUncoveredLines(buf, r.UncoveredLines)
	f.renderAnnotations(buf, r.Annotations)
	f.renderDiff(buf, r.Diff)

	return buf.String()
}

func (f *CSVFormatter) renderSummary(buf *bytes.Buffer, r Report) {
	writeCSVSection(buf, "Summary",
		[]string{"pass", "total_coverage_%", "total_lines", "covered_lines"},
		[][]string{{
			strconv.FormatBool(r.Pass),
			formatFloat(r.TotalCoverage.CoveredPercentageF()),
			strconv.FormatInt(r.TotalCoverage.Total, 10),
			strconv.FormatInt(r.TotalCoverage.Covered, 10),
		}},
	)
}

func (f *CSVFormatter) renderCoverageSection(
	buf *bytes.Buffer, sectionName string, thresholdCol string, s *CoverageSection,
) {
	if s == nil {
		return
	}

	header := []string{
		"threshold", "pass", "name", "coverage_%", "total_lines", "covered_lines", thresholdCol,
	}

	var rows [][]string

	for _, st := range s.BelowThreshold {
		rows = append(rows, []string{
			strconv.Itoa(s.Threshold),
			strconv.FormatBool(s.Pass),
			st.Name,
			formatFloat(st.CoveredPercentageF()),
			strconv.FormatInt(st.Total, 10),
			strconv.FormatInt(st.Covered, 10),
			strconv.Itoa(st.Threshold),
		})
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, sectionName, header, rows)
}

func (f *CSVFormatter) renderUncoveredLines(buf *bytes.Buffer, stats []coverage.Stats) {
	if stats == nil {
		return
	}

	header := []string{"name", "coverage_%", "uncovered_lines"}

	var rows [][]string

	for _, s := range stats {
		if len(s.UncoveredLines) == 0 {
			continue
		}

		linesBuf := &bytes.Buffer{}
		CompressUncoveredLines(linesBuf, s.UncoveredLines)

		rows = append(rows, []string{
			s.Name,
			formatFloat(s.CoveredPercentageF()),
			linesBuf.String(),
		})
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, "Uncovered Lines", header, rows)
}

func (f *CSVFormatter) renderAnnotations(buf *bytes.Buffer, stats []coverage.Stats) {
	if stats == nil {
		return
	}

	header := []string{"name", "line_numbers"}

	var rows [][]string

	for _, s := range stats {
		if len(s.AnnotationsWithoutComments) == 0 {
			continue
		}

		rows = append(rows, []string{
			s.Name,
			sliceIntsStr(s.AnnotationsWithoutComments, ", "),
		})
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, "Annotations", header, rows)
}

//nolint:maintidx // CSV rendering with straightforward field iteration
func (f *CSVFormatter) renderDiff(buf *bytes.Buffer, d *DiffSection) {
	if d == nil {
		return
	}

	// Diff meta sub-section
	thresholdStr := ""
	meetsStr := ""

	if d.Threshold != nil {
		thresholdStr = formatFloat2(*d.Threshold)
		meetsStr = strconv.FormatBool(d.MeetsThreshold)
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, "Diff",
		[]string{"threshold", "meets_threshold", "percentage"},
		[][]string{{thresholdStr, meetsStr, formatFloat2(d.Percentage)}},
	)

	// Diff Changes sub-section
	if len(d.Changes) == 0 {
		return
	}

	header := []string{
		"name", "current_coverage_%", "current_total", "current_covered",
		"base_coverage_%", "base_total", "base_covered",
	}

	var rows [][]string

	for _, ch := range d.Changes {
		row := []string{
			ch.Current.Name,
			formatFloat(ch.Current.CoveredPercentageF()),
			strconv.FormatInt(ch.Current.Total, 10),
			strconv.FormatInt(ch.Current.Covered, 10),
		}

		if ch.Base != nil {
			row = append(row,
				formatFloat(ch.Base.CoveredPercentageF()),
				strconv.FormatInt(ch.Base.Total, 10),
				strconv.FormatInt(ch.Base.Covered, 10),
			)
		} else {
			row = append(row, "", "", "")
		}

		rows = append(rows, row)
	}

	fmt.Fprintln(buf)
	writeCSVSection(buf, "Diff Changes", header, rows)
}

// writeCSVSection writes a comment line, CSV header, and data rows to buf.
func writeCSVSection(buf *bytes.Buffer, comment string, header []string, rows [][]string) {
	fmt.Fprintf(buf, "# %s\n", comment)

	w := csv.NewWriter(buf)
	w.Write(header)  //nolint:errcheck // writing to bytes.Buffer
	w.WriteAll(rows) //nolint:errcheck // writing to bytes.Buffer
}

// formatFloat formats a float64 with one decimal place (for coverage percentages).
func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}

// formatFloat2 formats a float64 with two decimal places (for diff threshold/percentage).
func formatFloat2(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}
