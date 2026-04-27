# Plan: Remove newModule/ModuleFactory, rename module→component, ComponentDef + DSL-internal singleton instantiation

## Goal

Remove the manual factory pattern (`newModule`, `ModuleFactory`, `defaultModuleFactory`, `renderWithFactory`) from `apps/bar/render.go`. Instead:

- Each bar component package exports a `ComponentDef` value that describes itself (name + how to create an instance)
- `dsl.Component(def, props)` internally handles singleton caching — the first call creates the instance, subsequent calls reuse it
- No explicit registration step — instantiation IS registration

**Usage after refactor:**
```go
import "bar/components/cpu"

dsl.Component(cpu.CPU, map[string]any{"interval": "60s"})
dsl.Component(ram.RAM,  map[string]any{"interval": "2s"})
```

Where `cpu.CPU` is a `Def` struct exported by the cpu package, implementing the `ComponentDef` interface.

---

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│  ui_toolkit/ui/components/runtime_types.go                  │
│                                                             │
│  type ComponentDef interface {                              │
│      ComponentName() string                                 │
│      NewComponent() RuntimeComponent                        │
│  }                                                          │
└──────────────────────────┬──────────────────────────────────┘
                           │ implemented by each component's Def
                           │
  ┌────────────────────────┼──────────────────────────────────┐
  │ bar/components/cpu     │  bar/components/ram   ...        │
  │                        │                                  │
  │ type Def struct{}      │  type Def struct{}               │
  │ func (Def) CompName()  │  func (Def) CompName()           │
  │   string { return "cpu" }                                 │
  │ func (Def) NewComp()   │  func (Def) NewComp()            │
  │   RuntimeComponent {   │    RuntimeComponent {            │
  │     return New()       │      return New()                │
  │ }                      │  }                               │
  │                        │                                  │
  │ var CPU Def            │  var RAM Def                     │
  └────────┬───────────────┴──────────────┬───────────────────┘
           │                              │
           ▼                              ▼
  ┌────────────────────────────────────────────────────────────┐
  │  apps/bar/render.go                                       │
  │                                                           │
  │  dsl.Component(cpu.CPU, map[string]any{"interval":"60s"}) │
  │  dsl.Component(ram.RAM, map[string]any{"interval":"2s"})  │
  └──────────────────────────┬─────────────────────────────────┘
                             │
                             ▼
  ┌────────────────────────────────────────────────────────────┐
  │  ui_toolkit/dsl/dsl.go                                    │
  │                                                           │
  │  func Component(def ComponentDef, props) Element {        │
  │      // singleton cache (sync.Map internally)             │
  │      name := def.ComponentName()                          │
  │      inst := cache.LoadOrStore(name, def.NewComponent())  │
  │      props = Named(name, props)                           │
  │      props["_instance"] = inst                            │
  │      return Element{Type: "module", Props: props}         │
  │  }                                                        │
  └──────────────────────────┬─────────────────────────────────┘
                             │ _instance stored in props
              ┌──────────────┴──────────────┐
              ▼                              ▼
  ┌─────────────────────┐      ┌──────────────────────────────┐
  │ tree_builder.go     │      │ runtime.go                   │
  │                     │      │                              │
  │ reads _instance     │      │ collectComponents reads      │
  │ from props, passes  │      │ _instance from props,        │
  │ to NewModuleComp    │      │ uses for configure+start     │
  └─────────────────────┘      └──────────────────────────────┘
