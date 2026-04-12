# Move pkg/testcoverage/ to internal/ — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Move all code from `pkg/testcoverage/` to `internal/` with cleaner package decomposition: split config, eliminate path package, reorganize root files.

**Architecture:** The monolithic `pkg/testcoverage/` package is split into focused `internal/` sub-packages: `config/` (types & parsing), `check/` (orchestration & analysis), `coverage/` (profile parsing), `report/` (formatting & delivery), `logger/` (logging). The `path/` utility package is eliminated by replacing with `filepath.FromSlash`/`filepath.ToSlash` from stdlib.

**Tech Stack:** Go 1.26, module `github.com/vladopajic/go-test-coverage/v2`

---

## File Structure

### New directories to create
```
internal/
internal/check/
internal/check/testdata/   (symlink or copy from shared testdata)
internal/config/
internal/coverage/
internal/report/
internal/logger/
internal/testdata/         (shared test fixtures)
```

### File mapping (old → new)

**Source files:**
| Old Path | New Path | Package Name | Notes |
|----------|----------|-------------|-------|
| `pkg/testcoverage/check.go` | `internal/check/check.go` | `check` | Update imports, package decl |
| `pkg/testcoverage/types.go` | `internal/check/analyze.go` | `check` | Rename file, update imports |
| `pkg/testcoverage/utils.go` | `internal/check/override.go` | `check` | Rename file, update imports |
| `pkg/testcoverage/config.go` | `internal/config/config.go` | `config` | Extract to own package |
| `pkg/testcoverage/coverage/cover.go` | `internal/coverage/cover.go` | `coverage` | Replace path imports with filepath |
| `pkg/testcoverage/coverage/module.go` | `internal/coverage/module.go` | `coverage` | Update imports |
| `pkg/testcoverage/coverage/profile.go` | `internal/coverage/profile.go` | `coverage` | Update imports |
| `pkg/testcoverage/coverage/types.go` | `internal/coverage/types.go` | `coverage` | No changes needed |
| `pkg/testcoverage/report/*.go` (12 files) | `internal/report/*.go` | `report` | Update coverage import path |
| `pkg/testcoverage/logger/logger.go` | `internal/logger/logger.go` | `logger` | No changes needed |
| `pkg/testcoverage/path/path.go` | *DELETED* | — | Replaced by filepath stdlib |

**Test files:**
| Old Path | New Path | Package Name |
|----------|----------|-------------|
| `pkg/testcoverage/check_test.go` | `internal/check/check_test.go` | `check_test` |
| `pkg/testcoverage/types_test.go` | `internal/check/analyze_test.go` | `check_test` |
| `pkg/testcoverage/helpers_test.go` | `internal/check/helpers_test.go` | `check_test` |
| `pkg/testcoverage/export_test.go` | `internal/check/export_test.go` | `check` |
| `pkg/testcoverage/config_test.go` | `internal/config/config_test.go` | `config_test` |
| `pkg/testcoverage/coverage/*_test.go` | `internal/coverage/*_test.go` | `coverage` / `coverage_test` |
| `pkg/testcoverage/report/*_test.go` | `internal/report/*_test.go` | `report_test` |
| `pkg/testcoverage/path/path_test.go` | *DELETED* | — |
| `cmd/go-test-coverage/main_config_test.go` | same location | `main` |

**Test data:**
| Old Path | New Path | Notes |
|----------|----------|-------|
| `pkg/testcoverage/testdata/consts.go` | `internal/testdata/consts.go` | Update package refs |
| `pkg/testcoverage/testdata/*.profile` | `internal/testdata/*.profile` | **Must regenerate** — line numbers shift |
| `pkg/testcoverage/testdata/*.testcoverage` | `internal/testdata/*.testcoverage` | **Must regenerate** `breakdown_ok`; keep `breakdown_nok` |

### Dependency graph (no cycles)
```
cmd/go-test-coverage/
  └→ internal/check/
  └→ internal/config/
  └→ internal/logger/
  └→ internal/report/    (for Format type in CLI args)

internal/check/
  └→ internal/config/
  └→ internal/coverage/
  └→ internal/report/
  └→ internal/logger/

internal/config/
  └→ internal/report/    (for OutputConfig embedded in Config)

internal/report/
  └→ internal/coverage/  (for Stats, FileCoverageDiff)

internal/coverage/
  └→ internal/logger/

internal/logger/
  └→ (standalone — only external deps)
```

