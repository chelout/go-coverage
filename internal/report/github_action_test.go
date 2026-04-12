package report_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/coverage"
	"github.com/chelout/go-coverage/internal/report"
)

func TestGithubActionEmitter_FileErrors(t *testing.T) {
	t.Parallel()

	r := report.Report{
		FileCoverage: &report.CoverageSection{
			BelowThreshold: []coverage.Stats{
				{Name: "foo.go", Total: 20, Covered: 10, Threshold: 70},
			},
		},
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		Pass:          true,
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	output := buf.String()
	assert.Contains(t, output, "::error file=foo.go")
	assert.Contains(t, output, "File test coverage below threshold")
	assert.Equal(t, 1, strings.Count(output, "::error"))
}

func TestGithubActionEmitter_PackageErrors(t *testing.T) {
	t.Parallel()

	r := report.Report{
		PackageCoverage: &report.CoverageSection{
			BelowThreshold: []coverage.Stats{
				{Name: "pkg/foo", Total: 100, Covered: 50, Threshold: 80},
			},
		},
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		Pass:          true,
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	output := buf.String()
	assert.Contains(t, output, "::error title=Package test coverage below threshold")
	assert.Contains(t, output, "pkg/foo")
}

func TestGithubActionEmitter_TotalError(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          false,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 50},
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	output := buf.String()
	assert.Contains(t, output, "::error title=Total test coverage below threshold")
}

func TestGithubActionEmitter_NoErrorsWhenPass(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	assert.Empty(t, buf.String())
}

func TestGithubActionEmitter_AnnotationErrors(t *testing.T) {
	t.Parallel()

	r := report.Report{
		Pass:          true,
		TotalCoverage: coverage.Stats{Total: 100, Covered: 100},
		Annotations: []coverage.Stats{
			{Name: "test.go", AnnotationsWithoutComments: []int{10, 20}},
		},
	}

	buf := &bytes.Buffer{}
	e := &report.GithubActionEmitter{}
	e.Emit(buf, r)

	output := buf.String()
	assert.Equal(t, 2, strings.Count(output, "::error"))
	assert.Contains(t, output, "line=10")
	assert.Contains(t, output, "line=20")
	assert.Contains(t, output, "Missing explanation for coverage-ignore")
}
