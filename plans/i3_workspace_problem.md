# TDD Implementation Plan (for Go project)
<!-- Converted from high-level plan on: 2026-04-27T17:24:58.466Z -->
<!-- Project context read from: -->
<!-- - `CLAUDE.md`
- `ARCHITECTURE.md` -->

### Phase 1: Type Definitions & Contracts

**Step 1: Define workspace state enum type**
- TEST: Write a failing test at `internal/bar/components/workspace/workspace_state_test.go`. Verify that `ActiveFocused` != `ActiveUnfocused` != `Inactive` != `Urgent`.
```go
package workspace

import (
    "testing"
)

func TestWorkspaceStateValues(t *testing.T) {
    if ActiveFocused == ActiveUnfocused {
        t.Fatal("ActiveFocused must not equal ActiveUnfocused")
    }
    if ActiveFocused == Inactive {
        t.Fatal("ActiveFocused must not equal Inactive")
    }
    if ActiveFocused == Urgent {
        t.Fatal("ActiveFocused must not equal Urgent")
    }
    if ActiveUnfocused == Inactive {
        t.Fatal("ActiveUnfocused must not equal Inactive")
    }
    if ActiveUnfocused == Urgent {
        t.Fatal("ActiveUnfocused must not equal Urgent")
    }
    if Inactive == Urgent {
        t.Fatal("Inactive must not equal Urgent")
    }
}
```
- CODE: Add type definition at `internal/bar/components/workspace/workspace_state.go`:
```go
package workspace

type WorkspaceState int

const (
    ActiveFocused   WorkspaceState = iota
    ActiveUnfocused
    Inactive
    Urgent
)
```
- VERIFY: Run `go test -v -run TestWorkspaceStateValues ./internal/bar/components/workspace/`. Expected: 1 test passing.

**Step 2: Define workspace visual state struct**
- TEST: Write a failing test at `internal/bar/components/workspace/workspace_state_test.go`. Verify `WorkspaceVisualState` has non-empty `Background`, `Foreground`, and `Style` fields when constructed.
```go
func TestWorkspaceVisualStateFields(t *testing.T) {
    state := WorkspaceVisualState{
        Background: "#000000",
        Foreground: "#FFFFFF",
        Style:      "bright",
    }
    if state.Background == "" {
        t.Fatal("Background must not be empty")
    }
    if state.Foreground == "" {
        t.Fatal("Foreground must not be empty")
    }
    if state.Style == "" {
        t.Fatal("Style must not be empty")
    }
}
```
- CODE: Add struct at `internal/bar/components/workspace/workspace_state.go`:
```go
type WorkspaceVisualState struct {
    Background string
    Foreground string
    Style      string
}
```
- VERIFY: Run `go test -v -run TestWorkspaceVisualStateFields ./internal/bar/components/workspace/`. Expected: 2 tests passing.

**Step 3: Define workspace-specific component props**
- TEST: Write a failing test at `internal/bar/components/workspace/workspace_props_test.go`. Verify `WorkspaceProps` struct exists with `MonitorID int` and `IsFocused bool` fields.
```go
package workspace

import (
    "testing"
)

func TestWorkspacePropsDefaults(t *testing.T) {
    props := WorkspaceProps{}
    if props.MonitorID != 0 {
        t.Fatalf("expected MonitorID default 0, got %d", props.MonitorID)
    }
    if props.IsFocused {
        t.Fatal("expected IsFocused default false")
    }
}
```
- CODE: Add struct at `internal/bar/components/workspace/workspace_props.go`:
```go
package workspace

type WorkspaceProps struct {
    MonitorID int
    IsFocused bool
}
```
- VERIFY: Run `go test -v -run TestWorkspacePropsDefaults ./internal/bar/components/workspace/`. Expected: 1 test passing.

### Phase 2: Color Scheme Mapping