### Import path mapping
| Old Import | New Import |
|-----------|-----------|
| `.../pkg/testcoverage` | `.../internal/check` AND/OR `.../internal/config` |
| `.../pkg/testcoverage/coverage` | `.../internal/coverage` |
| `.../pkg/testcoverage/report` | `.../internal/report` |
| `.../pkg/testcoverage/logger` | `.../internal/logger` |
| `.../pkg/testcoverage/path` | `path/filepath` (stdlib) |
| `.../pkg/testcoverage/testdata` | `.../internal/testdata` |

---

## Task 1: Create directory structure and move logger/

**Files:**
- Create: `internal/`, `internal/check/`, `internal/config/`, `internal/coverage/`, `internal/report/`, `internal/logger/`, `internal/testdata/`
- Move: `pkg/testcoverage/logger/logger.go` → `internal/logger/logger.go`

- [ ] **Step 1: Create directories**

```bash
mkdir -p internal/{check,config,coverage,report,logger,testdata}
```

- [ ] **Step 2: Move logger (no changes needed — package name stays `logger`, no internal imports)**

```bash
cp pkg/testcoverage/logger/logger.go internal/logger/logger.go
```

- [ ] **Step 3: Commit**

```bash
git add internal/logger/logger.go
git commit -m "refactor: create internal/ structure, move logger"
```

---

## Task 2: Move coverage/ (absorb path/ via stdlib)

**Files:**
- Move: `pkg/testcoverage/coverage/*.go` → `internal/coverage/*.go`
- Delete: `pkg/testcoverage/path/` (replaced by `filepath.FromSlash`/`filepath.ToSlash`)

- [ ] **Step 1: Copy coverage source files**

```bash
cp pkg/testcoverage/coverage/cover.go internal/coverage/cover.go
cp pkg/testcoverage/coverage/module.go internal/coverage/module.go
cp pkg/testcoverage/coverage/profile.go internal/coverage/profile.go
cp pkg/testcoverage/coverage/types.go internal/coverage/types.go
```

- [ ] **Step 2: Update imports in `internal/coverage/cover.go`**

Replace import block — remove `path` import, update `logger` import:

```go
// OLD:
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/logger"
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/path"

// NEW:
"github.com/vladopajic/go-test-coverage/v2/internal/logger"
```

Replace all usages of `path.NormalizeForOS(...)` with `filepath.FromSlash(...)` and `path.NormalizeForTool(...)` with `filepath.ToSlash(...)`. The `"path/filepath"` import already exists in this file.

Specifically in `findFileCreator()`:
- Line 148: `path.NormalizeForTool(file)` → `filepath.ToSlash(file)` (2 occurrences on same line)
- Line 160: `path.NormalizeForOS(fPath)` → `filepath.FromSlash(fPath)`
- Line 168: `if path, name, found := findFsSearch(fileName)` — rename local variable `path` to `fPath` to avoid shadowing (this local var shadows the removed import, but since the import is removed, just verify no shadowing with `filepath`)

In `listAllFiles()`:
- Line 191: `path.NormalizeForTool(name)` → `filepath.ToSlash(name)`

- [ ] **Step 3: Update imports in `internal/coverage/module.go`**

```go
// OLD:
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/logger"
// NEW:
"github.com/vladopajic/go-test-coverage/v2/internal/logger"
```

- [ ] **Step 4: Update imports in `internal/coverage/profile.go`**

```go
// OLD:
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/logger"
// NEW:
"github.com/vladopajic/go-test-coverage/v2/internal/logger"
```

- [ ] **Step 5: Copy coverage test files**

```bash
cp pkg/testcoverage/coverage/cover_test.go internal/coverage/cover_test.go
cp pkg/testcoverage/coverage/export_test.go internal/coverage/export_test.go
cp pkg/testcoverage/coverage/module_test.go internal/coverage/module_test.go
cp pkg/testcoverage/coverage/profile_test.go internal/coverage/profile_test.go
cp pkg/testcoverage/coverage/types_test.go internal/coverage/types_test.go
```

- [ ] **Step 6: Update imports in coverage test files**

In `internal/coverage/cover_test.go`:
```go
// OLD:
. "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/path"
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/testdata"
// NEW:
. "github.com/vladopajic/go-test-coverage/v2/internal/coverage"
"path/filepath"
"github.com/vladopajic/go-test-coverage/v2/internal/testdata"
```

