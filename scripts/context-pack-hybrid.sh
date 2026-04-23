#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"

if [[ $# -eq 0 ]]; then
  echo "usage: $0 --task \"<task>\" [--out file]"
  echo "or:    $0 --eval [--eval-format markdown|json]"
  exit 1
fi

(cd "$REPO_ROOT" && go run ./tools/context-pack "$@")