**Step 4: Define the color scheme mapping function interface**
- TEST: Write a failing test at `internal/bar/components/workspace/color_scheme_test.go`. Verify that a `GetVisualState` function type exists.
```go
package workspace

import (
    "testing"
)

func TestGetVisualStateFuncType(t *testing.T) {
    var fn GetVisualStateFunc = func(state WorkspaceState) WorkspaceVisualState {
        return WorkspaceVisualState{}
    }
    result := fn(ActiveFocused)
    _ = result
}
```
- CODE: Add function type at `internal/bar/components/workspace/color_scheme.go`:
```go
package workspace

type GetVisualStateFunc func(state WorkspaceState) WorkspaceVisualState
```
- VERIFY: Run `go test -v -run TestGetVisualStateFuncType ./internal/bar/components/workspace/`. Expected: 1 test passing.

**Step 5: Implement color mapping for ActiveFocused state**
- TEST: Extend `internal/bar/components/workspace/color_scheme_test.go`. Add `TestActiveFocusedColors` verifying that `ActiveFocused` maps to background `#007BFF`, foreground `#FFFFFF`, and style `bright`.
```go
func TestActiveFocusedColors(t *testing.T) {
    scheme := NewDefaultColorScheme()
    result := scheme(ActiveFocused)
    if result.Background != "#007BFF" {
        t.Fatalf("expected background #007BFF, got %s", result.Background)
    }
    if result.Foreground != "#FFFFFF" {
        t.Fatalf("expected foreground #FFFFFF, got %s", result.Foreground)
    }
    if result.Style != "bright" {
        t.Fatalf("expected style bright, got %s", result.Style)
    }
}
```
- CODE: Add `NewDefaultColorScheme` at `internal/bar/components/workspace/color_scheme.go`:
```go
func NewDefaultColorScheme() GetVisualStateFunc {
    return func(state WorkspaceState) WorkspaceVisualState {
        switch state {
        case ActiveFocused:
            return WorkspaceVisualState{
                Background: "#007BFF",
                Foreground: "#FFFFFF",
                Style:      "bright",
            }
        default:
            return WorkspaceVisualState{}
        }
    }
}
```
- VERIFY: Run `go test -v -run TestActiveFocusedColors ./internal/bar/components/workspace/`. Expected: 2 tests passing.

**Step 6: Implement color mapping for ActiveUnfocused state**
- TEST: Extend `internal/bar/components/workspace/color_scheme_test.go`. Add `TestActiveUnfocusedColors` verifying background `#343A40`, foreground `#ADB5BD`, style `secondary`.
```go
func TestActiveUnfocusedColors(t *testing.T) {
    scheme := NewDefaultColorScheme()
    result := scheme(ActiveUnfocused)
    if result.Background != "#343A40" {
        t.Fatalf("expected background #343A40, got %s", result.Background)
    }
    if result.Foreground != "#ADB5BD" {
        t.Fatalf("expected foreground #ADB5BD, got %s", result.Foreground)
    }
    if result.Style != "secondary" {
        t.Fatalf("expected style secondary, got %s", result.Style)
    }
}
```
- CODE: Extend `NewDefaultColorScheme` at `internal/bar/components/workspace/color_scheme.go`:
```go
case ActiveUnfocused:
    return WorkspaceVisualState{
        Background: "#343A40",
        Foreground: "#ADB5BD",
        Style:      "secondary",
    }
```
- VERIFY: Run `go test -v -run TestActiveUnfocusedColors ./internal/bar/components/workspace/`. Expected: 3 tests passing.

**Step 7: Implement color mapping for Inactive state**
- TEST: Extend `internal/bar/components/workspace/color_scheme_test.go`. Add `TestInactiveColors` verifying background `#212529`, foreground `#495057`, style `dim`.
```go
func TestInactiveColors(t *testing.T) {
    scheme := NewDefaultColorScheme()
    result := scheme(Inactive)
    if result.Background != "#212529" {
        t.Fatalf("expected background #212529, got %s", result.Background)
    }
    if result.Foreground != "#495057" {
        t.Fatalf("expected foreground #495057, got %s", result.Foreground)
    }
    if result.Style != "dim" {
        t.Fatalf("expected style dim, got %s", result.Style)
    }
}
```
- CODE: Extend `NewDefaultColorScheme` at `internal/bar/components/workspace/color_scheme.go`:
```go
case Inactive:
    return WorkspaceVisualState{
        Background: "#212529",
        Foreground: "#495057",
        Style:      "dim",
    }
```
- VERIFY: Run `go test -v -run TestInactiveColors ./internal/bar/components/workspace/`. Expected: 4 tests passing.

