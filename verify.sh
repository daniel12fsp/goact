#!/usr/bin/env bash
set -euox pipefail


ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

export TIMEOUT="${TIMEOUT:-5m}"
INTEGRATION_TEST_PATTERN="${INTEGRATION_TEST_PATTERN:-Integration|Xvfb|X11Snapshot|UnderXvfb|WithXvfb|OpenX11Display|NewWindow|GetPrimaryScreenGeometry}"


go fmt ./...
snip go vet ./...
snip go build ./...
snip go test -race -timeout "$TIMEOUT" ./... 