```

---

## STEP 1: Add `ComponentDef` interface to `ui_toolkit/ui/components/runtime_types.go`

**File:** `ui_toolkit/ui/components/runtime_types.go`

**Change:** Add this interface after the existing `ConfigurableRuntimeComponent` interface (around line 50):

```go
// ComponentDef describes how to create a component instance.
// Component packages export a value implementing this interface
// (e.g. var CPU Def where Def implements ComponentDef).
// Use with dsl.Component(def, props) — the DSL handles singleton caching.
type ComponentDef interface {
	// ComponentName returns the unique name of this component type (e.g. "cpu").
	ComponentName() string
	// NewComponent creates a new instance of this component.
	NewComponent() RuntimeComponent
}
```

---

## STEP 2: Update `ui_toolkit/dsl/dsl.go`

### Change 2.1 — Add `Component(def, props)` function with internal singleton cache

Add this function right AFTER the existing `func Module(...)` (around line 68):

```go
// componentInstances is the singleton cache for component instances.
// Keyed by component name. Populated lazily by Component().
var componentInstances sync.Map

// Component creates a DSL element for a component definition.
// The component instance is created lazily on first call and cached forever.
// Subsequent calls with the same component name reuse the cached instance.
//
// Usage: dsl.Component(cpu.CPU, map[string]any{"interval": "60s"})
func Component(def components.ComponentDef, props map[string]any) Element {
	name := def.ComponentName()
	props = Named(name, props)
	inst, _ := componentInstances.LoadOrStore(name, def.NewComponent())
	props["_instance"] = inst
	return Element{Type: "module", Props: props}
}
```

You also need to add `"sync"` to the imports at the top of the file if not already present.

### Change 2.2 — Remove `PropModuleInstance` constant

DELETE this line (currently line 16):
```go
	PropModuleInstance  = "moduleInstance"
```

### Change 2.3 — Stop setting moduleInstance in `Module()`

FIND:
```go
func Module(name string, props map[string]any, module components.RuntimeComponent) Element {
	props = Named(name, props)
	props[PropModuleInstance] = module
	return Element{Type: "module", Props: props}
}
```

REPLACE with:
```go
func Module(name string, props map[string]any, module components.RuntimeComponent) Element {
	props = Named(name, props)
	return Element{Type: "module", Props: props}
}
```

### Change 2.4 — Remove convenience functions and constants

DELETE these functions (they hardcode bar-specific component names and are no longer needed):

```
func Workspace(props map[string]any, module components.RuntimeComponent) Element
func CPU(props map[string]any, module components.RuntimeComponent) Element
func RAM(props map[string]any, module components.RuntimeComponent) Element
func Disk(props map[string]any, module components.RuntimeComponent) Element
func Battery(props map[string]any, module components.RuntimeComponent) Element
func Volume(props map[string]any, module components.RuntimeComponent) Element
func Microphone(props map[string]any, module components.RuntimeComponent) Element
func Datetime(props map[string]any, module components.RuntimeComponent) Element
func Traybar(props map[string]any, module components.RuntimeComponent) Element
func Space(props map[string]any, module components.RuntimeComponent) Element
```

DELETE these constants:
```go
	ComponentWorkspace  = "workspace"
	ComponentCPU        = "cpu"
	ComponentRAM        = "ram"
	ComponentDisk       = "disk"
	ComponentBattery    = "battery"
	ComponentVolume     = "volume"
	ComponentMicrophone = "microphone"
	ComponentDatetime   = "datetime"
	ComponentTraybar    = "traybar"
	componentSpace      = "space"
```

---

## STEP 3: Update `ui_toolkit/ui/components/tree_builder.go`

FIND (around line 78-84):
```go
	case "module":
		var runtimeModule RuntimeComponent
		if moduleInstance, ok := el.Props["moduleInstance"]; ok {
			runtimeModule, _ = moduleInstance.(RuntimeComponent)
		}
		return NewModuleComponent(el.Props, moduleOutputs, getModule, runtimeModule, el.Text)
```

REPLACE with:
```go
	case "module":
		var runtimeModule RuntimeComponent
		if inst, ok := el.Props["_instance"].(RuntimeComponent); ok {
			runtimeModule = inst
		}
		return NewModuleComponent(el.Props, moduleOutputs, getModule, runtimeModule, el.Text)
