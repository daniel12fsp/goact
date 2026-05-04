# Architecture

`my_bar` is a Go system bar. 4-module workspace (`go.work`):

| Module        | Path         | Purpose                                            |
| ------------- | ------------ | -------------------------------------------------- |
| `my_bar_root` | `./`         | displayfactory, apputil                            |
| `bar`         | `apps/bar`   | bar runtime: wiring, host, render                  |
| `ui_toolkit`  | `ui_toolkit` | UI framework (app-agnostic, must not import `bar`) |

**Layer stack:** `main.go` → `Bar` (apps/bar) → feature modules (apps/bar/components/\*) → `ui_toolkit` (dsl, ui/components, ui, flex, flux, render, displayer, automation) → shared utils (apputil, displayfactory, fuzzy)

**Other apps:** `apps/demo`, `apps/search_tower`

---

## ✦ Interfaces (source of truth)

All interfaces in `ui_toolkit/ui/components/runtime_types.go` unless noted.

### RuntimeComponent — every feature module implements this

```go
type RuntimeComponent interface {
    Render(ctx context.Context) (*RenderTree, error)
    Start(ctx context.Context, host ModuleHost) error
    Stop() error
    HandleEvent(ctx context.Context, ev UIEvent) bool
}
```

Extensions: `ConfigurableRuntimeComponent` (+`Configure`), `TriggerableRuntimeComponent` (+`Trigger`), `StateComponent` (state mgmt), `FocusedKeyComponent` (keyboard).

### ComponentDef — module registration (exported as package-level var)

```go
type ComponentDef interface {
    ComponentName() string
    NewComponent() RuntimeComponent
}
```

Usage: `dsl.Component(cpu.CPU, props)`. DSL caches singletons via `sync.Map`.

### ModuleHost — injected into each module at Start

```go
type ModuleHost interface {
    OpenConfig(path string) (io.ReadCloser, error)
    Subscribe(events ...HostEventType) <-chan HostEvent
    Schedule(d time.Duration, fn func())
    GetWindow() WindowHandle
    GetBarHeight() int
}
```

Bar extends via unexported `runtimeModuleHost` (+`SetWindow`, +`SetBarHeight`).

### RuntimeProvider — bar implements this for FrameworkRuntime (ui_toolkit/ui/framework_runtime.go)

```go
type RuntimeProvider interface {
    Render(context.Context) (*RenderTree, error)
    RuntimeRoot() dsl.Element
}
```

Optional provider interfaces (checked via type assertion): `FluxStoreProvider`, `StateHubProvider`, `runtimeWindowSetter`, `runtimeEventDispatcher`.

### DisplayBackend — ui_toolkit/displayer/backend.go

```go
type DisplayBackend interface {
    Init(config *DisplayConfig) error
    CreateBar(options BarOptions) (BarSurface, error)
    SetClickHandler(handler func(action interface{}) error)
    SetKeyHandler(handler func(keySym uint32) error)
    ProcessEvents(ctx context.Context) error
    Close() error
}
```

### CanvasRenderer — ui_toolkit/render/canvas_renderer.go

```go
type CanvasRenderer interface {
    Theme() ThemeConfig
    SetTheme(theme ThemeConfig)
    MeasureNode(node *RenderNode) int
    Image(trees []*RenderTree, width, height int, bg, fg *RenderColor, units []LayoutUnit) (*image.RGBA, []ClickRegion, error)
}
```

### ComponentRegistrar — ui_toolkit/ui/components/tree_builder.go

```go
type ComponentRegistrar interface {
    Register(id string, comp StateComponent)
}
```

### ImageProvider — ui_toolkit/render/image_provider.go

```go
type ImageProvider interface {
    Image(path string) (image.Image, error)
}
```

---

## Execution Flows (file → function)

### Startup

`apps/bar/cmd/main.go` → `bar.NewForMonitor` → `render()` (`apps/bar/render.go`) → `dsl.Window/Flex/Component` (`ui_toolkit/dsl/dsl.go`) → `apputil.NewFrameworkRuntime` → `ui.NewFrameworkRuntime` → `rt.Run`

### Render Pipeline (tick-driven)

`FrameworkRuntime.RenderFrame` → `provider.Render` (`Bar.Render` → `App.Render`) → `RenderNodeTree` → `FlattenRenderTree` → `ComputeTopLevelLayoutUnits` → `canvasRenderer.Image` → `surface.Update`

### Component Materialization

`App.Start` → `BuildComponentTree` → `ElementToComponent` → `NewContainerComponent` / `NewModuleComponent` → `collectRuntimeModules` → `module.Start`

### Layout

