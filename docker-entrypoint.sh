#!/bin/bash
set -e

# Start building the command
args=(/go-test-coverage)

# Only add arguments if they are specified (not empty/default)
[ -n "$INPUT_CONFIG" ] && args+=("--config=$INPUT_CONFIG")
[ -n "$INPUT_PROFILE" ] && args+=("--profile=$INPUT_PROFILE")
[ -n "$INPUT_SOURCE_DIR" ] && args+=("--source-dir=$INPUT_SOURCE_DIR")
[ "$INPUT_DEBUG" = "true" ] && args+=("--debug=true")

args+=("--github-action-output=true")

# For numeric thresholds, only add if explicitly set and not -1 (the "not set" indicator)
[ -n "$INPUT_THRESHOLD_FILE" ] && [ "$INPUT_THRESHOLD_FILE" != "-1" ] && args+=("--threshold-file=$INPUT_THRESHOLD_FILE")
[ -n "$INPUT_THRESHOLD_PACKAGE" ] && [ "$INPUT_THRESHOLD_PACKAGE" != "-1" ] && args+=("--threshold-package=$INPUT_THRESHOLD_PACKAGE")
[ -n "$INPUT_THRESHOLD_TOTAL" ] && [ "$INPUT_THRESHOLD_TOTAL" != "-1" ] && args+=("--threshold-total=$INPUT_THRESHOLD_TOTAL")

# Breakdown configs (only if specified)
[ -n "$INPUT_BREAKDOWN_FILE_NAME" ] && args+=("--breakdown-file-name=$INPUT_BREAKDOWN_FILE_NAME")
[ -n "$INPUT_DIFF_BASE_BREAKDOWN_FILE_NAME" ] && args+=("--diff-base-breakdown-file-name=$INPUT_DIFF_BASE_BREAKDOWN_FILE_NAME")

[ -n "$INPUT_OUTPUT_FORMAT" ] && args+=("--output-format=$INPUT_OUTPUT_FORMAT")
[ -n "$INPUT_OUTPUT_FILE_NAME" ] && args+=("--output-file-name=$INPUT_OUTPUT_FILE_NAME")

# Execute the command
exec "${args[@]}"