```

---

## STEP 4: Add `ComponentDef` to each bar component package

Each component package (cpu, ram, disk, battery, volume, microphone, datetime, traybar, workspace) needs a `Def` type and an exported variable.

### Template for each component — EXAMPLE: `apps/bar/components/cpu/cpu.go`

Add this at the **bottom** of the file (after all existing code):

```go
// Def implements uicomponent.ComponentDef so the DSL can instantiate this component.
type Def struct{}

func (Def) ComponentName() string              { return "cpu" }
func (Def) NewComponent() uicomponent.RuntimeComponent { return New() }

// CPU is the component definition used in DSL: dsl.Component(cpu.CPU, props).
var CPU Def
```

**IMPORTANT:** The `New()` function must be callable with no arguments. All current `New()` functions (cpu, ram, disk, etc.) accept variadic options or no args, so `New()` works. If any component's `New()` requires arguments, adjust it to work with zero args.

### Complete list of files to add the Def to:

| File | Name string | New() call | Exported var | DSL usage |
|------|------------|------------|--------------|-----------|
| `apps/bar/components/cpu/cpu.go` | `"cpu"` | `cpu.New()` | `var CPU Def` | `cpu.CPU` |
| `apps/bar/components/ram/ram.go` | `"ram"` | `ram.New()` | `var RAM Def` | `ram.RAM` |
| `apps/bar/components/disk/disk.go` | `"disk"` | `disk.New()` | `var Disk Def` | `disk.Disk` |
| `apps/bar/components/battery/battery.go` | `"battery"` | `battery.New()` | `var Battery Def` | `battery.Battery` |
| `apps/bar/components/volume/volume.go` | `"volume"` | `volume.New()` | `var Volume Def` | `volume.Volume` |
| `apps/bar/components/microphone/microphone.go` | `"microphone"` | `microphone.New()` | `var Microphone Def` | `microphone.Microphone` |
| `apps/bar/components/datetime/datetime.go` | `"datetime"` | `datetime.New()` | `var Datetime Def` | `datetime.Datetime` |
| `apps/bar/components/traybar/traybar.go` | `"traybar"` | `traybar.New()` | `var Traybar Def` | `traybar.Traybar` |
| `apps/bar/components/workspace/workspace.go` | `"workspace"` | `workspace.New()` | `var Workspace Def` | `workspace.Workspace` |

---

## STEP 5: Rename types in `apps/bar/components/types.go`

FIND:
```go
type Module = components.RuntimeComponent
```

REPLACE with:
```go
type Component = components.RuntimeComponent
```

FIND:
```go
type ConfigurableModule = components.ConfigurableRuntimeComponent
```

REPLACE with:
```go
type ConfigurableComponent = components.ConfigurableRuntimeComponent
```

---

## STEP 6: Rewrite `apps/bar/render.go`

**Completely replace the file.** Uses `dsl.Component(cpu.CPU, props)` — no factory code.

```go
package bar

import (
	"bar/components/battery"
	"bar/components/cpu"
	"bar/components/datetime"
	"bar/components/disk"
	"bar/components/microphone"
	module "bar/components"
	"bar/components/ram"
	"bar/components/traybar"
	"bar/components/volume"
	"bar/components/workspace"
	dsl "ui_toolkit/dsl"
	uicomponent "ui_toolkit/ui/components"
)

var traybarForceTake bool

type MonitorInfo struct {
	ID      string
	Name    string
	X       int
	Y       int
	Width   int
	Height  int
	Primary bool
	Scale   float64
}

var monitorInfos []MonitorInfo

func SetMonitorInfos(monitors []MonitorInfo) {
	monitorInfos = monitors
}

func SetTraybarForceTake(force bool) {
	traybarForceTake = force
}

func RenderRoot() dsl.Element {
	root, _ := render(nil)
	return root
}

