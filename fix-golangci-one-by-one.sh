#!/usr/bin/env bash

set -euo pipefail

if ! command -v golangci-lint >/dev/null 2>&1; then
  printf 'Error: golangci-lint not found in PATH.\n' >&2
  exit 1
fi

auto_fix="${AUTO_FIX:-0}"
lint_output="$(mktemp)"
trap 'rm -f "$lint_output"' EXIT

printf 'Running initial project scan...\n'
if golangci-lint run ./... 2>&1 | tee "$lint_output"; then
  printf '\nNo lint issues found.\n'
  exit 0
fi

mapfile -t failing_files < <(
  sed -nE 's#^([^:]+\.go):[0-9]+:[0-9]+:.*#\1#p' "$lint_output" | sort -u
)

if [[ ${#failing_files[@]} -eq 0 ]]; then
  printf '\nLint failed, but no Go files were detected in output.\n' >&2
  printf 'Check golangci-lint output format and retry.\n' >&2
  exit 1
fi

printf '\nFound %d file(s) with lint issues.\n' "${#failing_files[@]}"

for file in "${failing_files[@]}"; do
  printf '\n%s\n' "------------------------------------------------------------"
  printf 'File: %s\n' "$file"

  if [[ "$auto_fix" == "1" ]]; then
    printf 'Trying auto-fix...\n'
    golangci-lint run --fix "$file" || true
  fi

  printf 'Current lint issues for this file:\n'
  golangci-lint run "$file" || true

  read -r -p "Fix this file, save it, then press ENTER to continue... " _
done

printf '\nRunning final verification...\n'
golangci-lint run ./...
printf 'Done. Lint is clean.\n'
