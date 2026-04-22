#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"

mkdir -p "${REPO_ROOT}/.opencode"

go run ./cmd/context-pack --eval --repo my_bar --eval-format markdown --out "${REPO_ROOT}/.opencode/context-eval-latest.md"
go run ./cmd/context-pack --eval --repo my_bar --eval-format json --out "${REPO_ROOT}/.opencode/context-eval-latest.json"

if [[ "${LLMCTX_UPDATE_BASELINE:-0}" == "1" ]]; then
  go run ./cmd/context-pack --eval --repo my_bar --eval-format markdown --baseline-file "${REPO_ROOT}/docs/llm-context-baseline.md"
fi

echo "context eval complete"