**Step 8: Implement color mapping for Urgent state**
- TEST: Extend `internal/bar/components/workspace/color_scheme_test.go`. Add `TestUrgentColors` verifying background `#FF4757`, foreground `#FFFFFF`, style `urgent`.
```go
func TestUrgentColors(t *testing.T) {
    scheme := NewDefaultColorScheme()
    result := scheme(Urgent)
    if result.Background != "#FF4757" {
        t.Fatalf("expected background #FF4757, got %s", result.Background)
    }
    if result.Foreground != "#FFFFFF" {
        t.Fatalf("expected foreground #FFFFFF, got %s", result.Foreground)
    }
    if result.Style != "urgent" {
        t.Fatalf("expected style urgent, got %s", result.Style)
    }
}
```
- CODE: Extend `NewDefaultColorScheme` at `internal/bar/components/workspace/color_scheme.go`:
```go
case Urgent:
    return WorkspaceVisualState{
        Background: "#FF4757",
        Foreground: "#FFFFFF",
        Style:      "urgent",
    }
```
- VERIFY: Run `go test -v -run TestUrgentColors ./internal/bar/components/workspace/`. Expected: 5 tests passing.

### Phase 3: Workspace State Determination Logic

**Step 9: Define the state resolver interface**
- TEST: Write a failing test at `internal/bar/components/workspace/state_resolver_test.go`. Verify `WorkspaceStateResolver` interface exists with `ResolveState(workspaceID int, monitorID int, isFocusedMonitor bool, isUrgent bool) WorkspaceState`.
```go
package workspace

import (
    "testing"
)

type mockResolver struct{}

func (m mockResolver) ResolveState(workspaceID int, monitorID int, isFocusedMonitor bool, isUrgent bool) WorkspaceState {
    return ActiveFocused
}

func TestResolverInterface(t *testing.T) {
    var r WorkspaceStateResolver = mockResolver{}
    result := r.ResolveState(1, 0, true, false)
    if result != ActiveFocused {
        t.Fatal("expected ActiveFocused")
    }
}
```
- CODE: Add interface at `internal/bar/components/workspace/state_resolver.go`:
```go
package workspace

type WorkspaceStateResolver interface {
    ResolveState(workspaceID int, monitorID int, isFocusedMonitor bool, isUrgent bool) WorkspaceState
}
```
- VERIFY: Run `go test -v -run TestResolverInterface ./internal/bar/components/workspace/`. Expected: 1 test passing.

**Step 10: Implement urgent takes priority over all states**
- TEST: Extend `internal/bar/components/workspace/state_resolver_test.go`. Add `TestUrgentOverridesAll` verifying `ResolveState` returns `Urgent` when `isUrgent=true` regardless of other parameters.
```go
func TestUrgentOverridesAll(t *testing.T) {
    resolver := NewDefaultStateResolver()
    
    result := resolver.ResolveState(1, 0, true, true)
    if result != Urgent {
        t.Fatalf("expected Urgent, got %v", result)
    }
    
    result = resolver.ResolveState(1, 0, false, true)
    if result != Urgent {
        t.Fatalf("expected Urgent on inactive monitor, got %v", result)
    }
}
```
- CODE: Add `NewDefaultStateResolver` at `internal/bar/components/workspace/state_resolver.go`:
```go
type defaultResolver struct{}

func NewDefaultStateResolver() WorkspaceStateResolver {
    return &defaultResolver{}
}

func (d *defaultResolver) ResolveState(workspaceID int, monitorID int, isFocusedMonitor bool, isUrgent bool) WorkspaceState {
    if isUrgent {
        return Urgent
    }
    return ActiveFocused
}
```
- VERIFY: Run `go test -v -run TestUrgentOverridesAll ./internal/bar/components/workspace/`. Expected: 2 tests passing.

