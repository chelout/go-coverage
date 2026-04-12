package report_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/report"
)

func Test_SetGithubActionOutput(t *testing.T) {
	if testing.Short() {
		return
	}

	t.Run("no env file", func(t *testing.T) {
		t.Setenv("GITHUB_OUTPUT", "")

		err := report.SetGithubActionOutput(0, "")
		assert.Error(t, err)
	})

	t.Run("ok", func(t *testing.T) {
		testFile := t.TempDir() + "/ga.output"

		t.Setenv("GITHUB_OUTPUT", testFile)

		err := report.SetGithubActionOutput(85, "")
		assert.NoError(t, err)

		contentBytes, err := os.ReadFile(testFile)
		assert.NoError(t, err)

		content := string(contentBytes)
		assert.Equal(t, 1, strings.Count(content, "total-coverage"))
		assert.Equal(t, 1, strings.Count(content, "report"))
		assert.Contains(t, content, "total-coverage=85")
	})
}
