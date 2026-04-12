package coverage

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
)

func findModuleDirective(log *zap.Logger, rootDir string) string {
	goModFile := findGoModFile(log, rootDir)
	if goModFile == "" {
		log.Warn("go.mod file not found in root directory (consider setting up source dir)",
			zap.String("dir", rootDir),
		)

		return ""
	}

	log.Debug("go.mod file found", zap.String("file", goModFile))

	module := readModuleDirective(goModFile)
	if module == "" { // coverage-ignore
		log.Warn("`module` directive not found")
	}

	log.Debug("using module directive", zap.String("module", module))

	return module
}

func findGoModFile(log *zap.Logger, rootDir string) string {
	goModFile := findGoModFromRoot(log, rootDir)
	if goModFile != "" {
		return goModFile
	}

	// fallback: search the entire directory tree for go.mod
	return findGoModWithWalk(log, rootDir)
}

func findGoModWithWalk(log *zap.Logger, rootDir string) string { // coverage-ignore
	var goModFiles []string

	err := filepath.Walk(rootDir, func(file string, info os.FileInfo, err error) error {
		if err != nil { // coverage-ignore
			return err
		}

		if info.Name() == "go.mod" {
			goModFiles = append(goModFiles, file)
		}

		return nil
	})
	if err != nil {
		log.Error("listing files (go.mod search)", zap.Error(err))
	}

	if len(goModFiles) == 0 {
		log.Warn("go.mod file not found via walk method")
		return ""
	}

	if len(goModFiles) > 1 {
		log.Warn("found multiple go.mod files via walk method")
		return ""
	}

	return goModFiles[0]
}

func findGoModFromRoot(log *zap.Logger, rootDir string) string {
	files, err := os.ReadDir(rootDir)
	if err != nil { // coverage-ignore
		log.Error("reading directory", zap.Error(err))
		return ""
	}

	for _, info := range files {
		if info.Name() == "go.mod" {
			return filepath.Join(rootDir, info.Name())
		}
	}

	return ""
}

func readModuleDirective(filename string) string {
	file, err := os.Open(filename)
	if err != nil { // coverage-ignore
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}

	return "" // coverage-ignore
}
