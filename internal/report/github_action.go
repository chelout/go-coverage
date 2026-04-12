package report

import (
	"fmt"
	"io"
)

// GithubActionEmitter writes GitHub Actions ::error annotations to the writer.
type GithubActionEmitter struct{}

func (e *GithubActionEmitter) Emit(w io.Writer, r Report) {
	if s := r.FileCoverage; s != nil {
		for _, stats := range s.BelowThreshold {
			title := "File test coverage below threshold"
			msg := fmt.Sprintf(
				"%s: coverage: %s; threshold: %d%%",
				title, stats.Str(), stats.Threshold,
			)

			fmt.Fprintf(w, "::error file=%s,title=%s,line=1::%s\n", stats.Name, title, msg)
		}
	}

	if s := r.PackageCoverage; s != nil {
		for _, stats := range s.BelowThreshold {
			title := "Package test coverage below threshold"
			msg := fmt.Sprintf(
				"%s: package: %s; coverage: %s; threshold: %d%%",
				title, stats.Name, stats.Str(), stats.Threshold,
			)

			fmt.Fprintf(w, "::error title=%s::%s\n", title, msg)
		}
	}

	if !r.Pass && r.TotalCoverage.Total > 0 {
		title := "Total test coverage below threshold"
		msg := fmt.Sprintf(
			"%s: coverage: %s",
			title, r.TotalCoverage.Str(),
		)

		fmt.Fprintf(w, "::error title=%s::%s\n", title, msg)
	}

	if r.Annotations != nil {
		for _, stats := range r.Annotations {
			for _, line := range stats.AnnotationsWithoutComments {
				title := "Missing explanation for coverage-ignore"
				msg := title + ": add an explanation after the coverage-ignore annotation"

				fmt.Fprintf(w, "::error file=%s,title=%s,line=%d::%s\n",
					stats.Name, title, line, msg)
			}
		}
	}
}
