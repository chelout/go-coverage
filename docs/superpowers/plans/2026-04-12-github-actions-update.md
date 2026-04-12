# GitHub Actions Update Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebrand from vladopajic/go-test-coverage to chelout/go-coverage, remove badge functionality, add multi-subcommand GitHub Action support, and add --github-action-output to the diff subcommand.

**Architecture:** The project is a Go CLI with four subcommands (check, report, diff, breakdown) wrapped by a Docker-based GitHub Action. The action uses a bash entrypoint to translate unified action inputs into per-subcommand CLI flags. Changes span the Go module path, CLI binary name, action definitions, CI workflows, and documentation.

**Tech Stack:** Go 1.26, Cobra CLI, Viper config, GitHub Actions (Docker-based), bash entrypoint, golangci-lint v2

---

## File Map

### Go module & binary rename
- Modify: `go.mod` (module path)
- Modify: `go.sum` (regenerated)
- Rename directory: `cmd/go-test-coverage/` → `cmd/go-coverage/`
- Modify: `cmd/go-coverage/main.go` (Version, Name constants)
- Modify: `cmd/go-coverage/root.go` (rootCmd.Use)
- Modify: All 41 `.go` files with import path updates (mechanical find-replace)

### Go code: --github-action-output for diff
- Modify: `cmd/go-coverage/diff.go` (add flag, viper binding, SetGithubActionOutput call)

### Action & entrypoint
- Modify: `action.yml` (new inputs, outputs, image reference)
- Modify: `docker-entrypoint.sh` (subcommand routing)
- Modify: `Dockerfile` (binary name)

### Removals
- Delete: `action/source/` (entire directory)
- Delete: `.github/workflows/action-source-test.yml`

### Workflows
- Modify: `.github/workflows/release.yml`
- Modify: `.github/workflows/action-docker-test.yml`
- Modify: `.github/workflows/action-test-steps.yml`
- Modify: `.github/workflows/test.yml`

### Config & docs
- Modify: `.github/.testcoverage-local.yml`
- Modify: `Taskfile.yml`
- Modify: `README.md`
- Modify: `docs/github_action.md`

---

## Task 1: Go Module Path & Binary Rename

All import paths change from `github.com/vladopajic/go-test-coverage/v2` to `github.com/chelout/go-coverage`. Binary renamed from `go-test-coverage` to `go-coverage`.

**Files:**
- Modify: `go.mod:1`
- Rename: `cmd/go-test-coverage/` → `cmd/go-coverage/`
- Modify: `cmd/go-coverage/main.go:10-12` (Version, Name)
- Modify: `cmd/go-coverage/root.go:21` (rootCmd.Use)
- Modify: All `.go` files with old import prefix (41 files)
- Modify: `Taskfile.yml` (all `./cmd/go-test-coverage/` references)

- [ ] **Step 1: Update go.mod module path**

Change line 1 of `go.mod`:
```
module github.com/vladopajic/go-test-coverage/v2
```
to:
```
module github.com/chelout/go-coverage
```

- [ ] **Step 2: Rename the cmd directory**

```bash
mv cmd/go-test-coverage cmd/go-coverage
```

- [ ] **Step 3: Update Version and Name in main.go**

In `cmd/go-coverage/main.go`, change:
```go
const (
	Version = "v2.18.4" // TOOL_VERSION: when changing version update version in other places
	Name    = "go-test-coverage"
)
```
to:
```go
const (
	Version = "v0.1.0" // TOOL_VERSION: when changing version update version in other places
	Name    = "go-coverage"
)
```

- [ ] **Step 4: Update rootCmd.Use in root.go**

In `cmd/go-coverage/root.go`, change:
```go
	Use:     "go-test-coverage",
```
to:
```go
	Use:     "go-coverage",
```

- [ ] **Step 5: Replace all import paths across the codebase**

Run a global find-replace across all `.go` files:
- From: `github.com/vladopajic/go-test-coverage/v2`
- To: `github.com/chelout/go-coverage`

This affects 41 files. The replacement is mechanical — the internal package structure (`internal/check`, `internal/config`, etc.) stays the same, only the module prefix changes.

Also update the test constant in `internal/coverage/cover_test.go`:
```go
prefix = "github.com/vladopajic/go-test-coverage/v2"
```
to:
```go
prefix = "github.com/chelout/go-coverage"
```

- [ ] **Step 6: Update Taskfile.yml**

Replace all occurrences of `./cmd/go-test-coverage/` with `./cmd/go-coverage/`. There are 7 occurrences:
- Line 24: `build` task
- Line 76: `coverage:check` task
- Line 82: `coverage:report` task
- Line 88: `coverage:report:markdown` task
- Line 94: `coverage:report:file` task
- Line 101: `coverage:breakdown` task
- Line 139, 148: `ci` and `ci:full` tasks
- Line 158: `diff:snapshot` task
- Line 165: `diff:compare` task

- [ ] **Step 7: Run go mod tidy to regenerate go.sum**

```bash
go mod tidy
```

- [ ] **Step 8: Verify the build works**

```bash
go build -o /dev/null ./cmd/go-coverage/
```

Expected: successful build, no errors.

- [ ] **Step 9: Run tests to verify nothing broke**

