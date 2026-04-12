package render_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/chelout/go-coverage/internal/render"
)

func TestReplaceEmoji(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "white_check_mark replaced",
			input:    ":white_check_mark: 93%",
			expected: "✅ 93%",
		},
		{
			name:     "x replaced",
			input:    ":x: 40%",
			expected: "❌ 40%",
		},
		{
			name:     "multiple replacements",
			input:    ":white_check_mark: file1\n:x: file2\n:white_check_mark: file3",
			expected: "✅ file1\n❌ file2\n✅ file3",
		},
		{
			name:     "no shortcodes unchanged",
			input:    "plain text with no emoji",
			expected: "plain text with no emoji",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result := render.ReplaceEmoji(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