func RenderRootForMonitor(monitorID string) dsl.Element {
	var monitor *MonitorInfo
	for _, m := range monitorInfos {
		if m.ID == monitorID {
			monitor = &m
			break
		}
	}
	if monitor == nil {
		monitor = &MonitorInfo{ID: monitorID}
	}
	root, _ := render(monitor)
	return root
}

func render(monitor *MonitorInfo) (dsl.Element, []string) {
	isPrimary := false
	monitorID := ""
	monitorX := 0
	monitorY := 0
	monitorWidth := 1920

	if monitor != nil {
		isPrimary = monitor.Primary
		monitorID = monitor.ID
		monitorX = monitor.X
		monitorY = monitor.Y
		monitorWidth = monitor.Width
	} else if len(monitorInfos) > 0 {
		for _, m := range monitorInfos {
			if m.Primary {
				monitorID = m.ID
				isPrimary = true
				monitorX = m.X
				monitorY = m.Y
				monitorWidth = m.Width
				break
			}
		}
		if monitorID == "" {
			monitorID = monitorInfos[0].ID
			isPrimary = monitorInfos[0].Primary
			monitorX = monitorInfos[0].X
			monitorY = monitorInfos[0].Y
			monitorWidth = monitorInfos[0].Width
		}
	}

	order := []string{"workspace", "cpu", "ram", "disk", "battery", "volume", "microphone", "datetime"}
	if isPrimary {
		order = append(order, "traybar")
	}

	centerComponents := []dsl.Element{
		dsl.Component(cpu.CPU, map[string]any{"interval": "60s"}),
		dsl.Component(ram.RAM, map[string]any{"interval": "2s"}),
		dsl.Component(disk.Disk, map[string]any{"interval": "30s"}),
		dsl.Component(battery.Battery, map[string]any{"interval": "30s"}),
		dsl.Component(volume.Volume, map[string]any{"interval": "2s"}),
		dsl.Component(microphone.Microphone, map[string]any{"interval": "2s"}),
		dsl.Component(datetime.Datetime, map[string]any{
			"interval": "1s",
			"style": map[string]any{
				"padding": [4]int{0, 5, 0, 5},
			},
		}),
	}

	if isPrimary {
		centerComponents = append(centerComponents, dsl.Component(traybar.Traybar, map[string]any{"interval": "1s"}))
	}

	root := dsl.Window(map[string]any{
		"title":        "my_bar",
		"width":        monitorWidth,
		"height":       30,
		"monitorID":    monitorID,
		"monitorX":     monitorX,
		"monitorY":     monitorY,
		"monitorWidth": monitorWidth,
		"style": map[string]any{
			"position":    "bottom",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
		},
	},
		dsl.Flex(map[string]any{"direction": "row", "justify": "space-between", "gap": 0},
			dsl.Component(workspace.Workspace, map[string]any{"interval": "1s"}),
			dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 0}, centerComponents...),
		),
	)

	return root, order
}

func toElementSpec(el dsl.Element) uicomponent.ElementSpec {
	out := uicomponent.ElementSpec{
		Type:  el.Type,
		Props: el.Props,
		Text:  el.Text,
	}
	if len(el.Children) > 0 {
		out.Children = make([]uicomponent.ElementSpec, 0, len(el.Children))
		for _, child := range el.Children {
			out.Children = append(out.Children, toElementSpec(child))
		}
	}
	return out
}
```

**Verify:** The file must NOT contain: `ModuleFactory`, `ModuleFactoryFunc`, `defaultModuleFactory`, `newModule`, `renderWithFactory`, `componentCreators`, `CreateComponent`, `uicomponent.NewComponentKind`, or any `func() interface{} { return ... }` factory closures.

---

## STEP 7: Update `apps/bar/runtime.go`

### Change 7.1 — Rename field in Bar struct

FIND:
```go
	modules        map[string]module.Module
```

REPLACE with:
```go
	components     map[string]module.Component