**Step 11: Implement active monitor + active workspace resolution**
- TEST: Extend `internal/bar/components/workspace/state_resolver_test.go`. Add `TestActiveFocusedResolution` verifying `isFocusedMonitor=true, isUrgent=false` returns `ActiveFocused`.
```go
func TestActiveFocusedResolution(t *testing.T) {
    resolver := NewDefaultStateResolver()
    result := resolver.ResolveState(1, 0, true, false)
    if result != ActiveFocused {
        t.Fatalf("expected ActiveFocused, got %v", result)
    }
}
```
- CODE: No change needed — current implementation already returns `ActiveFocused` for non-urgent cases.
- VERIFY: Run `go test -v -run TestActiveFocusedResolution ./internal/bar/components/workspace/`. Expected: 3 tests passing.

**Step 12: Implement active monitor + inactive workspace resolution**
- TEST: Extend `internal/bar/components/workspace/state_resolver_test.go`. Add `TestActiveUnfocusedResolution` with an `ActiveWorkspaceID` parameter distinction. Modify interface to accept `activeWorkspaceID` and verify that when `workspaceID != activeWorkspaceID` on focused monitor, returns `ActiveUnfocused`.
```go
func TestActiveUnfocusedResolution(t *testing.T) {
    resolver := NewDefaultStateResolver()
    result := resolver.ResolveState(2, 0, 1, true, false)
    if result != ActiveUnfocused {
        t.Fatalf("expected ActiveUnfocused, got %v", result)
    }
}
```
- CODE: Update interface at `internal/bar/components/workspace/state_resolver.go`:
```go
type WorkspaceStateResolver interface {
    ResolveState(workspaceID int, monitorID int, activeWorkspaceID int, isFocusedMonitor bool, isUrgent bool) WorkspaceState
}
```
Update implementation:
```go
func (d *defaultResolver) ResolveState(workspaceID int, monitorID int, activeWorkspaceID int, isFocusedMonitor bool, isUrgent bool) WorkspaceState {
    if isUrgent {
        return Urgent
    }
    if isFocusedMonitor {
        if workspaceID == activeWorkspaceID {
            return ActiveFocused
        }
        return ActiveUnfocused
    }
    return Inactive
}
```
- VERIFY: Run `go test -v -run TestActiveUnfocusedResolution ./internal/bar/components/workspace/`. Expected: 4 tests passing.

**Step 13: Implement inactive monitor resolution**
- TEST: Extend `internal/bar/components/workspace/state_resolver_test.go`. Add `TestInactiveMonitorResolution` verifying `isFocusedMonitor=false, isUrgent=false` returns `Inactive` regardless of workspaceID.
```go
func TestInactiveMonitorResolution(t *testing.T) {
    resolver := NewDefaultStateResolver()
    result := resolver.ResolveState(1, 0, 1, false, false)
    if result != Inactive {
        t.Fatalf("expected Inactive, got %v", result)
    }
    result = resolver.ResolveState(2, 0, 1, false, false)
    if result != Inactive {
        t.Fatalf("expected Inactive for non-matching workspace, got %v", result)
    }
}
```
- CODE: Already implemented in step 12.
- VERIFY: Run `go test -v -run TestInactiveMonitorResolution ./internal/bar/components/workspace/`. Expected: 5 tests passing.

### Phase 4: Per-Monitor Workspace Component

