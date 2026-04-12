package coverage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	. "github.com/chelout/go-coverage/internal/coverage"
)

func TestCoveredPercentage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		percentage int
		total      int64
		covered    int64
	}{
		{percentage: 0, total: 0, covered: 0},
		{percentage: 0, total: 0, covered: 1},
		{percentage: 100, total: 1, covered: 1},
		{percentage: 10, total: 10, covered: 1},
		{percentage: 22, total: 9, covered: 2}, // 22.222.. should round down to 22
		{percentage: 66, total: 9, covered: 6}, // 66.666.. should round down to 66
		{percentage: 73, total: 274, covered: 200},
	}

	for _, tc := range tests {
		assert.Equal(t, tc.percentage, CoveredPercentage(tc.total, tc.covered))
	}
}

func TestStatStr(t *testing.T) {
	t.Parallel()

	assert.Equal(t, " 0.0% (0/0)", Stats{}.Str())
	assert.Equal(t, " 9.1% (1/11)", Stats{Covered: 1, Total: 11}.Str())
	assert.Equal(t, "22.2% (2/9)", Stats{Covered: 2, Total: 9}.Str())
	assert.Equal(t, "73.0% (200/274)", Stats{Covered: 200, Total: 274}.Str())
	assert.Equal(t, "100% (10/10)", Stats{Covered: 10, Total: 10}.Str())
}

func TestUncoveredLinesCount(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 3, Stats{Total: 10, Covered: 7}.UncoveredLinesCount())
	assert.Equal(t, 0, Stats{Total: 0, Covered: 0}.UncoveredLinesCount())
}

func TestCoveredPercentageFNR(t *testing.T) {
	t.Parallel()

	// Should NOT round: 2/3 = 66.6666...
	result := Stats{Total: 3, Covered: 2}.CoveredPercentageFNR()
	assert.InDelta(t, 66.6666, result, 0.01)
	// Make sure it is NOT rounded to 66.7
	assert.NotEqual(t, 66.7, result)

	// Edge case: Total=0 → 0
	assert.InDelta(t, 0.0, Stats{Total: 0, Covered: 0}.CoveredPercentageFNR(), 0.001)

	// Edge case: Total==Covered → 100
	assert.InDelta(t, 100.0, Stats{Total: 5, Covered: 5}.CoveredPercentageFNR(), 0.001)
}

func TestStatsSearchMap(t *testing.T) {
	t.Parallel()

	stats := []Stats{
		{Name: "alpha", Total: 10, Covered: 5},
		{Name: "beta", Total: 20, Covered: 15},
	}

	m := StatsSearchMap(stats)
	assert.Len(t, m, 2)

	s, ok := m["alpha"]
	assert.True(t, ok)
	assert.Equal(t, int64(10), s.Total)

	s, ok = m["beta"]
	assert.True(t, ok)
	assert.Equal(t, int64(20), s.Total)

	_, ok = m["missing"]
	assert.False(t, ok)

	// Empty slice
	m = StatsSearchMap([]Stats{})
	assert.Empty(t, m)
}

func TestStatsPluckName(t *testing.T) {
	t.Parallel()

	stats := []Stats{
		{Name: "foo"},
		{Name: "bar"},
		{Name: "baz"},
	}

	names := StatsPluckName(stats)
	assert.Equal(t, []string{"foo", "bar", "baz"}, names)

	// Empty slice
	names = StatsPluckName([]Stats{})
	assert.Empty(t, names)
}

func TestStatsFilterWithUncoveredLines(t *testing.T) {
	t.Parallel()

	stats := []Stats{
		{Name: "has-uncovered", UncoveredLines: []int{1, 2, 3}},
		{Name: "fully-covered", UncoveredLines: nil},
		{Name: "also-uncovered", UncoveredLines: []int{10}},
		{Name: "empty-slice", UncoveredLines: []int{}},
	}

	filtered := StatsFilterWithUncoveredLines(stats)
	assert.Len(t, filtered, 2)
	assert.Equal(t, "has-uncovered", filtered[0].Name)
	assert.Equal(t, "also-uncovered", filtered[1].Name)
}

func TestStatsFilterWithCoveredLines(t *testing.T) {
	t.Parallel()

	stats := []Stats{
		{Name: "has-uncovered", UncoveredLines: []int{1, 2, 3}},
		{Name: "fully-covered", UncoveredLines: nil},
		{Name: "also-uncovered", UncoveredLines: []int{10}},
		{Name: "empty-slice", UncoveredLines: []int{}},
	}

	filtered := StatsFilterWithCoveredLines(stats)
	assert.Len(t, filtered, 2)
	assert.Equal(t, "fully-covered", filtered[0].Name)
	assert.Equal(t, "empty-slice", filtered[1].Name)
}

func TestStatsFilterWithMissingExplanations(t *testing.T) {
	t.Parallel()

	stats := []Stats{
		{Name: "missing", AnnotationsWithoutComments: []int{5, 10}},
		{Name: "ok", AnnotationsWithoutComments: nil},
		{Name: "also-missing", AnnotationsWithoutComments: []int{1}},
		{Name: "empty-slice", AnnotationsWithoutComments: []int{}},
	}

	filtered := StatsFilterWithMissingExplanations(stats)
	assert.Len(t, filtered, 2)
	assert.Equal(t, "missing", filtered[0].Name)
	assert.Equal(t, "also-missing", filtered[1].Name)
}

func TestStatsSerialization(t *testing.T) {
	t.Parallel()

	stats := []Stats{
		{Name: "foo", Total: 11, Covered: 1},
		{Name: "bar", Total: 9, Covered: 2},
	}

	b := StatsSerialize(stats)
	assert.Equal(t, "foo;11;1\nbar;9;2\n", string(b))

	ds, err := StatsDeserialize(b)
	assert.NoError(t, err)
	assert.Equal(t, stats, ds)

	// ignore empty lines
	ds, err = StatsDeserialize([]byte("\n\n\n\n"))
	assert.NoError(t, err)
	assert.Empty(t, ds)

	// invalid formats
	_, err = StatsDeserialize([]byte("foo;11;"))
	assert.Error(t, err)

	_, err = StatsDeserialize([]byte("foo;;11"))
	assert.Error(t, err)

	_, err = StatsDeserialize([]byte("foo;"))
	assert.Error(t, err)
}