```

### Change 7.2 — Update `NewWithDeps`

FIND:
```go
func NewWithDeps(cfg *BarConfig, _ bool, _ bool, factory appFactory) *Bar {
	if cfg == nil {
		cfg = &BarConfig{}
	}
	root, moduleOrder := render()
	modules := collectRuntimeModules(root)
	if factory == nil {
		factory = defaultAppFactory
	}
	app := factory(root)
	b := &Bar{config: cfg, app: app, modules: modules, moduleOrder: moduleOrder, moduleHosts: make(map[string]runtimeModuleHost, len(moduleOrder))}
	app.SetModuleHostFactory(b.createModuleHost)
	return b
}
```

REPLACE with:
```go
func NewWithDeps(cfg *BarConfig, _ bool, _ bool, factory appFactory) *Bar {
	if cfg == nil {
		cfg = &BarConfig{}
	}
	root, moduleOrder := render(nil)
	components := collectComponents(root)
	configureComponentsForMonitor(components, nil)
	if factory == nil {
		factory = defaultAppFactory
	}
	app := factory(root)
	b := &Bar{config: cfg, app: app, components: components, moduleOrder: moduleOrder, moduleHosts: make(map[string]runtimeModuleHost, len(moduleOrder))}
	app.SetModuleHostFactory(b.createModuleHost)
	return b
}
```

### Change 7.3 — Update `NewForMonitorWithDeps`

FIND:
```go
func NewForMonitorWithDeps(monitorID string, cfg *BarConfig, _ bool, _ bool, factory appFactory) *Bar {
	if cfg == nil {
		cfg = &BarConfig{}
	}
	root, moduleOrder := renderForMonitor(monitorID)
	modules := collectRuntimeModules(root)
	if factory == nil {
		factory = defaultAppFactory
	}
	app := factory(root)
	b := &Bar{config: cfg, monitorID: monitorID, app: app, modules: modules, moduleOrder: moduleOrder, moduleHosts: make(map[string]runtimeModuleHost, len(moduleOrder))}
	app.SetModuleHostFactory(b.createModuleHost)
	return b
}
```

REPLACE with:
```go
func NewForMonitorWithDeps(monitorID string, cfg *BarConfig, _ bool, _ bool, factory appFactory) *Bar {
	if cfg == nil {
		cfg = &BarConfig{}
	}
	monitor := getMonitorInfo(monitorID)
	root, moduleOrder := render(monitor)
	components := collectComponents(root)
	configureComponentsForMonitor(components, monitor)
	if factory == nil {
		factory = defaultAppFactory
	}
	app := factory(root)
	b := &Bar{config: cfg, monitorID: monitorID, app: app, components: components, moduleOrder: moduleOrder, moduleHosts: make(map[string]runtimeModuleHost, len(moduleOrder))}
	app.SetModuleHostFactory(b.createModuleHost)
	return b
}
```

### Change 7.4 — Delete old `renderForMonitor` wrapper

FIND and DELETE:
```go
func renderForMonitor(monitorID string) (dsl.Element, []string) {
	return renderWithFactory(defaultModuleFactory, getMonitorInfo(monitorID))
}
```

### Change 7.5 — Update `getModule`

FIND:
```go
func (b *Bar) getModule(name string) uicomponent.RuntimeComponent {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.modules == nil {
		return nil
	}
	return b.modules[name]
}
```

REPLACE with:
```go
func (b *Bar) getModule(name string) uicomponent.RuntimeComponent {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.components == nil {
		return nil
	}
	return b.components[name]
}
```

### Change 7.6 — Replace `collectRuntimeModules` with `collectComponents` (reads `_instance` from DSL props)

FIND and DELETE the entire `collectRuntimeModules` function.

ADD these two new functions in its place:

```go
// collectComponents walks the DSL tree, finds all "module" elements,
// and extracts their singleton instances from props (set by dsl.Component).
func collectComponents(root dsl.Element) map[string]module.Component {
	components := make(map[string]module.Component)
	var visit func(dsl.Element)
	visit = func(el dsl.Element) {
		if el.Type == "module" && el.Props != nil {
			name, _ := el.Props["name"].(string)
			if name != "" {
				if _, exists := components[name]; !exists {
					if inst, ok := el.Props["_instance"].(module.Component); ok && inst != nil {
						components[name] = inst
					}
				}
			}
		}
		for _, child := range el.Children {
			visit(child)
		}
	}
	visit(root)
	return components
}

