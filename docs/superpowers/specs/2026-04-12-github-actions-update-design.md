# GitHub Actions Update Design

**Date:** 2026-04-12
**Status:** Approved
**Scope:** Rebrand to `chelout/go-coverage`, update GitHub Actions, remove badge functionality, support all CLI subcommands

---

## Context

The project is a fork of `vladopajic/go-test-coverage` being published as a new GitHub Action under `chelout/go-coverage`. The CLI has evolved (badge functionality removed, subcommands added), but the GitHub Actions definitions, workflows, and documentation still reference stale inputs/outputs and the old owner.

## Decisions

- **Single action with `command` input** (not separate actions per subcommand) — mirrors CLI structure, one Docker image, simpler maintenance.
- **Default command: `check`** — primary use case is threshold enforcement; silent non-enforcement is worse than a surprising failure.
- **Docker-based action only** — source-based action removed.
- **Module path: `github.com/chelout/go-coverage`** — starting fresh at v1.
- **Binary name: `go-coverage`** — matches repo name.

---

## 1. Renaming and Module Path

| What | From | To |
|---|---|---|
| Go module | `github.com/vladopajic/go-test-coverage/v2` | `github.com/chelout/go-coverage` |
| Binary | `go-test-coverage` | `go-coverage` |
| CLI directory | `cmd/go-test-coverage/` | `cmd/go-coverage/` |
| Docker image | `ghcr.io/vladopajic/go-test-coverage` | `ghcr.io/chelout/go-coverage` |
| Action reference | `vladopajic/go-test-coverage@v2` | `chelout/go-coverage@v1` |
| rootCmd Use | `go-test-coverage` | `go-coverage` |

All `.go` file imports updated. `go.mod` updated.

## 2. Removals

| What | Reason |
|---|---|
| `action/source/` (entire directory) | Only docker action retained |
| `.github/workflows/action-source-test.yml` | Tests for removed source action |
| Badge inputs: `badge-file-name`, `git-branch`, `git-token` | Badge functionality removed from CLI |
| Badge outputs: `badge-text`, `badge-color` | Badge functionality removed from CLI |
| Input `version` from action.yml | Was for source action compatibility |
| Badge section in `docs/github_action.md` | Stale |
| Override `badgestorer/github.go$` in `.testcoverage-local.yml` | File does not exist |
| Badge tests (test 9) in `action-test-steps.yml` | Stale |
| `badge-text`/`badge-color` output checks in tests 1, 2 | Stale |
| Source action section in `docs/github_action.md` | Source action removed |

## 3. action.yml

### Inputs

| Input | Default | Applicable Subcommands | Description |
|---|---|---|---|
| `command` | `check` | — | Subcommand: check, report, diff, breakdown |
| `config` | `""` | all | Path to .testcoverage.yml |
| `profile` | `""` | all | Path to coverage profile |
| `source-dir` | `""` | all | Relative path to source files |
| `debug` | `false` | all | Enable debug output |
| `threshold-file` | `-1` | check | File coverage threshold [0-100] |
| `threshold-package` | `-1` | check | Package coverage threshold [0-100] |
| `threshold-total` | `-1` | check | Total coverage threshold [0-100] |
| `breakdown-file-name` | `""` | check, report, breakdown | Save coverage breakdown to file (maps to `--output` for breakdown) |
| `diff-base-breakdown-file-name` | `""` | check, report, diff | Base branch breakdown file for diff (maps to `--base` for diff) |
| `output-format` | `""` | check, report, diff | Output format: text, markdown, json, csv |
| `output-file-name` | `""` | check, report, diff | Save report to file |

### Outputs

| Output | Applicable Subcommands | Description |
|---|---|---|
| `total-coverage` | check, diff | Integer [0-100], overall coverage percentage |
| `report` | check, diff | JSON-encoded coverage report string |

### Docker Configuration

```yaml
runs:
  using: docker
  image: docker://ghcr.io/chelout/go-coverage:<version>
  entrypoint: /docker-entrypoint.sh
```

## 4. docker-entrypoint.sh

Routes to the correct subcommand with conditional flag passing.

**Important:** Different subcommands use different CLI flag names for equivalent concepts. The entrypoint translates unified action inputs into the correct CLI flags per subcommand:

| Action input | check/report CLI flag | diff CLI flag | breakdown CLI flag |
|---|---|---|---|
| `breakdown-file-name` | `--breakdown-file-name` | — | `--output` |
| `diff-base-breakdown-file-name` | `--diff-base-breakdown-file-name` | `--base` | — |
| `output-format` | `--output-format` | `--output-format` | — |
| `output-file-name` | `--output-file-name` | `--output-file-name` | — |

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

# Breakdown file: translates to --breakdown-file-name (check/report) or --output (breakdown)
if [ -n "$INPUT_BREAKDOWN_FILE_NAME" ]; then
    if [ "$command" = "breakdown" ]; then
        args+=("--output=$INPUT_BREAKDOWN_FILE_NAME")
    else
        args+=("--breakdown-file-name=$INPUT_BREAKDOWN_FILE_NAME")
    fi
fi

# Diff base: translates to --diff-base-breakdown-file-name (check/report) or --base (diff)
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

Key design choices:
- `--github-action-output=true` enabled only for `check` and `diff` — these write to `GITHUB_OUTPUT`.
- Action input names are unified; the entrypoint translates to per-subcommand CLI flags.

## 5. Go Code Change: --github-action-output for diff

Add the `--github-action-output` flag to the `diff` subcommand. After computing the diff, write `total-coverage` and `report` to `GITHUB_OUTPUT`, reusing the same `report.SetGithubActionOutput()` function used by `check`.

This requires:
- Adding the flag definition in `cmd/go-coverage/diff.go` (or equivalent)
- Binding it via viper
- Calling `report.SetGithubActionOutput()` after diff execution

## 6. Workflow Updates

### release.yml

- Docker registry: `ghcr.io/chelout/go-coverage`
- Tags: `<release-version>`, `v1` (major), `latest`
- Remove `actions/publish-action` step (major version tag managed via `git tag -f v1`)
- Owner references: `chelout`

### action-docker-test.yml

- Dev image: `ghcr.io/chelout/go-coverage:dev`
- Package owner: `chelout`
- Delete-package-versions: owner `chelout`, package `go-coverage`

### action-test-steps.yml

- Remove `version` input
- Remove badge-related tests (test 9, badge output checks in tests 1 and 2)
- Add tests for subcommands:
  - `report`: run with `command: report`, verify exit 0
  - `breakdown`: run with `command: breakdown`, verify file created
  - `diff`: create breakdown first, then run diff against it, verify outputs

### test.yml

- Remove `git-branch`, `git-token` inputs from coverage step
- Replace `vladopajic/go-test-coverage@v2` with `./` (local action)
- Update all owner/repo references

### lint.yml, pr.yml

- No structural changes (update references if any exist)

### dependabot.yml

- No changes needed

## 7. Documentation Updates

### README.md

- Badge URLs: `chelout/go-coverage`
- Action usage examples: `chelout/go-coverage@v1`
- CLI command: `go-coverage`
- Module path in install commands: `github.com/chelout/go-coverage`
- Remove stale coverage badge from `badges` branch (or update URL)

### docs/github_action.md

- Remove badge generation section
- Remove source-based action section
- Add `command` input documentation with examples for all subcommands
- Update all `uses:` references to `chelout/go-coverage@v1`
- Update PR comment example

### .testcoverage.example.yml

- No changes (configuration format is the same)

### .github/.testcoverage-local.yml

- Remove `badgestorer/github.go$` override (file does not exist)
