# Plan: i3 Workspace Module — Show Only Workspaces on Current Monitor

## Problem

The workspace module renders **all** workspaces from all monitors on every bar instance. It should only show workspaces assigned to the monitor the bar is running on.

## Root Cause Analysis

The i3 IPC `get_workspaces` command returns a JSON array where each workspace has an `output` field (e.g. `"DP-1"`, `"HDMI-0"`) indicating which monitor the workspace is on. This field is **not being parsed** in the i3 adapter.

Relevant files:
| File | Role |
|------|------|
| `apps/bar/components/wm/wm_manager.go` | Defines `Workspace` struct — missing `Output` field |
| `apps/bar/components/wm/wm_i3.go:GetWorkspaces()` | Parses i3 IPC response — does not read `output` |
| `apps/bar/components/workspace/workspace.go:Render()` | Calls `GetWorkspaces()`, renders ALL workspaces |
| `apps/bar/components/workspace/workspace.go:renderWorkspaceItems()` | No filtering by monitor |
| `apps/bar/render.go:renderWithFactory()` | Already receives `*MonitorInfo` but doesn't pass it to workspace module |

## Architecture Constraint

Per `ARCHITECTURE.md`: `ui_toolkit` must not import `bar`. All changes stay within `apps/bar/`.

---

## Implementation Steps

### Step 1 — Add `Output` field to `Workspace` struct

**File:** `apps/bar/components/wm/wm_manager.go`

Add `Output string` to the `Workspace` struct:

```go
type Workspace struct {
    ID      string
    Name    string
    Visible bool
    Urgent  bool
    Output  string  // <-- ADD: monitor/output name (e.g. "DP-1", "HDMI-0")
}
```

### Step 2 — Parse `output` from i3 IPC response

**File:** `apps/bar/components/wm/wm_i3.go`

In `GetWorkspaces()`, add `Output string` to the anonymous struct used for JSON unmarshaling, and populate `result[idx].Output`:

```go
var workspaces []struct {
    Num     int    `json:"num"`
    Name    string `json:"name"`
    Visible bool   `json:"visible"`
    Focused bool   `json:"focused"`
    Urgent  bool   `json:"urgent"`
    Output  string `json:"output"`   // <-- ADD
}

// In the loop:
result[idx] = Workspace{
    ID:      fmt.Sprintf("%d", ws.Num),
    Name:    ws.Name,
    Visible: ws.Visible,
    Urgent:  ws.Urgent,
    Output:  ws.Output,              // <-- ADD
}
```

### Step 3 — Accept monitor output name in workspace module config

**File:** `apps/bar/components/workspace/config.go`

Add `MonitorOutput string` to `componentConfig`:

```go
type componentConfig struct {
    Style         WorkspaceStyleConfig
    Segment       shared.SegmentConfig
    MonitorOutput string  // <-- ADD: e.g. "DP-1"
}
```

### Step 4 — Store monitor output in WorkspaceModule

**File:** `apps/bar/components/workspace/workspace.go`

Add `monitorOutput string` field to `WorkspaceModule` struct:

```go
type WorkspaceModule struct {
    wmType        wm.WMType
    wm            wm.WindowManager
    host          module.ModuleHost
    mu            sync.RWMutex
    stopChan      chan struct{}
    style         WorkspaceStyleConfig
    segment       shared.SegmentConfig
    buttons       map[string]*WorkspaceButtonComponent
    monitorOutput string  // <-- ADD
}
```

### Step 5 — Store `MonitorOutput` in `Configure()`

**File:** `apps/bar/components/workspace/workspace.go`

In `Configure()`, store `wsCfg.MonitorOutput`:

```go
func (m *WorkspaceModule) Configure(cfg interface{}) error {
    wsCfg, ok := cfg.(componentConfig)
    if !ok {
        return nil
    }

    m.mu.Lock()
    defer m.mu.Unlock()
    m.style = wsCfg.Style
    m.segment = wsCfg.Segment
    m.monitorOutput = wsCfg.MonitorOutput  // <-- ADD
    return nil
}
```

### Step 6 — Filter workspaces by monitor output

**File:** `apps/bar/components/workspace/workspace.go`

In `renderWorkspaceItems()`, filter the workspaces list before iterating. Replace:

```go
func (m *WorkspaceModule) renderWorkspaceItems(ctx context.Context, workspaces []wm.Workspace) []*module.Node {
    m.mu.Lock()
```