```bash
go test -short -count=1 ./...
```

Expected: all tests pass.

- [ ] **Step 10: Commit**

```bash
git add -A
git commit -m "refactor: rename module to github.com/chelout/go-coverage

Rename binary from go-test-coverage to go-coverage.
Update all import paths and Taskfile references.

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>"
```

---

## Task 2: Add --github-action-output to diff Subcommand

The diff subcommand needs to write `total-coverage` and `report` to GITHUB_OUTPUT, reusing the existing `report.SetGithubActionOutput()` function.

**Files:**
- Modify: `cmd/go-coverage/diff.go:25-134`
- Modify: `cmd/go-coverage/integration_test.go` (add test for diff + github-action-output)

- [ ] **Step 1: Write the integration test for diff with github-action-output**

Add to `cmd/go-coverage/integration_test.go`:
```go
//nolint:paralleltest // tests manipulate global state (viper, rootCmd)
func TestDiffSubcommand_GithubActionOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	outputFile := filepath.Join(t.TempDir(), "github_output")
	require.NoError(t, os.WriteFile(outputFile, nil, 0o644))
	t.Setenv("GITHUB_OUTPUT", outputFile)

	err := executeCmd(
		"diff",
		"--profile", testProfile,
		"--source-dir", testSourceDir,
		"--base", testBaseline,
		"--github-action-output",
	)
	assert.NoError(t, err)

	data, err := os.ReadFile(outputFile)
	require.NoError(t, err)
	content := string(data)
	assert.Contains(t, content, "total-coverage=")
	assert.Contains(t, content, "report=")
}
```

- [ ] **Step 2: Run the test to verify it fails**

```bash
go test -run TestDiffSubcommand_GithubActionOutput -count=1 ./cmd/go-coverage/
```

Expected: FAIL — `--github-action-output` flag is unknown for diff subcommand.

- [ ] **Step 3: Add flag and viper binding to diff.go**

In `cmd/go-coverage/diff.go`, add to `init()` function, after the existing flag definitions:
```go
	flags.BoolP("github-action-output", "o", false, "enable GitHub Action output")
```

In `runDiff()`, add the viper binding after the existing bindings:
```go
	viper.BindPFlag("github-action-output", flags.Lookup("github-action-output"))
```

- [ ] **Step 4: Add SetGithubActionOutput call in runDiff**

In `cmd/go-coverage/diff.go`, after the `report.Deliver(w, output, outputCfg)` line and before `w.Flush()`, add:

```go
	if viper.GetBool("github-action-output") {
		err := report.SetGithubActionOutput(
			rpt.TotalCoverage.CoveredPercentage(), output,
		)
		if err != nil {
			return false, fmt.Errorf("failed setting github action output: %w", err)
		}
	}
```

Note: The diff function currently doesn't return `(bool, error)` — it returns just `error`. So the pattern is different from check. The code should be:

```go
	if viper.GetBool("github-action-output") {
		if err := report.SetGithubActionOutput(
			rpt.TotalCoverage.CoveredPercentage(), output,
		); err != nil {
			return fmt.Errorf("failed setting github action output: %w", err)
		}
	}
```

Insert this after `os.Stdout.Write(buffer.Bytes())` (line 115) and before the threshold check (line 117).

Also add the `report` import if not already present (it is — line 16).

The full modified section of `runDiff` (after the format/deliver block) becomes:

```go
	buffer := &bytes.Buffer{}
	w := bufio.NewWriter(buffer)

	report.Deliver(w, output, outputCfg)

	w.Flush()
	os.Stdout.Write(buffer.Bytes())

	if viper.GetBool("github-action-output") {
		if err := report.SetGithubActionOutput(
			rpt.TotalCoverage.CoveredPercentage(), output,
		); err != nil {
			return fmt.Errorf("failed setting github action output: %w", err)
		}
	}

	if !meetsThreshold {
		return &CheckFailedError{}
	}

	return nil
```

- [ ] **Step 5: Run the test to verify it passes**

```bash
go test -run TestDiffSubcommand_GithubActionOutput -count=1 ./cmd/go-coverage/
```

Expected: PASS.

- [ ] **Step 6: Run full test suite**

```bash
go test -short -count=1 ./...
```

Expected: all tests pass.

- [ ] **Step 7: Commit**

```bash
git add cmd/go-coverage/diff.go cmd/go-coverage/integration_test.go
git commit -m "feat: add --github-action-output flag to diff subcommand

Writes total-coverage and report to GITHUB_OUTPUT, reusing
the same SetGithubActionOutput function used by check.

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>"
```

---

## Task 3: Remove Source Action and Badge Artifacts

Delete the source-based action, its test workflow, and all badge-related references.

**Files:**
- Delete: `action/source/action.yml`
- Delete: `action/source/` directory
- Delete: `.github/workflows/action-source-test.yml`
- Modify: `.github/.testcoverage-local.yml:7` (remove badgestorer override)

- [ ] **Step 1: Delete source action directory**

```bash
rm -rf action/
```

- [ ] **Step 2: Delete source action test workflow**

```bash
rm .github/workflows/action-source-test.yml
```

- [ ] **Step 3: Remove stale override in .testcoverage-local.yml**

