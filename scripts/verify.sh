#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

echo "> golangci-lint run"
golangci-lint run

echo "> go build ./..."
go build ./...

echo "> go clean -testcache"
go clean -testcache

echo "> go test -count=1 -race -timeout 3m ./..."
go test -count=1 -race -timeout 3m ./...

echo "> go test -count=1 -tags integration -timeout 3m (Xvfb) ./test/integration/..."
xvfb-run -a -s "-screen 0 1920x1080x24" go test -count=1 -tags integration -timeout 3m ./test/integration/...

echo "verify.sh: all checks passed"
