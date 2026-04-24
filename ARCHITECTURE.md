# Architecture Documentation

## Overview

`my_bar` is a Go system bar application built on top of an internal, reusable UI framework (`internal/ui_toolkit`).

The architecture is split into:
- **Bar runtime layer** (`internal/bar`): module lifecycle, host wiring, runtime orchestration
- **UI toolkit layer** (`internal/ui_toolkit`): DSL, component tree, layout, rendering, runtime backend bridge
- **Feature modules** (`internal/bar/components/*`): battery/cpu/ram/disk/volume/microphone/workspace/traybar/datetime

This document is generated from the GitNexus knowledge graph for repo `my_bar`.

**Codebase stats (GitNexus index):**
- Files: **166**
- Nodes (symbols): **3821**
- Relationships: **7930**
- Functional areas (communities): **192**
- Execution flows (processes): **184**

---

## Functional Areas

Top areas by aggregated symbol count (grouped by `heuristicLabel`):

| Area | Communities | Symbols | Avg Cohesion |
| --- | ---: | ---: | ---: |
| Integration | 2 | 92 | 0.897 |
| Components | 15 | 79 | 0.750 |
| Traybar | 5 | 69 | 0.884 |
| Ui | 8 | 68 | 0.758 |
| Render | 7 | 68 | 0.930 |
| Bar | 8 | 65 | 0.736 |
| Flex | 2 | 58 | 0.876 |
| Workspace | 7 | 37 | 0.965 |
| Volume | 3 | 17 | 0.817 |
| Icons | 3 | 14 | 1.000 |

Interpretation:
- **Bar + Components** contain module orchestration and domain behavior.
- **Ui + Render + Flex** are the reusable UI toolkit core.
- **Integration/Traybar/Workspace** are high-value integration points (WM/system/event plumbing).

---

## Key Execution Flows

The following five flows are the most architecturally important for startup, rendering, composition, and layout.

### 1) Main Startup Flow (`Main -> Element`)

Primary bootstrapping from runtime entry into DSL tree construction.

1. `main` - `internal/bar/main.go`
2. `New` - `internal/bar/runtime.go`
3. `render` - `internal/bar/render.go`
4. `Window` - `internal/ui_toolkit/dsl/dsl.go`
5. `Element` - `internal/ui_toolkit/dsl/dsl.go`

### 2) Render Pipeline (`RenderBar -> App`)

Converts DSL/UI composition into a renderable app object.

1. `RenderBar` - `internal/ui_toolkit/ui/bar.go`
2. `RenderBarWithModulesAndTheme` - `internal/ui_toolkit/ui/bar.go`
3. `RenderElementTree` - `internal/ui_toolkit/ui/components/lifecycle_render.go`
4. `NewApp` - `internal/ui_toolkit/ui/components/app.go`
5. `App` - `internal/ui_toolkit/ui/components/app.go`

### 3) Component Materialization (`BuildComponentTree -> ContainerComponent`)

Transforms DSL elements into runtime components.

1. `BuildComponentTree` - `internal/ui_toolkit/ui/components/tree_builder.go`
2. `buildComponentTree` - `internal/ui_toolkit/ui/components/tree_builder.go`
3. `ElementToComponent` - `internal/ui_toolkit/ui/components/tree_builder.go`
4. `NewContainerComponent` - `internal/ui_toolkit/ui/components/container.go`
5. `ContainerComponent` - `internal/ui_toolkit/ui/components/container.go`

### 4) Runtime Rebuild Path (`RuntimeRoot -> Element`)

Bar runtime exposes root reconstruction for runtime rendering updates.

1. `RuntimeRoot` - `internal/bar/runtime.go`
2. `RenderRoot` - `internal/bar/render.go`
3. `render` - `internal/bar/render.go`
4. `Window` - `internal/ui_toolkit/dsl/dsl.go`
5. `Element` - `internal/ui_toolkit/dsl/dsl.go`

### 5) Layout Core (`ComputeLayout -> computeMaxIntrinsicW`)

Core width calculation path through UI layout bridge into flex engine.

1. `ComputeLayout` - `internal/ui_toolkit/ui/layout.go`
2. `Compute` - `internal/ui_toolkit/flex/types.go`
3. `computeRowLines` - `internal/ui_toolkit/flex/types.go`
4. `computeLines` - `internal/ui_toolkit/flex/types.go`
5. `computeMaxIntrinsicW` - `internal/ui_toolkit/flex/types.go`

---

## Key Files by Task

Use this as a fast routing map for task-scoped context.

