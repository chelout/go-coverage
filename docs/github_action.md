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
