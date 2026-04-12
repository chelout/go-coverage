package check_test

import (
	crand "crypto/rand"
	"encoding/hex"
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/chelout/go-coverage/internal/check"
	"github.com/chelout/go-coverage/internal/coverage"
)

func ptr[T any](t T) *T {
	return &t
}

func mergeStats(a, b []coverage.Stats) []coverage.Stats {
	r := make([]coverage.Stats, 0, len(a)+len(b))
	r = append(r, a...)
	r = append(r, b...)

	return r
}

func randStats(localPrefix string, minc, maxc int) []coverage.Stats {
	const count = 100

	coverageGen := makeCoverageGenFn(minc, maxc)
	result := make([]coverage.Stats, 0, count)

	for {
		pkg := randPackageName(localPrefix)

		for range rand.Int31n(10) {
			total, covered := coverageGen()
			stat := coverage.Stats{
				Name:    randFileName(pkg),
				Covered: covered,
				Total:   total,
				// should have at least 1 uncovered line if has file has uncovered lines
				UncoveredLines: make([]int, min(1, total-covered)),
			}
			result = append(result, stat)

			if len(result) == count {
				return result
			}
		}
	}
}

func makeCoverageGenFn(minc, maxc int) func() (total, covered int64) {
	return func() (int64, int64) {
		tc := rand.Intn(maxc-minc+1) + minc
		if tc == 0 {
			return 0, 0
		}

		for {
			covered := int64(rand.Intn(200))
			total := int64(float64(100*covered) / float64(tc))

			cp := coverage.CoveredPercentage(total, covered)
			if cp >= minc && cp <= maxc {
				return total, covered
			}
		}
	}
}

func randPackageName(localPrefix string) string {
	if localPrefix != "" {
		localPrefix += "/"
	}

	return localPrefix + randName()
}

func randFileName(pkg string) string {
	return pkg + "/" + randName() + ".go"
}

func randName() string {
	buf := make([]byte, 10)

	_, err := crand.Read(buf)
	if err != nil {
		panic(err) //nolint:forbidigo // okay here because it is only used for tests
	}

	return hex.EncodeToString(buf)
}

func assertPrefix(t *testing.T, result AnalyzeResult, prefix string, has bool) {
	t.Helper()

	checkPrefix := func(stats []coverage.Stats) {
		for _, stat := range stats {
			assert.Equal(t, has, strings.Contains(stat.Name, prefix))
		}
	}

	checkPrefix(result.FilesBelowThreshold)
	checkPrefix(result.PackagesBelowThreshold)
}