With:

```go
func (m *WorkspaceModule) renderWorkspaceItems(ctx context.Context, workspaces []wm.Workspace) []*module.Node {
    m.mu.Lock()

    // Filter to only show workspaces on this monitor
    monitorOutput := m.monitorOutput
    if monitorOutput != "" {
        filtered := make([]wm.Workspace, 0, len(workspaces))
        for _, ws := range workspaces {
            if ws.Output == monitorOutput {
                filtered = append(filtered, ws)
            }
        }
        workspaces = filtered
    }
    // (rest of method unchanged)
```

### Step 7 — Pass monitor output from render to workspace module

**File:** `apps/bar/render.go`

In `renderWithFactory()`, after creating `workspaceModule`, configure it with the monitor output. The `monitor` parameter already contains the monitor `Name` (which is the xrandr output name like `"DP-1"`). Add after line where `workspaceModule` is created:

```go
workspaceModule := newModule(moduleFactory, "workspace")

// Pass monitor output name to workspace module so it filters workspaces
if monitor != nil && monitor.Name != "" {
    if configurable, ok := workspaceModule.(interface{ Configure(interface{}) }); ok {
        configurable.Configure(workspace.ComponentConfig{
            MonitorOutput: monitor.Name,
        })
    }
}
```

Wait — `componentConfig` is unexported. Need to export it or add a setter.

### Step 8 — Export componentConfig or add a setter method

**File:** `apps/bar/components/workspace/config.go`

Rename `componentConfig` to `ComponentConfig` (export it):

```go
type ComponentConfig struct {   // was: componentConfig
    Style         WorkspaceStyleConfig
    Segment       shared.SegmentConfig
    MonitorOutput string
}
```

### Step 9 — Update all references from `componentConfig` to `ComponentConfig`

**File:** `apps/bar/components/workspace/config.go`

Update `defaultConfig()` return type:

```go
func defaultConfig() ComponentConfig {
    return ComponentConfig{
```

**File:** `apps/bar/components/workspace/workspace.go`

Update `Configure()`:

```go
func (m *WorkspaceModule) Configure(cfg interface{}) error {
    wsCfg, ok := cfg.(ComponentConfig)   // was: componentConfig
```

### Step 10 — Wire monitor output in render

**File:** `apps/bar/render.go`

Add the import for the workspace package:

```go
import (
    // ... existing imports ...
    "bar/components/workspace"
)
```

Then after `workspaceModule` is created, configure it:

```go
workspaceModule := newModule(moduleFactory, "workspace")

if monitor != nil && monitor.Name != "" {
    if configurable, ok := workspaceModule.(interface{ Configure(interface{}) }); ok {
        configurable.Configure(workspace.ComponentConfig{
            MonitorOutput: monitor.Name,
        })
    }
}
```

---

## Summary of Files Changed

| # | File | Change |
|---|------|--------|
| 1 | `apps/bar/components/wm/wm_manager.go` | Add `Output` field to `Workspace` struct |
| 2 | `apps/bar/components/wm/wm_i3.go` | Parse `output` from i3 IPC JSON |
| 3 | `apps/bar/components/workspace/config.go` | Export `componentConfig` → `ComponentConfig`, add `MonitorOutput` |
| 4 | `apps/bar/components/workspace/workspace.go` | Add `monitorOutput` field, store in `Configure()`, filter in `renderWorkspaceItems()` |
| 5 | `apps/bar/render.go` | Pass monitor name to workspace module via `Configure()` |

## Edge Cases Handled

- **Empty monitorOutput**: if not configured, shows ALL workspaces (backward compatible — also covers generic WM)
- **i3 not running**: workspace module shows "No WM" as before
- **Monitor name mismatch**: workspaces not matching the current monitor are simply filtered out; if none match, bar shows nothing (intentional — correct behavior)
- **Single monitor**: `monitor.Name` matches the only output, all workspaces shown (unchanged behavior)
- **Generic WM adapter**: `GetWorkspaces()` returns empty slice, filtering is a no-op

## Testing

After implementation, verify by:
1. `cd apps/bar && go build ./...` — must compile
2. `cd apps/bar && go test ./components/workspace/...` — existing tests must pass
3. `cd apps/bar && go test ./components/wm/...` — existing tests must pass
4. Run the bar in a multi-monitor i3 setup and confirm each bar only shows its own monitor's workspaces
