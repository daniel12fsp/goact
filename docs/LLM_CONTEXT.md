# LLM Context Routing

Use this file to keep prompts small and deterministic.

## Tiered Loading

Load context in this order. Do not jump to Tier 3 unless needed.

### Tier 1: Contracts and Map (always)

- `ARCHITECTURE.md`
- `internal/ui_toolkit/ui/components/runtime_types.go`
- `internal/bar/components/types.go`
- `internal/ui_toolkit/dsl/dsl.go`

### Tier 2: Task-Local Files (only for your task)

Examples:
- Module work: `internal/bar/components/<module>/*.go`
- Runtime wiring: `internal/bar/runtime.go`, `internal/bar/render.go`
- UI composition: `internal/ui_toolkit/ui/bar.go`, `internal/ui_toolkit/ui/components/tree_builder.go`

### Tier 3: Framework Internals (only when changing framework behavior)

- `internal/ui_toolkit/ui/layout.go`
- `internal/ui_toolkit/flex/types.go`
- `internal/ui_toolkit/ui/components/reconcile.go`
- `internal/ui_toolkit/render/*`

## Key File Sets by Task

- `startup`
  - `internal/bar/main.go`
  - `internal/bar/runtime.go`
  - `internal/bar/render.go`
  - `internal/ui_toolkit/dsl/dsl.go`
- `render`
  - `internal/ui_toolkit/ui/bar.go`
  - `internal/ui_toolkit/ui/components/lifecycle_render.go`
  - `internal/ui_toolkit/ui/components/render_tree.go`
  - `internal/ui_toolkit/render/*`
- `layout`
  - `internal/ui_toolkit/ui/layout.go`
  - `internal/ui_toolkit/flex/types.go`
  - `internal/ui_toolkit/ui/components/layout_bridge.go`
- `module-lifecycle`
  - `internal/ui_toolkit/ui/components/runtime_types.go`
  - `internal/bar/components/types.go`
  - `internal/bar/runtime.go`
  - `internal/bar/components/shared/poller.go`
- `runtime-rebuild`
  - `internal/bar/runtime.go`
  - `internal/bar/render.go`
  - `internal/ui_toolkit/dsl/dsl.go`
  - `internal/ui_toolkit/ui/components/lifecycle_render.go`
- `component-materialization`
  - `internal/ui_toolkit/ui/components/tree_builder.go`
  - `internal/ui_toolkit/ui/components/container.go`
  - `internal/ui_toolkit/ui/components/module_base.go`
  - `internal/ui_toolkit/dsl/dsl.go`
- `event-pipeline`
  - `internal/ui_toolkit/ui/components/events.go`
  - `internal/ui_toolkit/ui/components/handlers.go`
  - `internal/ui_toolkit/ui/components/focus.go`
  - `internal/ui_toolkit/ui/components/runtime_types.go`
- `traybar-integration`
  - `internal/bar/components/traybar/traybar.go`
  - `internal/bar/components/traybar/tray_process.go`
  - `internal/ui_toolkit/ui/components/runtime_types.go`
  - `docs/modules/traybar.md`
- `workspace-wm`
  - `internal/bar/components/workspace/workspace.go`
  - `internal/bar/components/wm/wm_manager.go`
  - `internal/bar/components/wm/wm_detect.go`
  - `internal/ui_toolkit/ui/components/runtime_types.go`

## Defaults

- Exclude tests by default (`**/*_test.go`).
- Include tests only for debugging, behavior discovery, or contract verification.
- Prefer one representative implementation file over many similar wrappers.

## Workflow

1. Load Tier 1.
2. Add one task file set.
3. Attempt the change.
4. Add Tier 3 files only if blocked.

## Evaluation

- Run hybrid routing eval:
  - `go run ./tools/context-pack --eval --repo my_bar --eval-format markdown`
- Write eval artifacts:
  - `bash scripts/context-eval.sh`
- Install post-commit auto-eval hook:
  - `bash scripts/install-context-eval-hook.sh`
- Optional baseline update on each commit:
  - `LLMCTX_UPDATE_BASELINE=1 git commit -m "..."`

## Architecture Guardrails

- Keep `internal/ui_toolkit` independent of `internal/bar`.
- Keep rendering flows behind `render.Driver` abstractions.
- Keep component registration in bar startup flow.
- Use `AssetProvider` for image assets and fallbacks.
