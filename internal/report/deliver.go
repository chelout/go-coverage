package report

import (
	"fmt"
	"io"
	"os"
)

// Deliver routes formatted output to its target based on config.
func Deliver(w io.Writer, output string, cfg OutputConfig) {
	if cfg.FileName != "" {
		writeFile(cfg.FileName, output) //nolint:errcheck // relax
	} else {
		io.WriteString(w, output) //nolint:errcheck // relax
	}
}

func writeFile(path, content string) error {
	err := os.WriteFile(path, []byte(content), 0o644) //nolint:mnd,gosec // relax
	if err != nil {
		return fmt.Errorf("writing file %s: %w", path, err)
	}

	return nil
}
