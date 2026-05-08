#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# Tunables (LLM/CI friendly)
COVERAGE_THRESHOLD="${COVERAGE_THRESHOLD:-90}"
UNIT_TIMEOUT="${UNIT_TIMEOUT:-3m}"
INTEGRATION_TIMEOUT="${INTEGRATION_TIMEOUT:-3m}"
ENFORCE_GOFMT="${ENFORCE_GOFMT:-1}"
RUN_INTEGRATION="${RUN_INTEGRATION:-1}"
COVERPROFILE="${COVERPROFILE:-/tmp/verify.cover.out}"
MODULE_DIRS=(
  "."
  "./apps/bar"
  "./apps/demo"
  "./apps/search_tower"
  "./toolkit"
)

PKGS=(
  "./..."
)

step() {
  echo "[verify] $*"
}

for_each_module() {
  local action="$1"
  local cmd="$2"
  local module
  for module in "${MODULE_DIRS[@]}"; do
    step "${action} (${module})"
    (
      cd "$module"
      eval "$cmd"
    )
  done
}

step "gofmt -s -l ."
UNFORMATTED="$(gofmt -s -l .)"
if [ -n "$UNFORMATTED" ]; then
  echo "$UNFORMATTED"
  if [ "$ENFORCE_GOFMT" = "1" ]; then
    echo "ERROR: gofmt reported unformatted files"
    exit 1
  fi
  echo "WARN: gofmt issues found (set ENFORCE_GOFMT=1 to fail)"
fi

for_each_module "golangci-lint run ${PKGS[*]}" '
  if ! golangci-lint run "${PKGS[@]}"; then
    if command -v jq >/dev/null 2>&1; then
      step "lint triage by file (descending issue count)"
      golangci-lint run --output.json.path stdout "${PKGS[@]}" | jq '\''
        .Issues
        | group_by(.Pos.Filename)
        | map({
            file: .[0].Pos.Filename,
            count: length,
            issues: .
          })
        | sort_by(-.count, .file)
      '\''
    fi
    exit 1
  fi
'

step "go list boundary check"
VIOLATIONS=$(go list -f '{{ .ImportPath }}: {{ .Imports }}' ./toolkit/... ./toolkit/apputil/... 2>/dev/null | grep -E '([[:space:]\[])(bar|demo|search_tower)([[:space:]\]])' || true)
if [ -n "$VIOLATIONS" ]; then
  echo "ERROR: toolkit boundary violation detected:"
  echo "$VIOLATIONS"
  exit 1
fi

for_each_module "go build ${PKGS[*]}" 'go build "${PKGS[@]}"'

for_each_module "go clean -testcache" 'go clean -testcache'

for module in "${MODULE_DIRS[@]}"; do
  if [ "$module" = "." ]; then
    step "go test -race -cover -coverprofile=${COVERPROFILE} -count=1 -timeout ${UNIT_TIMEOUT} ${PKGS[*]} (${module})"
    (
      cd "$module"
      go test -race -cover -coverprofile "$COVERPROFILE" -count=1 -timeout "$UNIT_TIMEOUT" "${PKGS[@]}"
      cov_line="$(go tool cover -func="$COVERPROFILE" | awk '/^total:/ {gsub("%", "", $3); print $3}')"
      if [ -z "$cov_line" ]; then
        echo "ERROR: failed to extract total coverage from $COVERPROFILE"
        exit 1
      fi
      echo "[verify] total coverage (${module}) ${cov_line}%"
      if ! awk -v c="$cov_line" -v t="$COVERAGE_THRESHOLD" 'BEGIN { exit !(c >= t) }'; then
        echo "ERROR: total coverage for ${module} is ${cov_line}% (want >= ${COVERAGE_THRESHOLD}%)"
        exit 1
      fi
    )
  else
    step "go test -race -count=1 -timeout ${UNIT_TIMEOUT} ${PKGS[*]} (${module})"
    (
      cd "$module"
      go test -race -count=1 -timeout "$UNIT_TIMEOUT" "${PKGS[@]}"
    )
  fi
done

step "coverage gate (workspace root module) >= ${COVERAGE_THRESHOLD}%"

if [ "$RUN_INTEGRATION" = "1" ]; then
  step "go test -count=1 -tags integration -timeout $INTEGRATION_TIMEOUT ./test/integration/... (Xvfb)"
  xvfb-run -a -s "-screen 0 1920x1080x24" go test -race -count=1 -tags integration -timeout "$INTEGRATION_TIMEOUT" ./test/integration/...
else
  step "integration tests skipped (set RUN_INTEGRATION=1 to enable)"
fi

step "all checks passed"