Replace `path.NormalizeForOS(...)` → `filepath.FromSlash(...)` in test code.

Update `testdataDir` and `sourceDir` constants:
```go
// OLD:
testdataDir = "../testdata/"
sourceDir   = "../../../"
// NEW:
testdataDir = "../testdata/"   // same — internal/coverage/../testdata/ = internal/testdata/
sourceDir   = "../../"         // internal/coverage/../../ = repo root
```

Update `coverFilename`:
```go
// OLD:
coverFilename = "pkg/testcoverage/coverage/cover.go"
// NEW:
coverFilename = "internal/coverage/cover.go"
```

In `internal/coverage/module_test.go`:
```go
// OLD:
. "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/path"
// NEW:
. "github.com/vladopajic/go-test-coverage/v2/internal/coverage"
"path/filepath"
```

Replace `path.NormalizeForTool(...)` → `filepath.ToSlash(...)`.

Update `FindGoModFile` test:
```go
// OLD:
assert.Equal(t, "../../../go.mod", path.NormalizeForTool(FindGoModFile("../../../")))
// NEW:
assert.Equal(t, "../../go.mod", filepath.ToSlash(FindGoModFile("../../")))
```

In `internal/coverage/profile_test.go` and `internal/coverage/types_test.go`:
```go
// OLD:
. "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
// NEW:
. "github.com/vladopajic/go-test-coverage/v2/internal/coverage"
```

In `internal/coverage/profile_test.go`, also update testdata import if present.

- [ ] **Step 7: Commit**

```bash
git add internal/coverage/
git commit -m "refactor: move coverage/ to internal/, replace path/ with filepath stdlib"
```

---

## Task 3: Move report/

**Files:**
- Move: `pkg/testcoverage/report/*.go` (12 source + 8 test files) → `internal/report/`

- [ ] **Step 1: Copy all report files**

```bash
cp pkg/testcoverage/report/*.go internal/report/
```

- [ ] **Step 2: Update imports in report source files that reference coverage**

Files that import coverage: `build.go`, `input.go`, `markdown.go`, `report.go`, `text.go`.

In each, replace:
```go
// OLD:
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
// NEW:
"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
```

Files with NO internal imports (no changes needed): `config.go`, `deliver.go`, `emitter.go`, `formatter.go`, `github_action.go`, `github_output.go`, `json.go`.

- [ ] **Step 3: Update imports in report test files**

In all `internal/report/*_test.go` files, replace:
```go
// OLD:
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
// or:
. "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
// NEW:
"github.com/vladopajic/go-test-coverage/v2/internal/report"
// or:
. "github.com/vladopajic/go-test-coverage/v2/internal/report"
```

Also update any coverage imports in test files:
```go
// OLD:
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
// NEW:
"github.com/vladopajic/go-test-coverage/v2/internal/coverage"
```

- [ ] **Step 4: Commit**

```bash
git add internal/report/
git commit -m "refactor: move report/ to internal/"
```

---

## Task 4: Extract config/ from testcoverage root

**Files:**
- Create: `internal/config/config.go` (from `pkg/testcoverage/config.go`)
- Create: `internal/config/config_test.go` (from `pkg/testcoverage/config_test.go`)

- [ ] **Step 1: Create `internal/config/config.go`**

Copy `pkg/testcoverage/config.go` to `internal/config/config.go`. Change:

```go
// OLD:
package testcoverage
import "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"

// NEW:
package config
import "github.com/vladopajic/go-test-coverage/v2/internal/report"
```

All types (`Config`, `Threshold`, `Override`, `Exclude`, `Diff`), functions (`ConfigFromFile`, `Validate`, `inRange`), and error variables stay the same.

- [ ] **Step 2: Create `internal/config/config_test.go`**

Copy `pkg/testcoverage/config_test.go` to `internal/config/config_test.go`. Change:

```go
// OLD:
package testcoverage_test
import (
    . "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
    "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

// NEW:
package config_test
import (
    . "github.com/vladopajic/go-test-coverage/v2/internal/config"
    "github.com/vladopajic/go-test-coverage/v2/internal/report"
)
```

Update relative path to example config:
```go
// OLD:
filename := "../../.testcoverage.example.yml"
// NEW:
filename := "../../.testcoverage.example.yml"  // internal/config/../../ = repo root — SAME depth!
```

