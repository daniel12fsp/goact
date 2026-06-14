# Dashboard Demo — Implementation Plan

## Goal

System dashboard with 4 independent panels (CPU, Memory, Disk, Network), each owning a polling goroutine. Stresses per-component goroutine lifecycle, concurrent signal writes, and dynamic rect-based visualization.

## Framework Gaps Required (dependencies for this demo)

| Gap | Implementation |
|-----|---------------|
| `Renderer` interface in `ui/` | `type Renderer interface { RenderNode() *Node }` — lets generic structs be children of Row/Col |
| `signal.Set` during `Track` logs warning | Guard in `Signal.Set()` — if inside `Tracker.Track()` scope, log warning |
| `Lifecycle` interface in `core/` | `type Lifecycle interface { Mount(ctx context.Context) error; Unmount() }` |
| `Converter` stateful in `ui/` | `ui.Convert` becomes method on `Converter` struct tracking mounted identity set across frames |
| `DrawOp.Clip Rect` in `core/` or `layout/` | Clip rect field on `DrawOp`; layout propagates intersected clip rects |
| `ScrollView` in `components/` | Wraps child content, owns `*signal.Signal[int]` offset, applies clip rect, dispatches wheel events |
| `ScrollBar` in `components/` | Reads offset + content/viewport height from ScrollView's signal, writes back via `signal.Set` on drag/click |

## New Packages

```
components/           — framework-provided composable components
components/doc.go
components/scroll_view.go
components/scroll_view_test.go
components/scroll_bar.go
components/scroll_bar_test.go
```

## App Structure

```
apps/dashboard/
apps/dashboard/main.go
apps/dashboard/app/
apps/dashboard/app/dashboard.go          — Dashboard screen (AppDefinition)
apps/dashboard/app/dashboard_test.go     — unit tests
apps/dashboard/app/dashboard_integration_test.go
apps/dashboard/app/panel_cpu.go          — CPU panel component
apps/dashboard/app/panel_memory.go       — Memory panel component
apps/dashboard/app/panel_disk.go         — Disk panel component
apps/dashboard/app/panel_network.go      — Network panel component
apps/dashboard/app/services.go           — data source interfaces + /proc implementations
apps/dashboard/app/services_test.go      — fake services for testing
apps/dashboard/app/doc.go
```

## Interfaces

### `Lifecycle` (new in `core/launch.go`)

```go
type Lifecycle interface {
    Mount(ctx context.Context) error
    Unmount()
}
```

### `Renderer` (new in `ui/node.go` or `ui/elements.go`)

```go
type Renderer interface {
    RenderNode() *Node
}
```

`Row`/`Col` `flexNode` adds `case Renderer:` to child type switch.

### Panel component contract (dashboard-internal)

Each panel implements:

```go
type DashboardPanel interface {
    core.Target
    core.Lifecycle
    Render() *ui.Node
}
```

### Data services

```go
type CPUService interface {
    CPU() (usage float64, perCore []float64, err error)
}

type MemoryService interface {
    Memory() (usedMB, totalMB int64, err error)
}

type DiskService interface {
    Disks() ([]DiskInfo, error)
}

type DiskInfo struct {
    Mount      string
    UsedMB     int64
    TotalMB    int64
}

type NetworkService interface {
    Network() (rxBps, txBps float64, err error)
}
```

Linux implementations read `/proc/stat`, `/proc/meminfo`, `/proc/mounts` + `syscall.Statfs`, `/proc/net/dev`.

## Code Direction

### Dashboard screen

- Owns `*signal.Signal[float64]` for the shared scroll offset
- Each panel is constructed with its service
- `Render()` returns `ScrollView` containing a `Col` of 4 panels
- `DefaultSize()` returns `"480px", "640px"` (portrait-ish dashboard)
- `Close()` calls each panel's `Unmount()`

### Each panel

- `Mount(ctx)` starts a `time.Ticker` goroutine that calls the service, writes to `*signal.Signal[PanelData]`
- `Unmount()` cancels the context (goroutine exits via `<-ctx.Done()`)
- `Render()` reads the signal, builds `ui.Rect` nodes with dynamic widths/heights
- CPU: horizontal bar per core + percentage Text
- Memory: progress bar (Rect fill over Rect background) + used/total Text
- Disk: one row per mountpoint with bar + Text
- Network: sparkline (60 tiny Rects in a Row) + current throughput Text

