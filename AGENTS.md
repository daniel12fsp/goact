# Architecture

`my_bar` is a Go system bar. 4-module workspace (`go.work`):

| Module        | Path         | Purpose                                                                         |
| ------------- | ------------ | ------------------------------------------------------------------------------- |
| `my_bar_root` | `./`         | displayfactory, apputil                                                         |
| `bar`         | `apps/bar`   | bar runtime: wiring, host, render                                               |
| `ui_toolkit`  | `ui_toolkit` | UI framework (app-agnostic, must not import `bar` or `demo` or `search_tower` ) |

**Layer stack:** `main.go` → `Bar` (apps/bar) → feature modules (apps/bar/components/\*) → `ui_toolkit` (dsl, ui/components, ui, flex, flux, render, displayer, automation) → shared utils (apputil, displayfactory, fuzzy)

**Other apps:** `apps/demo`, `apps/search_tower`

---

## ✦ Interfaces

| Interface          | Purpose                                    | Location                          |
| ------------------ | ------------------------------------------ | --------------------------------- |
| RuntimeComponent   | Every feature module implements this       | `runtime.interfaces.go`           |
| ComponentDef       | Module registration (exported package var) | `component_def.interfaces.go`     |
| ModuleHost         | Injected into each module at Start         | `module_host.interfaces.go`       |
| RuntimeProvider    | Bar implements for FrameworkRuntime        | `framework.interfaces.go`         |
| DisplayBackend     | Display abstraction                        | `displayer/backend.interfaces.go` |
| CanvasRenderer     | Rendering pipeline                         | `render/canvas.interfaces.go`     |
| ComponentRegistrar | Component tree registration                | `tree_builder.interfaces.go`      |
| ImageProvider      | Image loading                              | `render/image.interfaces.go`      |

---

## Execution Flows

### Startup

`main.go` → `bar.NewForMonitor` → `render()` → `dsl.*` → `apputil.NewFrameworkRuntime` → `ui.NewFrameworkRuntime` → `rt.Run`

### Render Pipeline (tick-driven)

`FrameworkRuntime.RenderFrame` → `provider.Render` → `RenderNodeTree` → `FlattenRenderTree` → `ComputeTopLevelLayoutUnits` → `canvasRenderer.Image` → `surface.Update`

### Component Materialization

`App.Start` → `BuildComponentTree` → `ElementToComponent` → `NewContainerComponent` / `NewModuleComponent` → `collectRuntimeModules` → `module.Start`

### Layout

`ComputeTopLevelLayoutUnits` → `flex.Compute` → `computeRowLines` → `computeLines` → `computeMaxIntrinsicW`

### Flux Store

`Store.Dispatch` → reducer chain → `Store.Subscribe` → `FrameworkRuntime.applyFluxAction` → `StateHub` setState

### Module Lifecycle

`collectRuntimeModules` → `module.Start(ctx, host)` → polls via `shared/poller.go` → `module.Render` → `module.Stop`

---

## Key Files by Task

| Task             | Pattern                                                                        |
| ---------------- | ------------------------------------------------------------------------------ |
| Startup          | `apps/bar/cmd/main.go`, `bar/*.go`                                             |
| Render output    | `ui_toolkit/ui/*.go`, `ui_toolkit/render/*.go`                                 |
| Layout           | `ui_toolkit/ui/layout.go`, `ui_toolkit/flex/*.go`                              |
| Component tree   | `ui_toolkit/ui/components/tree*.go`, `ui_toolkit/dsl/*.go`                     |
| Module lifecycle | `ui_toolkit/ui/components/*.component.go`, `apps/bar/runtime.go`               |
| Events/input     | `ui_toolkit/ui/components/*event*.go`, `ui_toolkit/ui/components/*handler*.go` |
| Flux state       | `ui_toolkit/flux/*.go`                                                         |
| Display backends | `ui_toolkit/displayer/*/main.go`, `displayfactory/*.go`                        |
| Automation       | `ui_toolkit/automation/*.go`                                                   |
| Traybar          | `apps/bar/components/traybar/*.go`                                             |
| Workspace/WM     | `apps/bar/components/workspace/*.go`, `apps/bar/components/wm/*.go`            |
| Shared helpers   | `apps/bar/components/shared/*.go`                                              |

---

## Feature Modules (`apps/bar/components/`)

All modules follow: `{module}.component.go`, `config.go`, `metrics.go`

| Module     | Polls            |
| ---------- | ---------------- |
| battery    | UPower           |
| cpu        | `/proc/stat`     |
| ram        | `/proc/meminfo`  |
| disk       | `syscall.Statfs` |
| volume     | `pactl`          |
| microphone | `pactl`          |
| datetime   | `time.Now()`     |
| workspace  | WM IPC           |
| traybar    | X11 tray         |
| wm         | WM detection     |

---

## Guardrails

- `ui_toolkit` must not import `apps/bar`.
- Display backend via `DisplayBackend`/`BarSurface` interfaces. No bypass.
- Register components via `dsl.Component(def, props)`. No manual singleton instantiation.
- Images via `render.ImageProvider`. Inject, don't use directly.
- State changes via `flux.Store` or `automation.StateHub`. No direct mutation.
- Each module gets a `ModuleHost` via factory. Use it for config, scheduling, events.
- Log via `ui_toolkit/log`. Every error path logged.
- Tests colocated (`*_test.go`).
- Imports use module paths: `bar/...`, `ui_toolkit/...`, `my_bar_root/...`.
- Interface-first: consume interfaces, not concrete types. Flag cross-boundary concrete imports as violations.
- **All component implementations use `*.component.go` suffix**
- **All interface definitions use `*.interfaces.go` suffix**
- never use //nolint:_ for lint, always implement not ignore with //nolint:_

---

## Validations

before finnish need to pass with exit 0 for each command, in case of failing need to fix

```bash
golangci-lint run
go build ./..
go clean -testcache
go test -race -timeout 3m ./...
```
