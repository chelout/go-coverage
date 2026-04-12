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
