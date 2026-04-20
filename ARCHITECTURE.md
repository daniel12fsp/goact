# Architecture Documentation

## Overview

This is **my_bar**, a Go-based system bar (status bar) application with a custom UI toolkit. The codebase implements a complete bar application with:

- A flexbox-based layout engine
- A DSL (Domain Specific Language) for declarative UI definition
- Component-based rendering with lifecycle management
- X11 display support

**Stats:** 150 files, 3803 symbols, 7811 relationships, 184 functional areas, 194 execution flows.

---

## Functional Areas

| Area | Symbols | Cohesion | Description |
|------|---------|----------|-----------|
| **Traybar** | 65 | 0.91 | UI toolkit core - window creation, event handling |
| **Flex** | 57 | 0.97 | Flexbox layout algorithm implementation |
| **Render** | 46 | 0.95 | Canvas rendering, text measurement, icons |
| **Bar** | 39 | 0.91 | Bar core - runtime, module management |
| **Dsl** | 31 | 0.81 | Domain-specific language for UI definition |
| **Components** | 22 | 0.88 | Reusable UI components (button, text, container) |
| **Config** | 10 | 0.95 | Configuration validation and theme handling |

---

## Key Execution Flows

### 1. Main Startup Flow (`Main → Element`)
**Path:** `main.go` → `runtime.go:New` → `render.go:render` → `dsl.go:Window` → `dsl.go:Element`

```
1. main (main.go:57)
2. New (internal/bar/runtime.go:67)
3. render (internal/bar/render.go:12)
4. Window (internal/ui_toolkit/dsl/dsl.go:29)
5. Element (internal/ui_toolkit/dsl/dsl.go:?)
```

This is the primary startup flow. The application:
1. Parses command-line flags and acquires instance lock
2. Creates a new Bar runtime with configuration
3. Renders the UI tree via the DSL
4. Creates Window/Element nodes
5. Initializes the framework runtime for event handling

### 2. Rendering Flow (`RenderBar → App`)
**Path:** `bar.go:RenderBar` → `bar.go:RenderBarWithModulesAndTheme` → `lifecycle_render.go:RenderElementTree` → `app.go:NewApp` → `app.go:App`

```
1. RenderBar (internal/ui_toolkit/ui/bar.go:?)
2. RenderBarWithModulesAndTheme (internal/ui_toolkit/ui/bar.go:?)
3. RenderElementTree (internal/ui_toolkit/ui/components/lifecycle_render.go:?)
4. NewApp (internal/ui_toolkit/ui/components/app.go:?)
5. App (internal/ui_toolkit/ui/components/app.go:?)
```

Converts the DSL-element tree into actual rendering primitives and creates the App component for display.

### 3. Component Tree Building (`BuildComponentTree → ContainerComponent`)
**Path:** `tree_builder.go:BuildComponentTree` → `tree_builder.go:buildComponentTree` → `tree_builder.go:ElementToComponent` → `container.go:NewContainerComponent` → `container.go:ContainerComponent`

```
1. BuildComponentTree (internal/ui_toolkit/ui/components/tree_builder.go:?)
2. buildComponentTree (internal/ui_toolkit/ui/components/tree_builder.go:?)
3. ElementToComponent (internal/ui_toolkit/ui/components/tree_builder.go:?)
4. NewContainerComponent (internal/ui_toolkit/ui/components/container.go:?)
5. ContainerComponent (internal/ui_toolkit/ui/components/container.go:?)
```

Transforms the declarative DSL element tree into runtime Component objects with proper parent-child relationships.

### 4. Layout Computation (`ComputeLayoutRecursive → MeasureTreeWidth`)
**Path:** `layout.go:computeLayoutRecursive` → `layout.go:computeFlexLayout` → `layout.go:estimateElementSize` → `layout.go:estimateTreeWidth` → `layout.go:measureTreeWidth`

```
1. computeLayoutRecursive (internal/ui_toolkit/ui/layout.go:?)
2. computeFlexLayout (internal/ui_toolkit/ui/layout.go:?)
3. estimateElementSize (internal/ui_toolkit/ui/layout.go:?)
4. estimateTreeWidth (internal/ui_toolkit/ui/layout.go:?)
5. measureTreeWidth (internal/ui_toolkit/ui/layout.go:?)
```