Change `.github/.testcoverage-local.yml` from:
```yaml
profile: cover.profile
threshold:
  total: 75
override:
- path: badgestorer/github.go$  ## is integration test
  threshold: 43
- path: path/path.go$           ## requires windows to be tested
  threshold: 66
exclude:
  paths:
    - main\.go$
```
to:
```yaml
profile: cover.profile
threshold:
  total: 75
override:
- path: path/path.go$           ## requires windows to be tested
  threshold: 66
exclude:
  paths:
    - main\.go$
```

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "chore: remove source action, badge artifacts, stale overrides

Delete action/source/ directory, action-source-test.yml workflow,
and badgestorer override from local coverage config.

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>"
```

---

## Task 4: Update action.yml

Rewrite action.yml with `command` input, updated inputs/outputs, new Docker image reference, and removal of badge/version inputs.

**Files:**
- Modify: `action.yml` (complete rewrite)

- [ ] **Step 1: Rewrite action.yml**

Replace the entire contents of `action.yml` with:

```yaml
name: go-coverage
author: chelout
description: go-coverage checks test coverage against configurable thresholds and generates reports.
branding:
  icon: 'code'
  color: 'blue'

inputs:
  command:
    description: 'Subcommand to run: check, report, diff, breakdown.'
    required: false
    default: 'check'
    type: string

  # Common flags (all subcommands)
  config:
    description: Path to the configuration file (.testcoverage.yml).
    required: false
    default: ""
    type: string
  profile:
    description: Path to the coverage profile file. Overrides value from configuration.
    required: false
    default: ""
    type: string
  source-dir:
    description: Relative path to source files.
    required: false
    default: ""
    type: string
  debug:
    description: Prints additional debugging output.
    required: false
    default: false
    type: boolean

  # Threshold flags (check only)
  threshold-file:
    description: Minimum coverage percentage required for individual files [0-100]. Overrides config. Only used with check command.
    required: false
    default: -1
    type: number
  threshold-package:
    description: Minimum coverage percentage required for each package [0-100]. Overrides config. Only used with check command.
    required: false
    default: -1
    type: number
  threshold-total:
    description: Minimum overall project coverage percentage [0-100]. Overrides config. Only used with check command.
    required: false
    default: -1
    type: number

  # Breakdown and diff
  breakdown-file-name:
    description: >-
      Save coverage breakdown to this file. Used by check/report (--breakdown-file-name)
      and breakdown (--output) subcommands.
    required: false
    default: ""
    type: string
  diff-base-breakdown-file-name:
    description: >-
      Base branch breakdown file for coverage diff. Used by check/report
      (--diff-base-breakdown-file-name) and diff (--base) subcommands.
    required: false
    default: ""
    type: string

  # Output
  output-format:
    description: 'Output format: text, markdown, json, csv. Used by check, report, diff.'
    required: false
    default: ""
    type: string
  output-file-name:
    description: Save report to this file. Used by check, report, diff.
    required: false
    default: ""
    type: string

outputs:
  total-coverage:
    description: Integer value [0-100], overall project test coverage percentage. Available for check and diff commands.
  report:
    description: JSON-encoded string containing the coverage report. Available for check and diff commands.

runs:
  using: docker
  # TOOL_VERSION: when changing version update version in other places
  image: docker://ghcr.io/chelout/go-coverage:v0.1.0
  entrypoint: /docker-entrypoint.sh
  env:
    INPUT_COMMAND: ${{ inputs.command }}
    INPUT_CONFIG: ${{ inputs.config }}
    INPUT_PROFILE: ${{ inputs.profile }}
    INPUT_SOURCE_DIR: ${{ inputs.source-dir }}
    INPUT_DEBUG: ${{ inputs.debug }}
    INPUT_THRESHOLD_FILE: ${{ inputs.threshold-file }}
    INPUT_THRESHOLD_PACKAGE: ${{ inputs.threshold-package }}
    INPUT_THRESHOLD_TOTAL: ${{ inputs.threshold-total }}
    INPUT_BREAKDOWN_FILE_NAME: ${{ inputs.breakdown-file-name }}
    INPUT_DIFF_BASE_BREAKDOWN_FILE_NAME: ${{ inputs.diff-base-breakdown-file-name }}
    INPUT_OUTPUT_FORMAT: ${{ inputs.output-format }}
    INPUT_OUTPUT_FILE_NAME: ${{ inputs.output-file-name }}
```

- [ ] **Step 2: Commit**

```bash
git add action.yml
git commit -m "feat: rewrite action.yml with command input and chelout/go-coverage branding

Add command input (check/report/diff/breakdown), remove badge and
version inputs, update Docker image to ghcr.io/chelout/go-coverage.

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>"
```

---

## Task 5: Update docker-entrypoint.sh

Rewrite the entrypoint to route subcommands and translate action inputs to per-subcommand CLI flags.

**Files:**
- Modify: `docker-entrypoint.sh`

- [ ] **Step 1: Rewrite docker-entrypoint.sh**

Replace the entire contents of `docker-entrypoint.sh` with:

```bash
#!/bin/bash
set -e

command="${INPUT_COMMAND:-check}"
args=(/go-coverage "$command")