**Step 14: Define the workspace module component struct**
- TEST: Write a failing test at `internal/bar/components/workspace/workspace_component_test.go`. Verify `NewWorkspaceComponent` returns a non-nil `WorkspaceComponent` with the provided `GetVisualStateFunc`.
```go
package workspace

import (
    "context"
    "testing"
)

func TestNewWorkspaceComponent(t *testing.T) {
    scheme := NewDefaultColorScheme()
    resolver := NewDefaultStateResolver()
    comp := NewWorkspaceComponent(scheme, resolver)
    if comp == nil {
        t.Fatal("expected non-nil WorkspaceComponent")
    }
    if comp.GetVisualState == nil {
        t.Fatal("expected GetVisualState to be set")
    }
    if comp.Resolver == nil {
        t.Fatal("expected Resolver to be set")
    }
}
```
- CODE: Add struct and constructor at `internal/bar/components/workspace/workspace_component.go`:
```go
package workspace

type WorkspaceComponent struct {
    GetVisualState GetVisualStateFunc
    Resolver       WorkspaceStateResolver
}

func NewWorkspaceComponent(scheme GetVisualStateFunc, resolver WorkspaceStateResolver) *WorkspaceComponent {
    return &WorkspaceComponent{
        GetVisualState: scheme,
        Resolver:       resolver,
    }
}
```
- VERIFY: Run `go test -v -run TestNewWorkspaceComponent ./internal/bar/components/workspace/`. Expected: 1 test passing.

**Step 15: Implement per-monitor workspace filtering**
- TEST: Extend `internal/bar/components/workspace/workspace_component_test.go`. Add `TestFilterWorkspacesByMonitor` verifying `FilterWorkspaces` returns only workspaces with matching `MonitorID`.
```go
func TestFilterWorkspacesByMonitor(t *testing.T) {
    comp := NewWorkspaceComponent(NewDefaultColorScheme(), NewDefaultStateResolver())
    workspaces := []WorkspaceInfo{
        {ID: 1, MonitorID: 0, Name: "1"},
        {ID: 2, MonitorID: 0, Name: "2"},
        {ID: 3, MonitorID: 1, Name: "3"},
    }
    filtered := comp.FilterWorkspaces(workspaces, 0)
    if len(filtered) != 2 {
        t.Fatalf("expected 2 workspaces for monitor 0, got %d", len(filtered))
    }
    if filtered[0].ID != 1 || filtered[1].ID != 2 {
        t.Fatal("wrong workspaces returned")
    }
}
```
- CODE: Add `WorkspaceInfo` struct and `FilterWorkspaces` method at `internal/bar/components/workspace/workspace_component.go`:
```go
type WorkspaceInfo struct {
    ID        int
    MonitorID int
    Name      string
}

func (wc *WorkspaceComponent) FilterWorkspaces(workspaces []WorkspaceInfo, monitorID int) []WorkspaceInfo {
    var result []WorkspaceInfo
    for _, ws := range workspaces {
        if ws.MonitorID == monitorID {
            result = append(result, ws)
        }
    }
    return result
}
```
- VERIFY: Run `go test -v -run TestFilterWorkspacesByMonitor ./internal/bar/components/workspace/`. Expected: 2 tests passing.

**Step 16: Implement visual state computation for a single workspace**
- TEST: Extend `internal/bar/components/workspace/workspace_component_test.go`. Add `TestComputeVisualState` verifying state resolution and color mapping integration.
```go
func TestComputeVisualState(t *testing.T) {
    scheme := NewDefaultColorScheme()
    resolver := NewDefaultStateResolver()
    comp := NewWorkspaceComponent(scheme, resolver)
    
    ws := WorkspaceInfo{ID: 1, MonitorID: 0, Name: "1"}
    visual := comp.ComputeVisualState(ws, 0, 1, true, false)
    if visual.Background != "#007BFF" {
        t.Fatalf("expected ActiveFocused colors, got background %s", visual.Background)
    }
    
    visual = comp.ComputeVisualState(ws, 0, 2, true, false)
    if visual.Background != "#343A40" {
        t.Fatalf("expected ActiveUnfocused colors, got background %s", visual.Background)
    }
    
    visual = comp.ComputeVisualState(ws, 1, 1, false, false)
    if visual.Background != "#212529" {
        t.Fatalf("expected Inactive colors, got background %s", visual.Background)
    }
}
```
- CODE: Add `ComputeVisualState` method at `internal/bar/components/workspace/workspace_component.go`:
```go
func (wc *WorkspaceComponent) ComputeVisualState(ws WorkspaceInfo, monitorID int, activeWorkspaceID int, isFocusedMonitor bool, isUrgent bool) WorkspaceVisualState {
    state := wc.Resolver.ResolveState(ws.ID, monitorID, activeWorkspaceID, isFocusedMonitor, isUrgent)
    return wc.GetVisualState(state)
}
```
- VERIFY: Run `go test -v -run TestComputeVisualState ./internal/bar/components/workspace/`. Expected: 3 tests passing.

