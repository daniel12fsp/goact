#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"
echo "> gofmt -l ."
gofmt -l .

echo "> golangci-lint run"
./...   ./apps/bar/...   ./apps/demo/...   ./apps/search_tower/... ./toolkit/...

echo "> go list boundary check"
VIOLATIONS=$(go list -f '{{ .ImportPath }}: {{ .Imports }}' ./toolkit/... ./toolkit/apputil/... 2>/dev/null | grep -E '([[:space:]\[])(bar|demo|search_tower)([[:space:]\]])' || true)
if [ -n "$VIOLATIONS" ]; then
    echo "ERROR: toolkit boundary violation detected:"
    echo "$VIOLATIONS"
    exit 1
fi

echo "> go build ./..."
./...   ./apps/bar/...   ./apps/demo/...   ./apps/search_tower/... ./toolkit/...

echo "> go clean -testcache"
go clean -testcache

echo "> go test -cover -count=1 -race -timeout 3m (workspace modules)"
# Note: directories containing their own go.mod are module boundaries and are not
# included by "go test ./..." from the root module.
go test -cover -count=1 -race -timeout 3m ./... \
  ./apps/bar/... \
  ./apps/demo/... \
  ./apps/search_tower/... \
  ./toolkit/...

echo "> go test -cover -count=1 (100% coverage check)"
COV_OUTPUT=$(go test -cover -count=1 ./... ./apps/bar/... ./apps/demo/... ./apps/search_tower/... 2>&1 || true)
FAILURES=0
while IFS= read -r line; do
    # Match lines like: "ok  bar/components/cpu  1.031s  coverage: 72.2% of statements"
    if echo "$line" | grep -qE '^[[:space:]]*ok[[:space:]].*coverage:.*[0-9]+\.[0-9]+%' ; then
        PKG=$(echo "$line" | sed 's/^[[:space:]]*ok[[:space:]]*//' | awk '{print $1}' || true)
        if [ -n "$PKG" ]; then
            COV=$(echo "$line" | grep -oE '[0-9]+\.[0-9]+%' | head -1 | tr -d '%' || true)
            if [ -n "$COV" ] && [ "${COV%.*}" -lt 100 ] 2>/dev/null; then
                echo "ERROR: $PKG has ${COV}% coverage (want 100%)"
                FAILURES=$((FAILURES + 1))
            fi
        fi
    fi
done <<< "$COV_OUTPUT"
if [ "$FAILURES" -gt 0 ]; then
    echo "ERROR: $FAILURES package(s) below 100% coverage"
    exit 1
fi

echo "> go test -count=1 -tags integration -timeout 3m (Xvfb) ./test/integration/..."
xvfb-run -a -s "-screen 0 1920x1080x24" go test -count=1 -tags integration -timeout 3m ./test/integration/...

echo "verify.sh: all checks passed"
