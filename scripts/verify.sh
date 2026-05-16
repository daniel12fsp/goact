#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# Default to disabled coverage gate unless explicitly set by caller.
: "${COVERAGE_THRESHOLD:=0}"
export COVERAGE_THRESHOLD

# Thin shim: the verifier is implemented in Go under ./verify.
exec go run ./verify "$@"
