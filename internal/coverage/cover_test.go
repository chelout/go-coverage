package coverage_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"golang.org/x/tools/cover"

	. "github.com/chelout/go-coverage/internal/coverage"
)

const (
	testdataDir             = "../../testdata/"
	profileOK               = testdataDir + "ok.profile"
	profileOKFull           = testdataDir + "ok_full.profile"
	profileNOK              = testdataDir + "nok.profile"
	profileNOKInvalidLength = testdataDir + "invalid_length.profile"
	profileNOKInvalidData   = testdataDir + "invalid_data.profile"

	prefix        = "github.com/chelout/go-coverage"
	coverFilename = "internal/coverage/cover.go"

	sourceDir = "../../"
)

func Test_GenerateCoverageStats(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		return
	}

	// should not be able to read directory
	stats, err := GenerateCoverageStats(zap.NewNop(), Config{Profiles: []string{t.TempDir()}})
	assert.Error(t, err)
	assert.Empty(t, stats)

	// should get error parsing invalid profile file
	stats, err = GenerateCoverageStats(zap.NewNop(), Config{
		Profiles:  []string{profileNOK},
		SourceDir: sourceDir,
	})
	assert.Error(t, err)
	assert.Empty(t, stats)

	// should be okay to read valid profile
	stats1, err := GenerateCoverageStats(zap.NewNop(), Config{
		Profiles:  []string{profileOK},
		SourceDir: sourceDir,
	})
	assert.NoError(t, err)
	assert.NotEmpty(t, stats1)

	// should be okay to read valid profile
	stats2, err := GenerateCoverageStats(zap.NewNop(), Config{
		Profiles:     []string{profileOK},
		ExcludePaths: []string{`cover\.go$`},
		SourceDir:    sourceDir,
	})
	assert.NoError(t, err)
	assert.NotEmpty(t, stats2)
	// stats2 should have less total statements because cover.go should have been excluded
	assert.Greater(t, StatsCalcTotal(stats1).Total, StatsCalcTotal(stats2).Total)

	// should have total coverage because of second profile
	stats3, err := GenerateCoverageStats(zap.NewNop(), Config{
		Profiles:  []string{profileOK, profileOKFull},
		SourceDir: sourceDir,
	})
	assert.NoError(t, err)
	assert.NotEmpty(t, stats3)
	assert.Equal(t, 100, StatsCalcTotal(stats3).CoveredPercentage())
}

func Test_findFile(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		return
	}

	const filename = "internal/coverage/cover.go"

	findFile := FindFileCreator(zap.NewNop(), "../../")
	findFileFallbackToImport := FindFileCreator(zap.NewNop(), "")

	file, noPrefixName, found := findFile(prefix + "/" + filename)
	assert.True(t, found)
	assert.Equal(t, filename, noPrefixName)
	assert.True(t, strings.HasSuffix(file, filepath.FromSlash(filename)))

	file, noPrefixName, found = findFileFallbackToImport(prefix + "/" + filename)
	assert.True(t, found)
	assert.Equal(t, filename, noPrefixName)
	assert.True(t, strings.HasSuffix(file, filepath.FromSlash(filename)))

	_, _, found = findFile(prefix + "/main1.go")
	assert.False(t, found)

	_, _, found = findFile("")
	assert.False(t, found)

	_, _, found = findFile(prefix)
	assert.False(t, found)
}

func Test_findAnnotations(t *testing.T) {
	t.Parallel()

	_, _, err := FindAnnotations(nil, false)
	assert.Error(t, err)

	_, _, err = FindAnnotations([]byte{}, false)
	assert.Error(t, err)

	const source = `
	package foo
	func foo() int { // coverage-ignore
		a := 0
		for i := range 10 { // coverage-ignore
			a += i
		}
		return a
	}
	`

	comments, _, err := FindAnnotations([]byte(source), false)
	assert.NoError(t, err)
	assert.Equal(t, []int{3, 5}, PluckStartLine(comments))
}

func Test_findAnnotationsWithComment(t *testing.T) {
	t.Parallel()

	_, _, err := FindAnnotations(nil, true)
	assert.Error(t, err)

	_, _, err = FindAnnotations([]byte{}, true)
	assert.Error(t, err)

	const source = `
	package foo
	func foo() int { // coverage-ignore
		a := 0
		// This is a regular comment
		for i := range 10 { // coverage-ignore - this has an explanation
			a += i
		}
		if a > 5 { // coverage-ignore
			a = 5
		}
		return a
	}
	`

	validAnnotations, withoutComment, err := FindAnnotations([]byte(source), true)
	assert.NoError(t, err)
	assert.Equal(t, []int{3, 6, 9}, PluckStartLine(validAnnotations))
	assert.Equal(t, []int{3, 9}, PluckStartLine(withoutComment))

	validAnnotations, withoutComment, err = FindAnnotations([]byte(source), false)
	assert.NoError(t, err)
	assert.Equal(t, []int{3, 6, 9}, PluckStartLine(validAnnotations))
	assert.Empty(t, withoutComment)
}

func Test_findFuncs(t *testing.T) {
	t.Parallel()

	_, _, err := FindFuncsAndBlocks(nil)
	assert.Error(t, err)

	_, _, err = FindFuncsAndBlocks([]byte{})
	assert.Error(t, err)

	const source = `
	package foo
	func foo() int {
		return 1
	}
	func bar() int {
		a := 0
		for range 10 {
			a += 1
		}
		return a
	}
	func baraba() int {
		a := 0
		for i:=0;i<10; i++ {
			a += 1
		}
		return a
	}
	func zab(a int) int {
		if a == 0 {
			return a + 1
		} else if a == 1 {
			return a + 2
		}
		return a
	}
	`

	funcs, blocks, err := FindFuncsAndBlocks([]byte(source))
	assert.NoError(t, err)
	assert.Equal(t, []int{3, 6, 13, 20}, PluckStartLine(funcs))
	assert.Equal(t, []Extent{
		{8, 16, 10, 4},
		{15, 22, 17, 4},
		{21, 13, 23, 4},
		{23, 20, 25, 4},
	}, blocks)
}

func Test_sumCoverage(t *testing.T) {
	t.Parallel()

	funcs := []Extent{
		{StartLine: 1, EndLine: 10},
		{StartLine: 12, EndLine: 20},
	}
	profile := &cover.Profile{Blocks: []cover.ProfileBlock{
		{StartLine: 1, EndLine: 2, NumStmt: 1},
		{StartLine: 2, EndLine: 3, NumStmt: 1},
		{StartLine: 4, EndLine: 5, NumStmt: 1},
		{StartLine: 5, EndLine: 6, NumStmt: 1},
		{StartLine: 6, EndLine: 10, NumStmt: 1},
		{StartLine: 12, EndLine: 20, NumStmt: 5},
	}}

	s := SumCoverage(profile, funcs, nil, nil)
	expected := Stats{Total: 10, Covered: 0, UncoveredLines: []int{
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	}}
	assert.Equal(t, expected, s)

	// Coverage should be empty when every function is excluded
	s = SumCoverage(profile, funcs, nil, funcs)
	assert.Equal(t, Stats{Total: 0, Covered: 0}, s)

	// Case when annotations is set on block (it should ignore whole block)
	annotations := []Extent{{StartLine: 4, EndLine: 4}}
	blocks := []Extent{{StartLine: 4, EndLine: 10}}
	s = SumCoverage(profile, funcs, blocks, annotations)
	expected = Stats{Total: 7, Covered: 0, UncoveredLines: []int{
		1, 2, 3, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	}}
	assert.Equal(t, expected, s)
}