Recursive flexbox layout algorithm that measures tree width and computes element positions based on flex properties (justify-content, align-items, flex-wrap, etc.).

### 5. Runtime Rendering (`RuntimeRoot → Element`)
**Path:** `runtime.go:RuntimeRoot` → `render.go:RenderRoot` → `render.go:render` → `dsl.go:Window` → `dsl.go:Element`

```
1. RuntimeRoot (internal/bar/runtime.go:?)
2. RenderRoot (internal/bar/render.go:8)
3. render (internal/bar/render.go:12)
4. Window (internal/ui_toolkit/dsl/dsl.go:29)
5. Element (internal/ui_toolkit/dsl/dsl.go:?)
```

Alternative rendering entry point for re-rendering during runtime updates.

---

## Architecture Diagram

```mermaid
flowchart TD
    subgraph Entry
        A["main.go<br/>Entry Point"]
    end

    subgraph Core["Bar Core (39 symbols)"]
        B["runtime.go<br/>Bar Runtime"]
        C["render.go<br/>Render Root"]
    end

    subgraph Dsl["DSL (31 symbols)"]
        D["dsl.go<br/>Window/Flex/Text"]
    end

    subgraph Components["Components (22 symbols)"]
        E["tree_builder.go<br/>BuildComponentTree"]
        F["container.go<br/>ContainerComponent"]
        G["text_button.go<br/>TextComponent"]
        H["app.go<br/>App"]
    end

    subgraph Flexbox["Flex Layout (57 symbols)"]
        I["layout.go<br/>computeLayoutRecursive"]
        J["layout.go<br/>computeFlexLayout"]
    end

    subgraph Rendering["Render (46 symbols)"]
        K["bar.go<br/>RenderBar"]
        L["canvas_renderer.go<br/>Canvas Render"]
        M["lifecycle_render.go<br/>RenderElementTree"]
    end

    subgraph Config["Config (10 symbols)"]
        N["config.go<br/>Config"]
        O["validate.go<br/>Validation"]
    end

    A -->|1. Start| B
    B -->|2. New Runtime| C
    C -->|3. Render| D
    D -->|4. DSL Tree| E
    E -->|5. Build Tree| F
    E -->|5. Build Tree| G
    F -->|6. Layout| I
    G -->|6. Layout| I
    I -->|7. Flex Compute| J
    J -->|8. Positions| K
    K -->|9. Render| M
    M -->|10. Create App| H
    H -->|11. Display| L
    B --> N
    N --> O
```

---

## Module Dependencies

```
main.go
├── internal/bar/runtime.go      ← Bar runtime initialization
├── internal/bar/render.go         ← Render tree creation
├── internal/config/config.go     ← Configuration
├── internal/log/log.go        ← Logging
├── internal/bar/instance_lock.go   ← System utilities (instance lock)
└── internal/ui_toolkit/ui/    ← UI Framework

internal/ui_toolkit/
├── dsl/dsl.go               ← DSL (Window, Flex, Text, etc.)
├── ui/
│   ├── bar.go              ← RenderBar entry
│   ├── renderer.go         ← Window creation
│   ├── layout.go         ← Flexbox layout
│   └── components/       ← Component implementations
│       ├── container.go
│       ├── text_button.go
│       ├── app.go
│       ├── tree_builder.go
│       └── lifecycle_render.go
└── render/
    ├── canvas_renderer.go
    ├── canvas.go
    └── font.go
```

---

## Key Interfaces

### `bar.Runtime`
- `Start(ctx context.Context) error` - Start all modules
- `Stop()` - Stop all modules
- `Render(ctx context.Context) (*Element, error)` - Render the UI tree

### `dsl.Window` / `dsl.Flex` / `dsl.Text`
Declarative DSL elements for building UI.

### `Component` interface
- `Render() interface{}` - Render to canvas
- `Trigger(evt interface{}) bool` - Handle events
- `Measure(width int) (int, int)` - Measure for layout

### Layout Engine
- `computeLayoutRecursive()` - Main layout entry
- `computeFlexLayout()` - Flexbox algorithm
- `estimateTreeWidth()` - Width measurement