# Common flags (all subcommands)
[ -n "$INPUT_CONFIG" ] && args+=("--config=$INPUT_CONFIG")
[ -n "$INPUT_PROFILE" ] && args+=("--profile=$INPUT_PROFILE")
[ -n "$INPUT_SOURCE_DIR" ] && args+=("--source-dir=$INPUT_SOURCE_DIR")
[ "$INPUT_DEBUG" = "true" ] && args+=("--debug=true")

# github-action-output for check and diff
if [ "$command" = "check" ] || [ "$command" = "diff" ]; then
    args+=("--github-action-output=true")
fi

# Thresholds (check only)
if [ "$command" = "check" ]; then
    [ -n "$INPUT_THRESHOLD_FILE" ] && [ "$INPUT_THRESHOLD_FILE" != "-1" ] && \
        args+=("--threshold-file=$INPUT_THRESHOLD_FILE")
    [ -n "$INPUT_THRESHOLD_PACKAGE" ] && [ "$INPUT_THRESHOLD_PACKAGE" != "-1" ] && \
        args+=("--threshold-package=$INPUT_THRESHOLD_PACKAGE")
    [ -n "$INPUT_THRESHOLD_TOTAL" ] && [ "$INPUT_THRESHOLD_TOTAL" != "-1" ] && \
        args+=("--threshold-total=$INPUT_THRESHOLD_TOTAL")
fi

# Breakdown file: --breakdown-file-name (check/report) or --output (breakdown)
if [ -n "$INPUT_BREAKDOWN_FILE_NAME" ]; then
    if [ "$command" = "breakdown" ]; then
        args+=("--output=$INPUT_BREAKDOWN_FILE_NAME")
    else
        args+=("--breakdown-file-name=$INPUT_BREAKDOWN_FILE_NAME")
    fi
fi

# Diff base: --diff-base-breakdown-file-name (check/report) or --base (diff)
if [ -n "$INPUT_DIFF_BASE_BREAKDOWN_FILE_NAME" ]; then
    if [ "$command" = "diff" ]; then
        args+=("--base=$INPUT_DIFF_BASE_BREAKDOWN_FILE_NAME")
    else
        args+=("--diff-base-breakdown-file-name=$INPUT_DIFF_BASE_BREAKDOWN_FILE_NAME")
    fi
fi

# Output format and file (check, report, diff)
[ -n "$INPUT_OUTPUT_FORMAT" ] && args+=("--output-format=$INPUT_OUTPUT_FORMAT")
[ -n "$INPUT_OUTPUT_FILE_NAME" ] && args+=("--output-file-name=$INPUT_OUTPUT_FILE_NAME")

exec "${args[@]}"
```

- [ ] **Step 2: Commit**

```bash
git add docker-entrypoint.sh
git commit -m "feat: rewrite entrypoint with subcommand routing

Routes INPUT_COMMAND to the correct CLI subcommand. Translates
unified action inputs to per-subcommand CLI flags (e.g.
breakdown-file-name -> --output for breakdown subcommand).

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>"
```

---

## Task 6: Update Dockerfile

Update the binary name from `go-test-coverage` to `go-coverage`.

**Files:**
- Modify: `Dockerfile:14,24`

- [ ] **Step 1: Update binary name in Dockerfile**

In `Dockerfile`, change line 14:
```dockerfile
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o go-test-coverage ./cmd/go-test-coverage
```
to:
```dockerfile
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o go-coverage ./cmd/go-coverage
```

And change line 24:
```dockerfile
COPY --from=builder /workspace/go-test-coverage .
```
to:
```dockerfile
COPY --from=builder /workspace/go-coverage .
```

- [ ] **Step 2: Commit**

```bash
git add Dockerfile
git commit -m "chore: rename binary to go-coverage in Dockerfile

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>"
```

---

## Task 7: Update CI Workflows

Update release, docker test, test steps, and test workflows.

**Files:**
- Modify: `.github/workflows/release.yml`
- Modify: `.github/workflows/action-docker-test.yml`
- Modify: `.github/workflows/action-test-steps.yml`
- Modify: `.github/workflows/test.yml`

- [ ] **Step 1: Rewrite release.yml**

Replace the entire contents of `.github/workflows/release.yml` with:

```yaml
name: release
on:
  push:
    tags:
      - "v[0-9]+\\.[0-9]+\\.[0-9]+"
jobs:
  release:
    permissions:
      contents: write
      packages: write
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6

      - uses: actions/setup-go@v6
        with:
          go-version-file: go.mod

      - name: set RELEASE_VERSION env
        run: echo "RELEASE_VERSION=${GITHUB_REF:10}" >> $GITHUB_ENV

      - name: set MAJOR_VERSION env
        run: |
          MAJOR_VERSION="${RELEASE_VERSION:0:2}"
          echo "MAJOR_VERSION=$MAJOR_VERSION" >> $GITHUB_ENV

      - name: echo env var
        run: |
          echo "Release version: ${{ env.RELEASE_VERSION }}"
          echo "Major version: ${{ env.MAJOR_VERSION }}"

      - name: ensure image version is set to release version
        run: |
          image=$(yq '.runs.image' action.yml)
          echo "Image version: $image"
          [[ "$image" == *"${{ env.RELEASE_VERSION }}" ]]

      - name: login to GitHub container registry
        uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.repository_owner }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: build and push
        uses: docker/build-push-action@v7
        with:
          push: true
          build-args: |
            VERSION=${{ env.RELEASE_VERSION }}
          provenance: false
          sbom: false
          tags: |
            ghcr.io/chelout/go-coverage:${{ env.RELEASE_VERSION }}
            ghcr.io/chelout/go-coverage:${{ env.MAJOR_VERSION }}
            ghcr.io/chelout/go-coverage:latest
