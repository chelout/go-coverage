package coverage_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	. "github.com/chelout/go-coverage/internal/coverage"
)

func Test_FindGoModFile(t *testing.T) {
	t.Parallel()

	assert.Empty(t, FindGoModFile(zap.NewNop(), ""))
	assert.Equal(t, "../../go.mod", filepath.ToSlash(FindGoModFile(zap.NewNop(), "../../")))
}
