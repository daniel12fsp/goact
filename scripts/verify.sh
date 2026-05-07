#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# Tunables (LLM/CI friendly)
COVERAGE_THRESHOLD="${COVERAGE_THRESHOLD:-90}"
UNIT_TIMEOUT="${UNIT_TIMEOUT:-3m}"
INTEGRATION_TIMEOUT="${INTEGRATION_TIMEOUT:-3m}"
ENFORCE_GOFMT="${ENFORCE_GOFMT:-1}"
RACE_ENABLED="${RACE_ENABLED:-1}"
RUN_INTEGRATION="${RUN_INTEGRATION:-1}"
COVERPROFILE="${COVERPROFILE:-/tmp/verify.cover.out}"

PKGS=(
  "./..."
  "./apps/bar/..."
  "./apps/demo/..."
  "./apps/search_tower/..."
  "./toolkit/..."
)

step() {
  echo "[verify] $*"
}

step "gofmt -l ."
UNFORMATTED="$(gofmt -l .)"
if [ -n "$UNFORMATTED" ]; then
  echo "$UNFORMATTED"
  if [ "$ENFORCE_GOFMT" = "1" ]; then
    echo "ERROR: gofmt reported unformatted files"
    exit 1
  fi
  echo "WARN: gofmt issues found (set ENFORCE_GOFMT=1 to fail)"
fi

step "golangci-lint run ${PKGS[*]}"
golangci-lint run "${PKGS[@]}"

step "go list boundary check"
VIOLATIONS=$(go list -f '{{ .ImportPath }}: {{ .Imports }}' ./toolkit/... ./toolkit/apputil/... 2>/dev/null | grep -E '([[:space:]\[])(bar|demo|search_tower)([[:space:]\]])' || true)
if [ -n "$VIOLATIONS" ]; then
  echo "ERROR: toolkit boundary violation detected:"
  echo "$VIOLATIONS"
  exit 1
fi

step "go build ${PKGS[*]}"
go build "${PKGS[@]}"

step "go clean -testcache"
go clean -testcache

step "go test -cover -coverprofile=$COVERPROFILE -count=1 -timeout $UNIT_TIMEOUT ${PKGS[*]}"
go test -cover -coverprofile "$COVERPROFILE" -count=1 -timeout "$UNIT_TIMEOUT" "${PKGS[@]}"

if [ "$RACE_ENABLED" = "1" ]; then
  step "go test -race -count=1 -timeout $UNIT_TIMEOUT ${PKGS[*]}"
  go test -race -count=1 -timeout "$UNIT_TIMEOUT" "${PKGS[@]}"
fi

step "coverage gate (total) >= ${COVERAGE_THRESHOLD}%"
TOTAL_COV=$(go tool cover -func="$COVERPROFILE" | awk '/^total:/ {gsub("%", "", $3); print $3}')
if [ -z "$TOTAL_COV" ]; then
  echo "ERROR: failed to extract total coverage from $COVERPROFILE"
  exit 1
fi
if ! awk -v c="$TOTAL_COV" -v t="$COVERAGE_THRESHOLD" 'BEGIN { exit !(c >= t) }'; then
  echo "ERROR: total coverage is ${TOTAL_COV}% (want >= ${COVERAGE_THRESHOLD}%)"
  exit 1
fi
echo "[verify] total coverage ${TOTAL_COV}%"

if [ "$RUN_INTEGRATION" = "1" ]; then
  step "go test -count=1 -tags integration -timeout $INTEGRATION_TIMEOUT ./test/integration/... (Xvfb)"
  xvfb-run -a -s "-screen 0 1920x1080x24" go test -count=1 -tags integration -timeout "$INTEGRATION_TIMEOUT" ./test/integration/...
else
  step "integration tests skipped (set RUN_INTEGRATION=1 to enable)"
fi

step "all checks passed"