// configureComponentsForMonitor applies monitor-specific configuration to
// workspace and traybar components after they are collected.
func configureComponentsForMonitor(components map[string]module.Component, monitor *MonitorInfo) {
	if monitor == nil {
		return
	}

	// Configure workspace with monitor ID
	if ws, ok := components["workspace"]; ok {
		if configurable, ok := ws.(module.ConfigurableComponent); ok {
			type wsCfg struct {
				MonitorID string
			}
			_ = configurable.Configure(wsCfg{MonitorID: monitor.ID})
		}
	}

	// Configure traybar with monitor info
	if tb, ok := components["traybar"]; ok {
		if configurable, ok := tb.(interface{ Configure(interface{}) error }); ok {
			tbCfg := struct {
				forceTake bool
				monitorID string
				isPrimary bool
			}{
				forceTake: traybarForceTake,
				monitorID: monitor.ID,
				isPrimary: monitor.Primary,
			}
			_ = configurable.Configure(tbCfg)
		}
	}
}
```

### Change 7.7 — Check for remaining `b.modules` or `dsl.PropModuleInstance`

- Replace any `b.modules` → `b.components`
- Ensure `dsl.PropModuleInstance` appears nowhere in the file

---

## STEP 8: Rename `module.Module` → `module.Component` in all bar component files

Perform TWO find-and-replace operations in EVERY `.go` file under `apps/bar/components/`:

**Find-replace 1:** `module.Module` → `module.Component`
**Find-replace 2:** `module.ConfigurableModule` → `module.ConfigurableComponent`

**DO NOT change:** `module.ModuleHost`, `module.RenderTree`, `module.Node`, `module.Style`, etc. — only the type aliases being renamed.

### Complete list of files to update:

```
apps/bar/components/types.go
apps/bar/components/types_test.go
apps/bar/components/battery/battery.go
apps/bar/components/cpu/cpu.go
apps/bar/components/datetime/datetime.go
apps/bar/components/datetime/datetime_test.go
apps/bar/components/disk/disk.go
apps/bar/components/microphone/microphone.go
apps/bar/components/ram/ram.go
apps/bar/components/shared/config.go
apps/bar/components/shared/config_test.go
apps/bar/components/shared/render.go
apps/bar/components/shared/color_hex.go
apps/bar/components/testing/mock_host.go
apps/bar/components/traybar/traybar.go
apps/bar/components/traybar/traybar_test.go
apps/bar/components/traybar/traybar_deps_test.go
apps/bar/components/traybar/traybar_visible_test.go
apps/bar/components/volume/volume.go
apps/bar/components/workspace/workspace.go
apps/bar/components/workspace/workspace_test.go
apps/bar/components/workspace/button_component.go
```

---

## STEP 9: Remove deleted DSL aliases from `ui_toolkit/ui/layout.go`

**File:** `ui_toolkit/ui/layout.go`

DELETE these lines (they re-export the now-deleted dsl convenience functions):
```go
	Workspace  = dsl.Workspace
	CPU        = dsl.CPU
	RAM        = dsl.RAM
	Disk       = dsl.Disk
	Battery    = dsl.Battery
	Volume     = dsl.Volume
	Microphone = dsl.Microphone
	Datetime   = dsl.Datetime
	Traybar    = dsl.Traybar
	Space      = dsl.Space
