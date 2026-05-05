#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"

mkdir -p "${REPO_ROOT}/.opencode"

(cd "$REPO_ROOT" && go run ./tools/context-pack --eval --repo ui_toolkit --eval-format markdown --out "${REPO_ROOT}/.opencode/context-eval-latest.md")
(cd "$REPO_ROOT" && go run ./tools/context-pack --eval --repo ui_toolkit --eval-format json --out "${REPO_ROOT}/.opencode/context-eval-latest.json")

if [[ "${LLMCTX_UPDATE_BASELINE:-0}" == "1" ]]; then
  (cd "$REPO_ROOT" && go run ./tools/context-pack --eval --repo ui_toolkit --eval-format markdown --baseline-file "${REPO_ROOT}/docs/llm-context-baseline.md")
fi

echo "context eval complete"
