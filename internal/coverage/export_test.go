package coverage

import "go.uber.org/zap"

var (
	FindFileCreator    = findFileCreator
	FindAnnotations    = findAnnotations
	FindFuncsAndBlocks = findFuncsAndBlocks
	ParseProfiles      = parseProfiles
	SumCoverage        = sumCoverage
	FindGoModFile      = findGoModFile
	PluckStartLine     = pluckStartLine
)

var NopLogger = zap.NewNop

type Extent = extent