```

---

## STEP 10: Build and test

```bash
cd /mnt/6e55b6e6-2f8f-4cf8-9f04-e2e2cfb28569/home/code/personal/my_bar
go build ./...
go test ./apps/bar/...
```

### Expected errors and fixes:

| Error | Fix |
|-------|-----|
| `undefined: module.Module` | File missed the find-replace. Apply `module.Module`→`module.Component`. |
| `undefined: dsl.PropModuleInstance` | Still referenced somewhere. Search and remove. |
| `undefined: renderWithFactory` / `newModule` | `runtime.go` still references these. Check STEP 7 changes applied correctly. |
| `undefined: dsl.Workspace` etc. | A file still uses `dsl.CPU(...)` etc. Use `dsl.Component(cpu.CPU, ...)` instead. |
| `cpu.CPU undefined` | The `CPU` var wasn't added to the cpu package. Apply STEP 4 template. |
| `New() requires args` | A component's `New()` function requires arguments. Make it accept zero args (use variadic options or defaults). |
| `_instance` not found in props | `tree_builder.go` or `runtime.go` expects `_instance` but the element wasn't created via `dsl.Component()`. |

---

## Summary of what was removed

| Removed | From file |
|---------|-----------|
| `ModuleFactory` interface + `ModuleFactoryFunc` type | `apps/bar/render.go` |
| `defaultModuleFactory` variable | `apps/bar/render.go` |
| `newModule()` function | `apps/bar/render.go` |
| `renderWithFactory()` function | `apps/bar/render.go` |
| `renderForMonitor()` wrapper | `apps/bar/runtime.go` |
| `collectRuntimeModules()` | `apps/bar/runtime.go` |
| `dsl.PropModuleInstance` constant | `ui_toolkit/dsl/dsl.go` |
| `dsl.Workspace/CPU/RAM/...` convenience funcs | `ui_toolkit/dsl/dsl.go` |
| `dsl.ComponentWorkspace/...` constants | `ui_toolkit/dsl/dsl.go` |
| `module.Module` type alias | `apps/bar/components/types.go` |
| `module.ConfigurableModule` type alias | `apps/bar/components/types.go` |
| `moduleInstance` extraction from props | `ui_toolkit/ui/components/tree_builder.go` |
| `Workspace/CPU/RAM/...` re-export aliases | `ui_toolkit/ui/layout.go` |

## Summary of what was added

| Added | In file |
|-------|---------|
| `ComponentDef` interface (`ComponentName()`, `NewComponent()`) | `ui_toolkit/ui/components/runtime_types.go` |
| `dsl.Component(def, props)` with internal `sync.Map` singleton cache | `ui_toolkit/dsl/dsl.go` |
| `module.Component` type alias | `apps/bar/components/types.go` |
| `module.ConfigurableComponent` type alias | `apps/bar/components/types.go` |
| `Def` struct + `CPU`/`RAM`/... var in each component package | 9 files under `apps/bar/components/*/` |
| `collectComponents()` (reads `_instance` from DSL props) | `apps/bar/runtime.go` |
| `configureComponentsForMonitor()` | `apps/bar/runtime.go` |
| `Bar.components` field (renamed from `modules`) | `apps/bar/runtime.go` |

## Execution order

1. **STEP 1** — Add `ComponentDef` interface to `runtime_types.go`
2. **STEP 2** — Update `dsl/dsl.go` (add `Component()`, remove `PropModuleInstance`, remove convenience funcs/constants)
3. **STEP 3** — Update `tree_builder.go` (read `_instance` from props)
4. **STEP 4** — Add `Def` struct + exported var to each of the 9 component packages
5. **STEP 5** — Rename types in `types.go`
6. **STEP 6** — Rewrite `render.go` completely
7. **STEP 7** — Update `runtime.go` (rename field, delete old functions, add new ones)
8. **STEP 8** — Find-replace `module.Module`→`module.Component` in all component files
9. **STEP 9** — Remove deleted DSL aliases from `layout.go`
10. **STEP 10** — Build and test