### Phase 5: Integration & DSL Registration

**Step 17: Verify workspace component satisfies runtime component interface**
- TEST: Write a failing test at `internal/bar/components/workspace/workspace_component_test.go`. Add compile-time interface check and test that `WorkspaceComponent` implements `ModuleComponent` from `internal/ui_toolkit/ui/components/runtime_types.go`.
```go
import (
    "github.com/yourorg/my_bar/internal/ui_toolkit/ui/components"
)

func TestWorkspaceComponentSatisfiesInterface(t *testing.T) {
    var _ components.ModuleComponent = (*WorkspaceComponent)(nil)
}
```
- CODE: Add `Render`, `Start`, `Stop`, `HandleEvent` stub methods to `WorkspaceComponent` at `internal/bar/components/workspace/workspace_component.go`:
```go
import (
    "context"
    "github.com/yourorg/my_bar/internal/ui_toolkit/ui/components"
)

func (wc *WorkspaceComponent) Render(ctx context.Context) (*components.RenderTree, error) {
    return nil, nil
}

func (wc *WorkspaceComponent) Start(ctx context.Context, host components.ModuleHost) error {
    return nil
}

func (wc *WorkspaceComponent) Stop() error {
    return nil
}

func (wc *WorkspaceComponent) HandleEvent(ctx context.Context, ev components.UIEvent) bool {
    return false
}
```
- VERIFY: Run `go test -v -run TestWorkspaceComponentSatisfiesInterface ./internal/bar/components/workspace/`. Expected: 4 tests passing.

**Step 18: Register workspace component in bar runtime**
- TEST: Write a failing test at `internal/bar/components/workspace/registration_test.go`. Verify `Register` function adds `WorkspaceComponent` to a mock module registry.
```go
package workspace

import (
    "testing"
)

type mockRegistry struct {
    components []string
}

func (m *mockRegistry) Register(name string, factory interface{}) {
    m.components = append(m.components, name)
}

func TestRegister(t *testing.T) {
    registry := &mockRegistry{}
    Register(registry)
    if len(registry.components) != 1 {
        t.Fatalf("expected 1 registered component, got %d", len(registry.components))
    }
    if registry.components[0] != "workspace" {
        t.Fatalf("expected 'workspace', got '%s'", registry.components[0])
    }
}
```
- CODE: Add `Register` function at `internal/bar/components/workspace/registration.go`:
```go
package workspace

type ComponentRegistry interface {
    Register(name string, factory interface{})
}

func Register(registry ComponentRegistry) {
    registry.Register("workspace", func() *WorkspaceComponent {
        return NewWorkspaceComponent(NewDefaultColorScheme(), NewDefaultStateResolver())
    })
}
```
- VERIFY: Run `go test -v -run TestRegister ./internal/bar/components/workspace/`. Expected: 1 test passing.

### Phase 6: Full Integration Test