### Visualization via Rect

```
CPU core bar:  ui.Rect(ui.Background(color), ui.ItemWidth(pct*maxBarWidth), ui.ItemHeight(16))
Memory bar:   ui.Rect(ui.Background(greenFill), ui.ItemWidth(pct*maxBarWidth), ui.ItemHeight(20))
Sparkline:    Row of 60 Rects, each 3px wide, height = scaled throughput value
```

### ScrollView

```
ScrollView wraps child. Renders child at full height.
Layout pass: sets DrawOp.Clip to ScrollView's bounds (intersected with ancestor clips).
Wheel events: ScrollView.HandleEvent adjusts offset signal.
Content height: computed from child's layout output or reported by child.
```

### ScrollBar

```
ScrollBar reads offset signal + total/content height.
Renders a track Rect + thumb Rect positioned proportionally.
Track click: set offset to click position * (contentHeight / viewportHeight).
Thumb drag: adjust offset by drag delta.
```

## Edge Cases

| Area | Edge case | Direction |
|------|-----------|-----------|
| Panel Mount | Service returns error | Panel renders error text, doesn't crash |
| Panel Mount | Ticker fired before first service response | Signal has zero-value default, renders empty |
| ScrollView | Content smaller than viewport | ScrollBar hidden or thumb fills track, offset clamped to 0 |
| ScrollView | Rapid wheel events | signal.Set dedup prevents redundant frames; only last offset applies |
| Goroutine lifecycle | Panel unmounted during service call | ctx.Done() interrupts; service should accept context |
| Concurrent signals | All 4 panels write signals in same tick | signal.Set is goroutine-safe; dirty fires once per MarkDirty |

## Non-blocking Assumptions

| Assumption | Safe because | Verify |
|-----------|-------------|--------|
| `/proc` available on Linux | Build tag `linux` for /proc services; headless tests use fake services | Integration test runs on X11 or headless with fake data |
| 60 Rects in sparkline fits frame budget | Rect is a draw op with no children — cheap to layout | `--diagnostics` output confirms frame time < 16ms |
| Scroll offset signal shared between ScrollView and ScrollBar | Both read same signal in Render (Track scope), neither writes in Render | Tests check ScrollBar.Set doesn't cause re-entrant Render |

## Test Strategy

### Unit Tests

- Each panel with fake service: verify signal updates, verify Render produces correct rect dimensions
- Panel Mount/Unmount: verify goroutine starts/stops (via done channel or tick count)
- ScrollView offset clamping, wheel event translation
- ScrollBar thumb position computation

### Integration Tests

- Full dashboard with fake services: render frame, verify all 4 panels produce nodes
- Concurrent signal writes: fire all 4 services simultaneously, verify frame completes
- Scroll interaction: inject wheel events, verify offset changes, verify re-render
- Mount→Unmount→Mount: verify goroutines restart cleanly

## Order / Dependencies

| Step | Depends on | Why |
|------|-----------|-----|
| 1. `Renderer` interface | — | Needed by ScrollView composition |
| 2. `signal.Set` Track warning | — | Independent invariant |
| 3. `Lifecycle` interface + `Converter` mount tracking | — | Foundation for goroutine management |
| 4. `DrawOp.Clip` | — | Needed by ScrollView |
| 5. `ScrollView` component | 1, 4 | First composed component |
| 6. `ScrollBar` component | 5 | Reads ScrollView's offset signal |
| 7. Dashboard data services + fakes | — | Independent |
| 8. Dashboard panels (CPU, Memory, Disk, Network) | 3, 7 | Each panel uses Lifecycle + service |
| 9. Dashboard screen (AppDefinition) | 5, 6, 8 | Composes panels in ScrollView |
| 10. Dashboard integration tests | 9 | End-to-end validation |

## Validation

- `source`: `AGENTS.md`
- `./verify.sh` — runs all tests, lint, build

## Next Steps

1. Implement `Renderer` interface in `ui/`
2. Add `signal.Set` Track warning
3. Implement `Lifecycle` interface in `core/`
4. Make `ui.Convert` stateful (`Converter` struct)
5. Add `DrawOp.Clip` to layout pipeline
6. Implement `ScrollView` + `ScrollBar` in `components/`
7. Implement data service interfaces + `/proc` Linux implementations + fakes
8. Implement 4 dashboard panels
9. Implement dashboard screen + main.go
10. Write tests, run `./verify.sh`
