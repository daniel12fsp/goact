#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# Default to disabled coverage gate unless explicitly set by caller.
: "${COVERAGE_THRESHOLD:=0}"
export COVERAGE_THRESHOLD

export TASK_TIMEOUT=2m
export UNIT_TIMEOUT=2m
export INTEGRATION_TIMEOUT=2m

# Thin shim: the verifier is implemented in Go under ./verify.
VERIFY_BIN="$(mktemp /tmp/verify.XXXXXX)"
go build -o "$VERIFY_BIN" ./verify
"$VERIFY_BIN" "$@"
RC=$?
rm -f "$VERIFY_BIN"
exit $RC