| Task | Load First |
| --- | --- |
| Startup wiring | `internal/bar/main.go`, `internal/bar/runtime.go`, `internal/bar/render.go`, `internal/ui_toolkit/dsl/dsl.go` |
| Render output changes | `internal/ui_toolkit/ui/bar.go`, `internal/ui_toolkit/ui/components/lifecycle_render.go`, `internal/ui_toolkit/ui/components/render_tree.go`, `internal/ui_toolkit/render/canvas_renderer.go` |
| Layout behavior | `internal/ui_toolkit/ui/layout.go`, `internal/ui_toolkit/flex/types.go`, `internal/ui_toolkit/ui/components/layout_bridge.go` |
| Runtime rebuild path | `internal/bar/runtime.go`, `internal/bar/render.go`, `internal/ui_toolkit/dsl/dsl.go`, `internal/ui_toolkit/ui/components/lifecycle_render.go` |
| Component materialization | `internal/ui_toolkit/ui/components/tree_builder.go`, `internal/ui_toolkit/ui/components/container.go`, `internal/ui_toolkit/ui/components/module_base.go`, `internal/ui_toolkit/dsl/dsl.go` |
| Module lifecycle | `internal/ui_toolkit/ui/components/runtime_types.go`, `internal/bar/components/types.go`, `internal/bar/runtime.go`, `internal/bar/components/shared/poller.go` |
| Event handling / input | `internal/ui_toolkit/ui/components/events.go`, `internal/ui_toolkit/ui/components/handlers.go`, `internal/ui_toolkit/ui/components/focus.go`, `internal/ui_toolkit/ui/components/runtime_types.go` |
| Traybar integration | `internal/bar/components/traybar/traybar.go`, `internal/bar/components/traybar/tray_process.go`, `internal/ui_toolkit/ui/components/runtime_types.go`, `docs/modules/traybar.md` |
| Workspace + WM integration | `internal/bar/components/workspace/workspace.go`, `internal/bar/components/wm/wm_manager.go`, `internal/bar/components/wm/wm_detect.go`, `internal/ui_toolkit/ui/components/runtime_types.go` |
| Component-specific logic | `internal/bar/components/<name>/*.go` (exclude `*_test.go` unless debugging) |

Load broader framework internals only if the task cannot be completed from these entry files.

## Architecture Edit Guardrails

These rules are hard constraints for any refactor or feature work:

- `internal/ui_toolkit` must not import `internal/bar` (dependency inversion).
- Keep backend-specific behavior behind `render.Driver`; do not bypass render abstractions.
- Register bar components via startup registry flow; avoid hardcoded ad hoc wiring.
- Keep image access through `AssetProvider` path to preserve backend fallback behavior.
- Keep tests colocated (`*_test.go`) even if context tooling excludes them by default.

## Architectural Rule: Interface-First Implementation

### Objective
Enforce Separation of Concerns (SoC) and Dependency Inversion. No module should depend on a concrete implementation from another domain/module.

### Constraints

1. **Contract Definition:** Every service, repository, or external adapter MUST have a corresponding Interface (or Type/Trait depending on the language).

2. **Dependency Inversion:** Modules must only import and reference the **Interface**, never the concrete **Class/Implementation**.

3. **Instantiation:** Concrete implementations must not be instantiated via the `new` keyword within consuming logic. Use Dependency Injection (DI) or Factory patterns.

4. **Naming Convention:** Interfaces should be prefixed with `I` (e.g., `IUserRepository`) or reside in a dedicated `types` or `contracts` directory.

### Enforcement Protocol for Agent

- Before writing any new logic, use `gitnexus.query_graph` to verify the dependency direction.

- If you detect a direct import of a concrete implementation, flag it as an "Architectural Violation."

- When refactoring, prioritize creating the Interface file before modifying the implementation.

---

## Mermaid Architecture Diagram

```mermaid
flowchart TD
    A["Entry\ninternal/bar/main.go"]

    subgraph BarRuntime["Bar Runtime"]
        B1["runtime.go\nBar.New / Start / Stop"]
        B2["render.go\nRenderRoot + module registry"]
        B3["components/*\nRuntime modules"]
    end

    subgraph DSL["DSL Layer"]
        D1["dsl.go\nWindow / Flex / Module / Element"]
    end

    subgraph UIComp["UI Components"]
        U1["tree_builder.go\nBuildComponentTree"]
        U2["app.go\nApp lifecycle"]
        U3["lifecycle_render.go\nRenderElementTree"]
    end

    subgraph Layout["Layout Engine"]
        L1["ui/layout.go\nComputeLayout"]
        L2["flex/types.go\nCompute + intrinsic sizing"]
    end

    subgraph Render["Render Backends"]
        R1["render/*\nCanvasRenderer + Driver"]
        R2["ui/framework_runtime.go\nruntime orchestration"]
    end

    A --> B1
    B1 --> B2
    B2 --> D1
    D1 --> U1
    U1 --> U3
    U3 --> U2
    U2 --> L1
    L1 --> L2
    U2 --> R1
    R2 --> R1
    B1 --> B3
    B3 --> U2
```

---

## Core Contracts

### Runtime Component Contract (`internal/ui_toolkit/ui/components/runtime_types.go`)
- `Render(ctx context.Context) (*RenderTree, error)`
- `Start(ctx context.Context, host ModuleHost) error`
- `Stop() error`
- `HandleEvent(ctx context.Context, ev UIEvent) bool`

Optional extensions:
- `Trigger(ctx context.Context, requestUpdate func())`
- `Configure(config interface{}) error`

### Module Host Contract
- `OpenConfig(path string) (io.ReadCloser, error)`
- `Subscribe(events ...HostEventType) <-chan HostEvent`
- `Schedule(d time.Duration, fn func())`
- `GetWindow() WindowHandle`
- `GetBarHeight() int`

These contracts are the decoupling seam between app-specific modules and the backend-agnostic UI toolkit runtime.