The `ptr[T]` helper is also used in config_test.go (from `nonZeroConfig()`). Since `ptr` was defined in `helpers_test.go` (check package tests), we need to either:
- Inline the function in config_test.go, OR
- Define it locally

Add to `internal/config/config_test.go`:
```go
func ptr[T any](t T) *T { return &t }
```

- [ ] **Step 3: Commit**

```bash
git add internal/config/
git commit -m "refactor: extract config/ to internal/config/"
```

---

## Task 5: Create check/ from testcoverage root files

**Files:**
- Create: `internal/check/check.go` (from `pkg/testcoverage/check.go`)
- Create: `internal/check/analyze.go` (from `pkg/testcoverage/types.go`)
- Create: `internal/check/override.go` (from `pkg/testcoverage/utils.go`)
- Create: `internal/check/export_test.go` (from `pkg/testcoverage/export_test.go`)
- Create: `internal/check/check_test.go` (from `pkg/testcoverage/check_test.go`)
- Create: `internal/check/analyze_test.go` (from `pkg/testcoverage/types_test.go`)
- Create: `internal/check/helpers_test.go` (from `pkg/testcoverage/helpers_test.go`)

- [ ] **Step 1: Create `internal/check/check.go`**

Copy `pkg/testcoverage/check.go`. Change package and imports:

```go
// OLD:
package testcoverage
import (
    "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
    "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/logger"
    "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"
)

// NEW:
package check
import (
    "github.com/vladopajic/go-test-coverage/v2/internal/config"
    "github.com/vladopajic/go-test-coverage/v2/internal/coverage"
    "github.com/vladopajic/go-test-coverage/v2/internal/logger"
    "github.com/vladopajic/go-test-coverage/v2/internal/report"
)
```

All references to `Config` type now need `config.Config`:
- `func Check(wout io.Writer, cfg Config)` → `func Check(wout io.Writer, cfg config.Config)`
- `func GenerateCoverageStats(cfg Config)` → `func GenerateCoverageStats(cfg config.Config)`
- `func Analyze(cfg Config, ...)` stays because it moves to analyze.go, but also needs `config.Config`

All internal function calls that reference Config fields stay the same (e.g., `cfg.Profile`, `cfg.Threshold`).

- [ ] **Step 2: Create `internal/check/analyze.go`**

Copy `pkg/testcoverage/types.go`. Change package:

```go
// OLD:
package testcoverage
import "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"

// NEW:
package check
import (
    "github.com/vladopajic/go-test-coverage/v2/internal/config"
    "github.com/vladopajic/go-test-coverage/v2/internal/coverage"
)
```

Update `Analyze` signature and body to use `config.Config`, `config.Threshold`, `config.Override`:
```go
// OLD:
func Analyze(cfg Config, current, base []coverage.Stats) AnalyzeResult {
    thr := cfg.Threshold
    ...
}
// NEW:
func Analyze(cfg config.Config, current, base []coverage.Stats) AnalyzeResult {
    thr := cfg.Threshold
    ...
}
```

The `Threshold` field in `AnalyzeResult` references `Threshold` type. This type is now in `config` package:
```go
// OLD:
type AnalyzeResult struct {
    Threshold Threshold
    ...
}
// NEW:
type AnalyzeResult struct {
    Threshold config.Threshold
    ...
}
```

`detectOverrides` references `[]Override` → `[]config.Override`:
```go
// OLD:
func detectOverrides(overrides []Override) (bool, bool) {
// NEW:
func detectOverrides(overrides []config.Override) (bool, bool) {
```

- [ ] **Step 3: Create `internal/check/override.go`**

Copy `pkg/testcoverage/utils.go`. Change package and update Config reference:

```go
// OLD:
package testcoverage
func compileOverridePathRules(cfg Config) []regRule {
    if len(cfg.Override) == 0 {
// NEW:
package check
import "github.com/vladopajic/go-test-coverage/v2/internal/config"
func compileOverridePathRules(cfg config.Config) []regRule {
    if len(cfg.Override) == 0 {
```

- [ ] **Step 4: Create `internal/check/export_test.go`**

Copy `pkg/testcoverage/export_test.go`. Change package:

```go
// OLD:
package testcoverage
// NEW:
package check
```

Contents stay the same (exported aliases for unexported functions).

- [ ] **Step 5: Create `internal/check/helpers_test.go`**

