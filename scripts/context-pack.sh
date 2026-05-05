#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"

TASK="${1:-}"
OUT="${2:-}"

if [[ -z "$TASK" ]]; then
  echo "usage: $0 <task> [output-file]"
  echo "tasks: startup render layout module-lifecycle runtime-rebuild component-materialization event-pipeline traybar-integration workspace-wm component-<name>"
  exit 1
fi

declare -a FILES

base_files=(
  "ARCHITECTURE.md"
  "internal/toolkit/ui/components/runtime_types.go"
  "internal/bar/components/types.go"
  "internal/toolkit/dsl/dsl.go"
)

case "$TASK" in
  startup)
    FILES=(
      "internal/bar/main.go"
      "internal/bar/runtime.go"
      "internal/bar/render.go"
      "internal/toolkit/dsl/dsl.go"
    )
    ;;
  render)
    FILES=(
      "internal/toolkit/ui/bar.go"
      "internal/toolkit/ui/components/lifecycle_render.go"
      "internal/toolkit/ui/components/render_tree.go"
      "internal/toolkit/render/canvas_renderer.go"
      "internal/toolkit/render/canvas.go"
      "internal/toolkit/render/image_provider.go"
    )
    ;;
  layout)
    FILES=(
      "internal/toolkit/ui/layout.go"
      "internal/toolkit/flex/types.go"
      "internal/toolkit/ui/components/layout_bridge.go"
    )
    ;;
  module-lifecycle)
    FILES=(
      "internal/toolkit/ui/components/runtime_types.go"
      "internal/bar/components/types.go"
      "internal/bar/runtime.go"
      "internal/bar/components/shared/poller.go"
    )
    ;;
  runtime-rebuild)
    FILES=(
      "internal/bar/runtime.go"
      "internal/bar/render.go"
      "internal/toolkit/dsl/dsl.go"
      "internal/toolkit/ui/components/lifecycle_render.go"
    )
    ;;
  component-materialization)
    FILES=(
      "internal/toolkit/ui/components/tree_builder.go"
      "internal/toolkit/ui/components/container.go"
      "internal/toolkit/ui/components/module_base.go"
      "internal/toolkit/dsl/dsl.go"
    )
    ;;
  event-pipeline)
    FILES=(
      "internal/toolkit/ui/components/events.go"
      "internal/toolkit/ui/components/handlers.go"
      "internal/toolkit/ui/components/focus.go"
      "internal/toolkit/ui/components/runtime_types.go"
    )
    ;;
  traybar-integration)
    FILES=(
      "internal/bar/components/traybar/traybar.go"
      "internal/bar/components/traybar/tray_process.go"
      "internal/toolkit/ui/components/runtime_types.go"
      "docs/modules/traybar.md"
    )
    ;;
  workspace-wm)
    FILES=(
      "internal/bar/components/workspace/workspace.go"
      "internal/bar/components/wm/wm_manager.go"
      "internal/bar/components/wm/wm_detect.go"
      "internal/toolkit/ui/components/runtime_types.go"
    )
    ;;
  component-*)
    component_name="${TASK#component-}"
    component_dir="internal/bar/components/${component_name}"
    if [[ ! -d "${REPO_ROOT}/${component_dir}" ]]; then
      echo "component directory not found: ${component_dir}" >&2
      exit 1
    fi

    while IFS= read -r rel; do
      FILES+=("$rel")
    done < <(
      find "${REPO_ROOT}/${component_dir}" -maxdepth 1 -type f -name '*.go' ! -name '*_test.go' \
        | sed "s#^${REPO_ROOT}/##" \
        | sort
    )
    ;;
  *)
    echo "unknown task: ${TASK}" >&2
    exit 1
    ;;
esac

declare -a ALL_FILES
ALL_FILES=("${base_files[@]}" "${FILES[@]}")

emit() {
  local rel="$1"
  local abs="${REPO_ROOT}/${rel}"
  if [[ ! -f "$abs" ]]; then
    return
  fi

  printf '===== %s =====\n' "$rel"
  nl -ba "$abs"
  printf '\n'
}

if [[ -n "$OUT" ]]; then
  : > "$OUT"
  for rel in "${ALL_FILES[@]}"; do
    emit "$rel" >> "$OUT"
  done
  echo "wrote context pack: $OUT"
else
  for rel in "${ALL_FILES[@]}"; do
    emit "$rel"
  done
fi