`ComputeTopLevelLayoutUnits` (`ui_toolkit/ui/layout.go`) → `flex.Compute` → `computeRowLines` → `computeLines` → `computeMaxIntrinsicW` (`ui_toolkit/flex/types.go`)

### Flux Store

`Store.Dispatch` → reducer chain → `Store.Subscribe` listeners → `FrameworkRuntime.applyFluxAction` → `StateHub` setState. Actions in `flux/component_actions.go`.

### Module Lifecycle

`collectRuntimeModules` → `module.Start(ctx, host)` → polls via `shared/poller.go` → `module.Render` → `module.Stop`

---

## Key Files by Task

| Task             | Files                                                                                                                                                   |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Startup          | `apps/bar/cmd/main.go`, `apps/bar/runtime.go`, `apps/bar/render.go`, `apps/apputil/apputil.go`, `ui_toolkit/ui/framework_runtime.go`                    |
| Render output    | `ui_toolkit/ui/framework_runtime.go`, `ui_toolkit/ui/render.go`, `ui_toolkit/ui/components/render_tree.go`, `ui_toolkit/render/canvas_renderer.go`      |
| Layout           | `ui_toolkit/ui/layout.go`, `ui_toolkit/flex/types.go`, `ui_toolkit/ui/components/layout_bridge.go`                                                      |
| Component tree   | `ui_toolkit/ui/components/tree_builder.go`, `ui_toolkit/ui/components/container.go`, `ui_toolkit/ui/components/module_base.go`, `ui_toolkit/dsl/dsl.go` |
| Module lifecycle | `ui_toolkit/ui/components/runtime_types.go`, `apps/bar/components/types.go`, `apps/bar/runtime.go`, `apps/bar/components/shared/poller.go`              |
| Events/input     | `ui_toolkit/ui/components/events.go`, `ui_toolkit/ui/components/handlers.go`, `ui_toolkit/ui/components/focus.go`                                       |
| Flux state       | `ui_toolkit/flux/store.go`, `ui_toolkit/flux/reducer.go`, `ui_toolkit/flux/component_actions.go`                                                        |
| Display backends | `ui_toolkit/displayer/backend.go`, `ui_toolkit/displayer/x11/main.go`, `ui_toolkit/displayer/png/main.go`, `displayfactory/factory.go`                  |
| Automation       | `ui_toolkit/automation/state_hub.go`, `ui_toolkit/automation/dispatcher.go`, `ui_toolkit/automation/types.go`                                           |
| Traybar          | `apps/bar/components/traybar/traybar.go`, `apps/bar/components/traybar/tray_process.go`, `docs/troubleshooting/traybar.md`                              |
| Workspace/WM     | `apps/bar/components/workspace/workspace.go`, `apps/bar/components/wm/wm_manager.go`, `apps/bar/components/wm/wm_detect.go`                             |
| Shared helpers   | `apps/bar/components/shared/poller.go`, `shared/render.go`, `shared/config.go`, `shared/audio.go`                                                       |
| Fonts/images     | `ui_toolkit/render/font.go`, `ui_toolkit/render/canvas_renderer.go`, `ui_toolkit/render/image_provider.go`                                              |

---

## Feature Modules (`apps/bar/components/`)

| Module     | Files                                                        | Polls            |
| ---------- | ------------------------------------------------------------ | ---------------- |
| battery    | `battery.go`, `config.go`, `metrics.go`                      | UPower           |
| cpu        | `cpu.go`, `config.go`, `metrics.go`                          | `/proc/stat`     |
| ram        | `ram.go`, `config.go`, `metrics.go`                          | `/proc/meminfo`  |
| disk       | `disk.go`, `config.go`, `metrics.go`                         | `syscall.Statfs` |
| volume     | `volume.go`, `config.go`                                     | `pactl`          |
| microphone | `microphone.go`, `config.go`                                 | `pactl`          |
| datetime   | `datetime.go`, `config.go`                                   | `time.Now()`     |
| workspace  | `workspace.go`, `button_component.go`, `config.go`           | WM IPC           |
| traybar    | `traybar.go`, `tray_process.go`, `config.go`                 | X11 tray         |
| wm         | `wm_manager.go`, `wm_detect.go`, `wm_i3.go`, `wm_generic.go` | WM detection     |

Shared: `poller.go`, `render.go`, `config.go`, `audio.go`, `color_hex.go`, `testing/mock_host.go`.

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

---

## Validations

before finnish need to pass with exit 0 for each command, in case of failing need to fix

```bash
golangci-lint run
go build ./..
go clean -testcache
go test -race -timeout 3m ./...
```