Copy `pkg/testcoverage/helpers_test.go`. Change package and imports:

```go
// OLD:
package testcoverage_test
import (
    . "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
    "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
)

// NEW:
package check_test
import (
    . "github.com/vladopajic/go-test-coverage/v2/internal/check"
    "github.com/vladopajic/go-test-coverage/v2/internal/coverage"
)
```

- [ ] **Step 6: Create `internal/check/check_test.go`**

Copy `pkg/testcoverage/check_test.go`. Change package and imports:

```go
// OLD:
package testcoverage_test
import (
    . "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
    "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
    "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/logger"
    "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/path"
    "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/testdata"
)

// NEW:
package check_test
import (
    . "github.com/vladopajic/go-test-coverage/v2/internal/check"
    "github.com/vladopajic/go-test-coverage/v2/internal/config"
    "github.com/vladopajic/go-test-coverage/v2/internal/coverage"
    "github.com/vladopajic/go-test-coverage/v2/internal/logger"
    "path/filepath"
    "github.com/vladopajic/go-test-coverage/v2/internal/testdata"
)
```

All `Config{...}` → `config.Config{...}`, `Threshold{...}` → `config.Threshold{...}`, `Exclude{...}` → `config.Exclude{...}`, `Override{...}` → `config.Override{...}`, `Diff{...}` → `config.Diff{...}`.

Replace `path.NormalizeForOS(...)` → `filepath.FromSlash(...)`.

Update `sourceDir`:
```go
// OLD:
sourceDir = "../../"       // pkg/testcoverage/../../ = repo root
// NEW:
sourceDir = "../../"       // internal/check/../../ = repo root — SAME!
```

Update test assertions with old file paths:
```go
// OLD:
"pkg/testcoverage/check.go"
"pkg/testcoverage/coverage/cover.go"
// NEW:
"internal/check/check.go"
"internal/coverage/cover.go"
```

**Note:** These path assertions will only be correct after test profile fixtures are regenerated (Task 7).

- [ ] **Step 7: Create `internal/check/analyze_test.go`**

Copy `pkg/testcoverage/types_test.go`. Change package and imports:

```go
// OLD:
package testcoverage_test
import . "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"

// NEW:
package check_test
import (
    . "github.com/vladopajic/go-test-coverage/v2/internal/check"
    "github.com/vladopajic/go-test-coverage/v2/internal/config"
)
```

Since `Config` is dot-imported from check (which re-exports it? No — Config is in config package now), we need explicit `config.Config`:

`PackageForFile` is exported via export_test.go in check package, so it's available via dot-import.

- [ ] **Step 8: Commit**

```bash
git add internal/check/
git commit -m "refactor: create check/ and config/ packages in internal/"
```

---

## Task 6: Update cmd/ imports

**Files:**
- Modify: `cmd/go-test-coverage/main.go`
- Modify: `cmd/go-test-coverage/main_config.go`
- Modify: `cmd/go-test-coverage/main_config_test.go`

- [ ] **Step 1: Update `cmd/go-test-coverage/main.go`**

```go
// OLD:
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/logger"

// NEW:
"github.com/vladopajic/go-test-coverage/v2/internal/check"
"github.com/vladopajic/go-test-coverage/v2/internal/logger"
```

Update call: `testcoverage.Check(os.Stdout, cfg)` → `check.Check(os.Stdout, cfg)`.

- [ ] **Step 2: Update `cmd/go-test-coverage/main_config.go`**

```go
// OLD:
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/report"

// NEW:
"github.com/vladopajic/go-test-coverage/v2/internal/config"
"github.com/vladopajic/go-test-coverage/v2/internal/report"
```

Update all type references: `testcoverage.Config` → `config.Config`, `testcoverage.ConfigFromFile` → `config.ConfigFromFile`.

- [ ] **Step 3: Update `cmd/go-test-coverage/main_config_test.go`**

```go
// OLD:
"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"

// NEW:
"github.com/vladopajic/go-test-coverage/v2/internal/config"
```

Update all `testcoverage.Config` → `config.Config`, `testcoverage.Threshold` → `config.Threshold`.

- [ ] **Step 4: Commit**

```bash
git add cmd/
git commit -m "refactor: update cmd/ to use internal/ packages"
```

---

## Task 7: Move testdata and regenerate fixtures

