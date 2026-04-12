package coverage_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	. "github.com/chelout/go-coverage/internal/coverage"
)

func Test_parseProfiles(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		return
	}

	_, err := ParseProfiles(zap.NewNop(), []string{""})
	assert.Error(t, err)

	_, err = ParseProfiles(zap.NewNop(), []string{profileOK, profileNOKInvalidLength})
	assert.Error(t, err)

	_, err = ParseProfiles(zap.NewNop(), []string{profileOK, profileNOKInvalidData})
	assert.Error(t, err)

	p1, err := ParseProfiles(zap.NewNop(), []string{profileOK, profileOKFull})
	assert.NoError(t, err)
	assert.NotEmpty(t, p1)

	p2, err := ParseProfiles(zap.NewNop(), []string{profileOKFull})
	assert.NoError(t, err)
	assert.Equal(t, p1, p2)

	p3, err := ParseProfiles(zap.NewNop(), []string{profileOK})
	assert.NoError(t, err)
	assert.NotEmpty(t, p3)
}
