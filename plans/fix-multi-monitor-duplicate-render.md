# Plan: Fix Multi-Monitor Duplicate/Repetitive Component Rendering

## Problem

When running `my_bar` on a multi-monitor setup, one monitor renders correctly
but the other monitor shows repetitive component groups:
```
workspace, cpu, ram, disk, battery, volume, microphone, datetime
```
all rendered in a flat row instead of following the DSL's `space-between`
layout (workspace left, center modules right).

## Root Cause

The bug is in `barGeometryForPosition` in `ui_toolkit/displayer/x11/main.go`.
It calculates the bar's Y position using the **total X screen height** instead
of the **per-monitor height**:

```go
// ui_toolkit/displayer/x11/main.go:barGeometryForPosition
func barGeometryForPosition(screen *xproto.ScreenInfo, opts BarOptions) (x, y, width, height int) {
    ...
    screenH := 1080
    if screen != nil {
        if screen.HeightInPixels > 0 {
            screenH = int(screen.HeightInPixels)  // TOTAL screen height, not per-monitor!
        }
    }

    // Bug: uses screenH instead of per-monitor height
    if opts.Position == PositionBottom {
        y = monY + screenH - height  // WRONG for multi-monitor
    }
    ...
}
```

For a dual-monitor setup with monitors stacked vertically:
- Monitor 1 (primary): X=0, Y=0, 1920×1080
- Monitor 2: X=0, Y=1080, 1920×1080
- Total X screen: 1920×2160

Results:
- Bar 1 (for monitor 1): `y = 0 + 2160 - 30 = 2130` → lands on **Monitor 2**
- Bar 2 (for monitor 2): `y = 1080 + 2160 - 30 = 3210` → off-screen

Both bars end up on monitor 2 (or one overlaps the other), causing the
repetitive/overlapping appearance.

## Contributing Issues

1. **`BarOptions` missing `MonitorHeight`**: The struct lacks a `MonitorHeight`
   field, forcing `barGeometryForPosition` to use global screen dimensions.

2. **`RenderRootForMonitor` never-nil fallback** (`apps/bar/render.go`):
   Creates `&MonitorInfo{ID: monitorID}` with `Width=0` when monitor not found.
   Should return nil or a valid zero-value that falls through to the else-if.

3. **Loop variable address bugs** (`getMonitorInfo`, `RenderRootForMonitor`):
   `&m` takes address of range variable — a Go anti-pattern. While currently
   functional (immediate break/return), it should use index-based access:
   `&monitorInfos[i]`.

## Fix Plan

### Step 1: Add `MonitorHeight` to `BarOptions`

**File:** `ui_toolkit/displayer/backend.go`

Add `MonitorHeight int` field to `BarOptions`.

### Step 2: Pass `MonitorHeight` from the style

**File:** `ui_toolkit/ui/framework_runtime.go` — `NewFrameworkRuntime`

Add `style.MonitorHeight` to `BarOptions` when creating the surface.
The height comes from the DSL Window element's monitorHeight prop or style.

### Step 3: Fix `barGeometryForPosition`

**File:** `ui_toolkit/displayer/x11/main.go`

Use `opts.MonitorHeight` (or derived per-monitor height) instead of
`screen.HeightInPixels` (total screen height) for Y-position calculation.

```go
monH := opts.MonitorHeight
if monH <= 0 {
    monH = screenH  // fallback for single-monitor or unset
}
y = monY + monH - height
```

### Step 4: Pass `MonitorHeight` from DSL Window to style

**File:** `ui_toolkit/ui/framework_runtime.go`

Add `applyRootRuntimeStyle` handling for a `monitorHeight` property.
The `renderWithFactory` in `apps/bar/render.go` should set `monitorHeight`
on the Window element. Since `MonitorInfo` already has `Height`, just
add it to the Window props.

### Step 5: Fix loop variable address bugs

**File:** `apps/bar/render.go` — `getMonitorInfo` and `RenderRootForMonitor`

Use index-based access instead of `&m`:

```go
for i := range monitorInfos {
    if monitorInfos[i].ID == monitorID {
        return &monitorInfos[i]
    }
}
```

### Step 6: Fix never-nil monitor in `RenderRootForMonitor`

**File:** `apps/bar/render.go`

Instead of creating `&MonitorInfo{ID: monitorID}` as default (which masks
nil checks in `renderWithFactory`), keep it nil when not found:

```go
func RenderRootForMonitor(monitorID string) dsl.Element {
    var monitor *MonitorInfo
    for i := range monitorInfos {
        if monitorInfos[i].ID == monitorID {
            monitor = &monitorInfos[i]
            break
        }
    }
    root, _ := renderWithFactory(defaultModuleFactory, monitor)
    return root
}
```

This way `renderWithFactory` will fall through to its `else if len(monitorInfos) > 0`
branch and pick the primary monitor, or use sensible defaults.

## Verification

After fixes:
1. Run `go build ./apps/bar/cmd/` to verify compilation
2. Launch on multi-monitor setup — each monitor should show its own bar
   with correct workspace-left / center-modules-right layout
3. Test with side-by-side and stacked monitor configurations