**Step 19: End-to-end visual state computation test**
- TEST: Write a failing test at `internal/bar/components/workspace/integration_test.go`. Verify complete flow: filtering by monitor, state resolution, and color mapping for a multi-monitor scenario.
```go
package workspace

import (
    "testing"
)

func TestMultiMonitorVisualStates(t *testing.T) {
    comp := NewWorkspaceComponent(NewDefaultColorScheme(), NewDefaultStateResolver())
    
    workspaces := []WorkspaceInfo{
        {ID: 1, MonitorID: 0, Name: "1"},
        {ID: 2, MonitorID: 0, Name: "2"},
        {ID: 3, MonitorID: 1, Name: "3"},
        {ID: 4, MonitorID: 1, Name: "4"},
    }
    
    // Monitor 0 is focused, active workspace 1
    mon0 := comp.FilterWorkspaces(workspaces, 0)
    if len(mon0) != 2 {
        t.Fatalf("expected 2 workspaces on monitor 0, got %d", len(mon0))
    }
    
    ws1State := comp.ComputeVisualState(mon0[0], 0, 1, true, false)
    if ws1State.Background != "#007BFF" {
        t.Fatalf("workspace 1 on focused monitor should be ActiveFocused, got %s", ws1State.Background)
    }
    
    ws2State := comp.ComputeVisualState(mon0[1], 0, 1, true, false)
    if ws2State.Background != "#343A40" {
        t.Fatalf("workspace 2 on focused monitor should be ActiveUnfocused, got %s", ws2State.Background)
    }
    
    // Monitor 1 is inactive
    mon1 := comp.FilterWorkspaces(workspaces, 1)
    if len(mon1) != 2 {
        t.Fatalf("expected 2 workspaces on monitor 1, got %d", len(mon1))
    }
    
    for _, ws := range mon1 {
        state := comp.ComputeVisualState(ws, 1, 3, false, false)
        if state.Background != "#212529" {
            t.Fatalf("workspace %d on inactive monitor should be Inactive, got %s", ws.ID, state.Background)
        }
    }
    
    // Urgent workspace on inactive monitor still shows urgent
    urgentState := comp.ComputeVisualState(mon1[0], 1, 3, false, true)
    if urgentState.Background != "#FF4757" {
        t.Fatalf("urgent workspace should show Urgent colors, got %s", urgentState.Background)
    }
}
```
- CODE: No new code needed — all functionality already implemented.
- VERIFY: Run `go test -v -run TestMultiMonitorVisualStates ./internal/bar/components/workspace/`. Expected: 1 test passing.

**Step 20: Run all workspace tests and lint**
- TEST: No new test.
- CODE: No new code.
- VERIFY: Run `go test -race -timeout 3m ./internal/bar/components/workspace/`. Expected: All tests passing. Run `golangci-lint run ./internal/bar/components/workspace/`. Expected: No lint errors.

---

# Original Plan

I need help improving the **workspace indicator component** in my status bar (e.g. Waybar, Polybar, or similar) for a **multi-monitor setup**.

### Desired Behavior:

- Each monitor’s bar should **only show the workspaces that actually exist/belong to that specific monitor** (per-monitor workspaces).
- The bar on the **currently focused (active) monitor** should clearly indicate its local state.
- Workspaces on **inactive monitors** should be visually de-emphasized.

### Specific Visual States (in priority order):

1. **Active Monitor + Active Workspace** (currently focused)
   - Background: #007BFF (Electric Blue)
   - Text/Foreground: #FFFFFF (White)
   - Style: Bright, prominent, high contrast — this should immediately draw the eye.

2. **Active Monitor + Inactive Workspaces** (other workspaces on the focused monitor)
   - Background: #343A40 (Dark Slate)
   - Text/Foreground: #ADB5BD (Light Gray)
   - Style: Clearly visible and distinguishable, but secondary to the active one.

3. **Inactive Monitors** (all workspaces on non-focused monitors)
   - Background: #212529 (Dark Gray)
   - Text/Foreground: #495057 (Dim Gray)
   - Style: Dimmed / muted to reduce distraction and indicate they are not on the current monitor.

4. **Urgent / Urgent Workspace** (e.g. window demanding attention)
   - Background: #FF4757 (Soft Red)
   - Text/Foreground: #FFFFFF (White)
   - Style: Should always stand out, even on inactive monitors.