**Files:**
- Move: `pkg/testcoverage/testdata/consts.go` → `internal/testdata/consts.go`
- Regenerate: all `.profile` and `breakdown_ok.testcoverage` files
- Keep as-is: `nok.profile` (update path prefix only), `breakdown_nok.testcoverage`

- [ ] **Step 1: Move testdata consts and fixture files**

```bash
cp pkg/testcoverage/testdata/consts.go internal/testdata/consts.go
cp pkg/testcoverage/testdata/nok.profile internal/testdata/nok.profile
cp pkg/testcoverage/testdata/breakdown_nok.testcoverage internal/testdata/breakdown_nok.testcoverage
```

- [ ] **Step 2: Update `nok.profile` path prefix**

The `nok.profile` references a non-existent file (intentionally). Just update the module-level path so it's consistent:
```
# No change needed — foo_check.go doesn't exist regardless of prefix
```

- [ ] **Step 3: Delete old `pkg/` directory**

```bash
rm -rf pkg/
```

- [ ] **Step 4: Verify compilation**

```bash
go build ./...
```

Fix any compilation errors that arise. Common issues:
- Missing imports
- Wrong package qualifiers
- Shadowed variable names after import removal

- [ ] **Step 5: Regenerate `ok.profile`**

```bash
go test -coverprofile=internal/testdata/ok.profile -covermode=atomic ./internal/...
```

- [ ] **Step 6: Regenerate `ok_full.profile`**

Create a synthetic full-coverage profile by copying `ok.profile` and setting all count values to 1:

```bash
head -1 internal/testdata/ok.profile > internal/testdata/ok_full.profile
tail -n +2 internal/testdata/ok.profile | awk '{$NF=1}1' >> internal/testdata/ok_full.profile
```

- [ ] **Step 7: Regenerate `invalid_length.profile` and `invalid_data.profile`**

For `invalid_length.profile`: take the first file's blocks from `ok.profile` but only include 2 blocks (instead of all):

```bash
head -1 internal/testdata/ok.profile > internal/testdata/invalid_length.profile
# Take first 2 data lines for the first file referenced in ok.profile
head -3 internal/testdata/ok.profile | tail -2 >> internal/testdata/invalid_length.profile
```

For `invalid_data.profile`: take all blocks for the first file from `ok.profile`, then append one block with obviously wrong coordinates:

```bash
# Copy ok.profile's first file blocks, then add an invalid line
first_file=$(head -2 internal/testdata/ok.profile | tail -1 | cut -d: -f1)
head -1 internal/testdata/ok.profile > internal/testdata/invalid_data.profile
grep "^${first_file}" internal/testdata/ok.profile >> internal/testdata/invalid_data.profile
echo "${first_file}:99.99,99.99 9 0" >> internal/testdata/invalid_data.profile
```

- [ ] **Step 8: Regenerate `breakdown_ok.testcoverage`**

Run the tool to generate a breakdown from the new profile:

```bash
go run ./cmd/go-test-coverage/ --profile internal/testdata/ok.profile --source-dir . --breakdown-file-name internal/testdata/breakdown_ok.testcoverage
```

Or compute it programmatically in a small Go script if the CLI doesn't work yet.

- [ ] **Step 9: Run tests**

```bash
go test ./...
```

Fix any test failures. Common issues:
- File path assertions referencing old `pkg/testcoverage/` paths
- `sourceDir` relative path depth changes
- `testdataDir` relative path changes
- Test helpers referencing wrong types

- [ ] **Step 10: Run linter**

```bash
golangci-lint run ./...
```

Fix any lint issues (unused imports, formatting, etc.).

- [ ] **Step 11: Commit**

```bash
git add -A
git commit -m "refactor: move testdata, regenerate fixtures, delete old pkg/"
```

---

## Task 8: Final verification and cleanup

- [ ] **Step 1: Verify no references to old paths remain**

```bash
grep -r "pkg/testcoverage" --include='*.go' .
```

Should return nothing.

- [ ] **Step 2: Verify the binary still works**

```bash
go build -o /dev/null ./cmd/go-test-coverage/
```

- [ ] **Step 3: Run full test suite**

```bash
go test -race ./...
```

- [ ] **Step 4: Run linter**

```bash
golangci-lint run ./...
```

- [ ] **Step 5: Final commit if needed**

```bash
git add -A
git commit -m "refactor: final cleanup after pkg/ to internal/ migration"
```
