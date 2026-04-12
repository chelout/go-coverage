package render

import "strings"

// emojiMap maps GitHub markdown shortcodes to unicode emoji.
//
//nolint:gochecknoglobals // package-level lookup table
var emojiMap = map[string]string{
	":white_check_mark:": "✅",
	":x:":                "❌",
}

// ReplaceEmoji replaces GitHub emoji shortcodes with unicode equivalents.
func ReplaceEmoji(md string) string {
	for shortcode, emoji := range emojiMap {
		md = strings.ReplaceAll(md, shortcode, emoji)
	}

	return md
}