```

Key changes: removed `actions/publish-action` step, updated image references to `chelout/go-coverage`.

- [ ] **Step 2: Update action-docker-test.yml**

Replace the entire contents of `.github/workflows/action-docker-test.yml` with:

```yaml
name: action-test (docker version)
on:
  push:
  pull_request:
jobs:
  build-dev-image:
    name: build dev image
    if: github.event_name == 'push' || github.event.pull_request.head.repo.full_name != github.repository
    permissions:
      packages: write
      contents: read
    runs-on: ubuntu-latest
    steps:
      - name: checkout
        uses: actions/checkout@v6

      - name: login to GitHub container registry
        uses: docker/login-action@v4
        with:
          registry: ghcr.io
          username: ${{ github.repository_owner }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: build and push
        uses: docker/build-push-action@v7
        with:
          push: true
          build-args: |
            VERSION=dev
          provenance: false
          sbom: false
          tags: |
            ghcr.io/chelout/go-coverage:dev

      - uses: actions/delete-package-versions@v5
        with:
          owner: chelout
          package-name: go-coverage
          package-type: container
          min-versions-to-keep: 5
          delete-only-untagged-versions: true

  test:
    name: docker test steps
    needs: build-dev-image
    uses: ./.github/workflows/action-test-steps.yml
```

Key changes: removed `version` input from `test` job, updated image/owner to `chelout/go-coverage`.

- [ ] **Step 3: Rewrite action-test-steps.yml**

Replace the entire contents of `.github/workflows/action-test-steps.yml` with:

```yaml
name: action-test (steps)
on:
  workflow_call:

jobs:
  test:
    name: test
    runs-on: ubuntu-latest
    steps:
      - name: checkout
        uses: actions/checkout@v6

      - name: setup go
        uses: actions/setup-go@v6
        with:
          go-version-file: go.mod

      - name: generate test coverage
        run: go test ./... -coverprofile=./cover.out -covermode=atomic

      - name: set action to docker image
        run: |
          yq e -i '.runs.image = "docker://ghcr.io/chelout/go-coverage:dev"' action.yml
          image=$(yq '.runs.image' action.yml)
          echo "Image: $image"

      ## Test 1: check with threshold 0 (pass)

      - name: "test: check with threshold 0 (config)"
        uses: ./
        id: test-1
        with:
          config: ./.github/workflows/testdata/zero.yml

      - name: "check: test output values"
        if: |
          steps.test-1.outputs.total-coverage == '' ||
          steps.test-1.outputs.report == ''
        run: echo "Previous step should have output values" && exit 1

      ## Test 2: check with threshold 100 (fail)

      - name: "test: check with threshold 100 (config)"
        uses: ./
        id: test-2
        continue-on-error: true
        with:
          config: ./.github/workflows/testdata/total100.yml

      - name: "check: test should have failed"
        if: steps.test-2.outcome != 'failure'
        run: echo "Previous step should have failed" && exit 1

      - name: "check: test output values"
        if: steps.test-2.outputs.total-coverage == ''
        run: echo "Previous step should have output values" && exit 1

      ## Test 3: check with threshold 0 (inputs)

      - name: "test: check with threshold 0 (inputs)"
        uses: ./
        id: test-3
        with:
          profile: cover.out
          threshold-file: 0
          threshold-package: 0
          threshold-total: 0

      ## Test 4: check with threshold 100 (inputs, fail)

      - name: "test: check with threshold 100 (inputs)"
        uses: ./
        id: test-4
        continue-on-error: true
        with:
          profile: cover.out
          threshold-file: 0
          threshold-package: 0
          threshold-total: 100

      - name: "check: test should have failed"
        if: steps.test-4.outcome != 'failure'
        run: echo "Previous step should have failed" && exit 1

      ## Test 5: config override with inputs

      - name: "test: override config"
        uses: ./
        id: test-5
        with:
          config: ./.github/workflows/testdata/total100.yml
          threshold-file: 0
          threshold-package: 0
          threshold-total: 0

      ## Test 6: debug with missing profile

      - name: "test: debug output"
        uses: ./
        id: test-6
        continue-on-error: true
        with:
          profile: nonexistent-profile.out
          debug: true
          threshold-file: 0
          threshold-package: 0
          threshold-total: 100

      - name: "check: test should have failed"
        if: steps.test-6.outcome != 'failure'
        run: echo "Previous step should have failed" && exit 1

      ## Test 7: threshold-file failure

      - name: "test: threshold-file failure (inputs)"
        uses: ./
        id: test-7
        continue-on-error: true
        with:
          profile: cover.out
          threshold-file: 100
          threshold-package: 0
          threshold-total: 0

      - name: "check: test should have failed"
        if: steps.test-7.outcome != 'failure'
        run: echo "Previous step should have failed" && exit 1

      ## Test 8: threshold-package failure

      - name: "test: threshold-package failure (inputs)"
        uses: ./
        id: test-8
        continue-on-error: true
        with:
          profile: cover.out
          threshold-file: 0
          threshold-package: 100
          threshold-total: 0

      - name: "check: test should have failed"
        if: steps.test-8.outcome != 'failure'
        run: echo "Previous step should have failed" && exit 1

      ## Test 9: breakdown command

      - name: "test: breakdown command"
        uses: ./
        id: test-9
        with:
          command: breakdown
          profile: cover.out
          breakdown-file-name: coverage.breakdown

      - name: "check: breakdown file was created"
        run: test -f coverage.breakdown || (echo "Breakdown file was not created" && exit 1)

      ## Test 10: diff command with breakdown

      - name: "test: diff command"
        uses: ./
        id: test-10
        with:
          command: diff
          profile: cover.out
          diff-base-breakdown-file-name: coverage.breakdown

      - name: "check: diff output values"
        if: |
          steps.test-10.outputs.total-coverage == '' ||
          steps.test-10.outputs.report == ''
        run: echo "Diff should have output values" && exit 1

      ## Test 11: report command

      - name: "test: report command"
        uses: ./
        id: test-11
        with:
          command: report
          profile: cover.out

      ## Test 12: missing profile without debug

      - name: "test: missing profile without debug"
        uses: ./
        id: test-12
        continue-on-error: true
        with:
          profile: nonexistent-profile.out
          threshold-file: 0
          threshold-package: 0
          threshold-total: 0

      - name: "check: test should have failed"
        if: steps.test-12.outcome != 'failure'
        run: echo "Previous step should have failed" && exit 1
```

Key changes: removed `variant`/`version` inputs (always docker now), removed badge tests, removed source action setup, added tests for breakdown (test 9), diff (test 10), and report (test 11) subcommands. Diff test verifies GITHUB_OUTPUT values.

- [ ] **Step 4: Update test.yml**

Replace the entire contents of `.github/workflows/test.yml` with:

```yaml
name: test
on:
  push:
  pull_request:
permissions:
  contents: write
  pull-requests: write
jobs:
  test:
    if: github.event_name == 'push' || github.event.pull_request.head.repo.full_name != github.repository
    runs-on: ${{ matrix.os }}
    strategy:
      matrix:
        os: [ubuntu-latest, macos-latest, windows-latest]

    steps:
      - name: checkout
        uses: actions/checkout@v6
      - name: setup go
        uses: actions/setup-go@v6
        with:
          go-version-file: go.mod

      - name: test
        run: go test -race -count=1 -failfast -shuffle=on -coverprofile=${{ matrix.os }}-profile -covermode=atomic -coverpkg=./... ./...

      - name: upload cover profile artifact
        uses: actions/upload-artifact@v7
        with:
          name: ${{ matrix.os }}-profile
          path: ${{ matrix.os }}-profile
          if-no-files-found: error

  check-coverage:
    runs-on: ubuntu-latest
    needs: test

    steps:
      - name: checkout
        uses: actions/checkout@v6

      - name: download ubuntu-latest-profile
        uses: actions/download-artifact@v8
        with:
          name: ubuntu-latest-profile
      - name: download macos-latest-profile
        uses: actions/download-artifact@v8
        with:
          name: macos-latest-profile
      - name: download windows-latest-profile
        uses: actions/download-artifact@v8
        with:
          name: windows-latest-profile

      - name: download artifact (main.breakdown)
        id: download-main-breakdown
        uses: dawidd6/action-download-artifact@v20
        with:
          branch: main
          workflow_conclusion: success
          name: main.breakdown
          if_no_artifact_found: fail

      - name: check test coverage
        id: coverage
        uses: ./
        continue-on-error: true
        with:
          config: ./.github/.testcoverage.yml
          profile: ubuntu-latest-profile,macos-latest-profile,windows-latest-profile
          breakdown-file-name: ${{ github.ref_name == 'main' && 'main.breakdown' || '' }}
          diff-base-breakdown-file-name: ${{ steps.download-main-breakdown.outputs.found_artifact == 'true' && 'main.breakdown' || '' }}

      - name: upload artifact (main.breakdown)
        uses: actions/upload-artifact@v7
        if: github.ref_name == 'main'
        with:
          name: main.breakdown
          path: main.breakdown
          if-no-files-found: error

      - name: find pull request ID
        run: |
          if [ "${{ github.event_name }}" == "pull_request" ]; then
            echo "pull_request_id=${{ github.event.pull_request.number }}" >> $GITHUB_ENV
          else
            PR_DATA=$(curl -s -H "Authorization: token ${{ secrets.GITHUB_TOKEN }}" \
              "https://api.github.com/repos/${{ github.repository }}/pulls?head=${{ github.repository_owner }}:${{ github.ref_name }}&state=open")
            PR_ID=$(echo "$PR_DATA" | jq -r '.[0].number')
            if [ "$PR_ID" != "null" ]; then
              echo "pull_request_id=$PR_ID" >> $GITHUB_ENV
            else
              echo "No open pull request found for this branch."
            fi
          fi
      - name: post coverage report
        if: env.pull_request_id
        uses: thollander/actions-comment-pull-request@v3
        with:
          github-token: ${{ secrets.GITHUB_TOKEN }}
          comment-tag: coverage-report
          pr-number: ${{ env.pull_request_id }}
          message: |
            go-coverage report:
            ```
            ${{ fromJSON(steps.coverage.outputs.report) }}```

      - name: "finally check coverage"
        if: steps.coverage.outcome == 'failure'
        shell: bash
        run: echo "coverage check failed" && exit 1
```

Key changes: removed `git-branch`, `git-token`, `GITHUB_TOKEN` env from test job, switched from `vladopajic/go-test-coverage@v2` to `./` (local action), updated PR comment text.

- [ ] **Step 5: Commit**

```bash
git add .github/workflows/release.yml .github/workflows/action-docker-test.yml \
       .github/workflows/action-test-steps.yml .github/workflows/test.yml
git commit -m "chore: update CI workflows for chelout/go-coverage

Update Docker image references, remove badge/source-action tests,
add breakdown/diff/report subcommand tests, switch test.yml to
use local action instead of published vladopajic version.

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>"
```

---

## Task 8: Update Documentation

Update README.md, docs/github_action.md, and CLAUDE.md with new branding and examples.

**Files:**
- Modify: `README.md`
- Modify: `docs/github_action.md`
- Modify: `CLAUDE.md`

- [ ] **Step 1: Update README.md**

Apply the following changes to `README.md`:

1. Replace badge URLs — change `vladopajic/go-test-coverage` to `chelout/go-coverage` in all badge image/link URLs (lines 3-9). Remove the coverage badge that references the `badges` branch (line 7).

2. Replace all occurrences of `go-test-coverage` with `go-coverage` in text and code blocks.

3. Replace `vladopajic/go-test-coverage@v2` with `chelout/go-coverage@v1` in action usage examples.

4. Replace module path `github.com/vladopajic/go-test-coverage/v2` with `github.com/chelout/go-coverage` in install commands.

5. Update the GitHub workflow example (lines 152-166) to include the `command` input and use the new action reference:
```yml
name: Go test coverage check
runs-on: ubuntu-latest
steps:
  - uses: actions/checkout@v4
  - uses: actions/setup-go@v5

  - name: generate test coverage
    run: go test ./... -coverprofile=./cover.out -covermode=atomic -coverpkg=./...

  - name: check test coverage
    uses: chelout/go-coverage@v1
    with:
      config: ./.testcoverage.yml
```

6. Update CLI reference section — rootCmd is now `go-coverage`.

7. Update Taskfile example to use `./cmd/go-coverage/`.

- [ ] **Step 2: Rewrite docs/github_action.md**

Replace the entire contents of `docs/github_action.md` with:

```markdown
# go-coverage GitHub Action

The `go-coverage` GitHub Action provides the following capabilities:
- Enforce success of GitHub workflows only when a specified coverage threshold is met.
- Generate coverage reports in multiple formats (text, markdown, json, csv).
- Post a detailed coverage report as a comment on pull requests, including:
  - current test coverage
  - uncovered lines (reported when any threshold is not satisfied)
  - the difference compared to the base branch
- Generate coverage breakdown files for later diff comparison.

## Action Inputs and Outputs

Action inputs and outputs are documented in [action.yml](/action.yml) file.

## Subcommands

The action supports all CLI subcommands via the `command` input:

| Command | Purpose | Exit Code |
|---------|---------|-----------|
| `check` (default) | Check coverage against thresholds | 0 = pass, 1 = thresholds not met, 2 = error |
| `report` | Generate coverage report | Always 0 (informational) |
| `diff` | Compare coverage against a baseline | 0 = pass, 1 = threshold not met |
| `breakdown` | Save coverage snapshot for later diff | Always 0 |

## Basic Usage

Using a config file (preferred — same config works locally):

```yml
- name: check test coverage
  uses: chelout/go-coverage@v1
  with:
    config: ./.testcoverage.yml
```

Using action inputs directly:

```yml
- name: check test coverage
  uses: chelout/go-coverage@v1
  with:
    profile: cover.out
    threshold-file: 80
    threshold-package: 80
    threshold-total: 95
```

Note: When using a config file alongside action inputs, the inputs override the corresponding config values.

## Generate Report

```yml
- name: generate coverage report
  uses: chelout/go-coverage@v1
  with:
    command: report
    profile: cover.out
    output-format: markdown
```

## Coverage Breakdown and Diff

Save a coverage snapshot (typically on main branch):

```yml
- name: save coverage breakdown
  uses: chelout/go-coverage@v1
  with:
    command: breakdown
    profile: cover.out
    breakdown-file-name: main.breakdown

- name: upload breakdown artifact
  uses: actions/upload-artifact@v4
  with:
    name: main.breakdown
    path: main.breakdown
```

Compare against baseline (on feature branches):

```yml
- name: download baseline breakdown
  id: download-main-breakdown
  uses: dawidd6/action-download-artifact@v6
  with:
    branch: main
    workflow_conclusion: success
    name: main.breakdown
    if_no_artifact_found: warn

- name: diff coverage
  uses: chelout/go-coverage@v1
  with:
    command: diff
    profile: cover.out
    diff-base-breakdown-file-name: ${{ steps.download-main-breakdown.outputs.found_artifact == 'true' && 'main.breakdown' || '' }}
```

## Report Coverage Difference (check command)

The `check` command can also compute diff when a base breakdown is provided:

```yml
- name: download artifact (main.breakdown)
  id: download-main-breakdown
  uses: dawidd6/action-download-artifact@v6
  with:
    branch: main
    workflow_conclusion: success
    name: main.breakdown
    if_no_artifact_found: warn

- name: check test coverage
  uses: chelout/go-coverage@v1
  with:
    config: ./.github/.testcoverage.yml
    profile: ubuntu-latest-profile,macos-latest-profile,windows-latest-profile
    breakdown-file-name: ${{ github.ref_name == 'main' && 'main.breakdown' || '' }}
    diff-base-breakdown-file-name: ${{ steps.download-main-breakdown.outputs.found_artifact == 'true' && 'main.breakdown' || '' }}

- name: upload artifact (main.breakdown)
  uses: actions/upload-artifact@v4
  if: github.ref_name == 'main'
  with:
    name: main.breakdown
    path: main.breakdown
    if-no-files-found: error
```

## Source Directory

Some projects (e.g., monorepos) may require specifying the path to source files:

```yml
- name: check test coverage
  uses: chelout/go-coverage@v1
  with:
    config: ./.testcoverage.yml
    source-dir: ./some_project
```

## Liberal Coverage Check

Use `continue-on-error: true` to report coverage without failing the workflow:

```yml
- name: check test coverage
  id: coverage
  uses: chelout/go-coverage@v1
  continue-on-error: true
  with:
    profile: cover.out
    threshold-file: 80
```

## Post Coverage Report to PR

```yml
- name: check test coverage
  id: coverage
  uses: chelout/go-coverage@v1
  continue-on-error: true
  with:
    config: ./.github/.testcoverage.yml

- name: find pull request ID
  run: |
      PR_DATA=$(curl -s -H "Authorization: token ${{ secrets.GITHUB_TOKEN }}" \
        "https://api.github.com/repos/${{ github.repository }}/pulls?head=${{ github.repository_owner }}:${{ github.ref_name }}&state=open")
      PR_ID=$(echo "$PR_DATA" | jq -r '.[0].number')

      if [ "$PR_ID" != "null" ]; then
        echo "pull_request_id=$PR_ID" >> $GITHUB_ENV
      else
        echo "No open pull request found for this branch."
      fi
- name: post coverage report
  if: env.pull_request_id
  uses: thollander/actions-comment-pull-request@v3
  with:
    github-token: ${{ secrets.GITHUB_TOKEN }}
    comment-tag: coverage-report
    pr-number: ${{ env.pull_request_id }}
    message: |
      go-coverage report:
      ```
      ${{ fromJSON(steps.coverage.outputs.report) }}```

- name: "finally check coverage"
  if: steps.coverage.outcome == 'failure'
  shell: bash
  run: echo "coverage check failed" && exit 1
```
```

- [ ] **Step 3: Update CLAUDE.md**

In `CLAUDE.md`, apply these changes:

1. Replace `go-test-coverage` with `go-coverage` in all occurrences (project description, module path, commands).
2. Replace `github.com/vladopajic/go-test-coverage/v2` with `github.com/chelout/go-coverage`.
3. Update `cmd/go-test-coverage` references to `cmd/go-coverage`.
4. Update the module line in Project Overview.

- [ ] **Step 4: Commit**

```bash
git add README.md docs/github_action.md CLAUDE.md
git commit -m "docs: update all documentation for chelout/go-coverage

Rebrand from vladopajic/go-test-coverage to chelout/go-coverage.
Add command input docs, remove badge and source action sections.

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>"
```

---

## Task 9: Final Verification

Run the full local CI pipeline to ensure everything works.

**Files:** None (verification only)

- [ ] **Step 1: Run go mod tidy**

```bash
go mod tidy
```

Expected: no changes (already done in Task 1).

- [ ] **Step 2: Build the binary**

```bash
go build -o /dev/null ./cmd/go-coverage/
```

Expected: successful build.

- [ ] **Step 3: Run full test suite**

```bash
go test -race -count=1 -failfast -shuffle=on ./...
```

Expected: all tests pass.

- [ ] **Step 4: Run linter**

```bash
golangci-lint run ./...
```

Expected: no lint errors.

- [ ] **Step 5: Verify Dockerfile builds locally**

```bash
docker build -t go-coverage:local .
```

Expected: successful build.

- [ ] **Step 6: Smoke-test the Docker image**

```bash
docker run --rm go-coverage:local go-coverage --version
```

Expected: prints version `v0.1.0`.

- [ ] **Step 7: Commit any fixups if needed**

If any step above required fixes, commit them:
```bash
git add -A
git commit -m "fix: address issues found during final verification

Co-Authored-By: Claude Opus 4.6 <noreply@anthropic.com>"
```
