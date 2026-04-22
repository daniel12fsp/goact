#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"
HOOK_PATH="${REPO_ROOT}/.git/hooks/post-commit"

cat >"${HOOK_PATH}" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(git rev-parse --show-toplevel)"
cd "$REPO_ROOT"

if [[ "${LLMCTX_SKIP_EVAL:-0}" == "1" ]]; then
  exit 0
fi

bash "${REPO_ROOT}/scripts/context-eval.sh" || true
EOF

chmod +x "${HOOK_PATH}"

echo "installed post-commit hook: ${HOOK_PATH}"
echo "set LLMCTX_SKIP_EVAL=1 to skip on a commit"
echo "set LLMCTX_UPDATE_BASELINE=1 to update docs baseline on commit"
