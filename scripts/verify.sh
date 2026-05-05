#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

echo "> golangci-lint run"
golangci-lint run

echo "> go list boundary check"
VIOLATIONS=$(go list -f '{{ .ImportPath }}: {{ .Imports }}' ./toolkit/... ./toolkit/apputil/... 2>/dev/null | grep -E '([[:space:]\[])(bar|demo|search_tower)([[:space:]\]])' || true)
if [ -n "$VIOLATIONS" ]; then
    echo "ERROR: toolkit boundary violation detected:"
    echo "$VIOLATIONS"
    exit 1
fi

echo "> go build ./..."
go build ./...

echo "> go clean -testcache"
go clean -testcache

echo "> go test -count=1 -race -timeout 3m (workspace modules)"
# Note: directories containing their own go.mod are module boundaries and are not
# included by "go test ./..." from the root module.
go test -count=1 -race -timeout 3m ./... \
  ./apps/bar/... \
  ./apps/demo/... \
  ./apps/search_tower/...

echo "> go test -count=1 -tags integration -timeout 3m (Xvfb) ./test/integration/..."
xvfb-run -a -s "-screen 0 1920x1080x24" go test -count=1 -tags integration -timeout 3m ./test/integration/...

echo "verify.sh: all checks passed"
