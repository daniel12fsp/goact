#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

DISPLAY_VALUE="${DISPLAY:-:0}"

echo "[tray-stub] launching a simple tray icon on DISPLAY=${DISPLAY_VALUE}"
echo "[tray-stub] keep this process running while ui_toolkit is running"

exec go run "${PROJECT_DIR}/test/tray_icon/main.go" -display "${DISPLAY_VALUE}" "$@"
