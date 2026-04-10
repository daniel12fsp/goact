# Fyne Integration Plan

**Goal:** Replace display backend (X11/Wayland) with Fyne, supporting dock/panel mode.

---

## Phase 1: Core Infrastructure

### Step 1: Add Fyne Dependency
- Add `fyne.io/fyne/v2` to go.mod
- Create `internal/display/fyne.go` with `FyneBackend` struct skeleton
- Implement `DisplayBackend` interface (Init, CreateBar, ProcessEvents, Close, Name)
- **Verify:** `go test ./... && go build ./...`

### Step 2: Create FyneBarSurface
- Implement `BarSurface` interface (SetSize, SetPosition, Show, Hide, Invalidate, Close, Update)
- Basic Fyne window creation/closing
- **Verify:** `go test ./... && go build ./...`

### Step 3: Display Type Detection
- Add `DisplayFyne = "fyne"` constant to `backend.go`
- Update `bar.go` switch to include Fyne backend
- **Verify:** `go test ./... && go build ./...`

---

## Phase 2: Rendering

### Step 4: Fyne Canvas Renderer
- Create `internal/render/fyne_canvas.go`
- Convert `module.RenderTree` to Fyne canvas objects
- Implement text/icon rendering with Fyne's text package
- **Verify:** `go test ./... && go build ./...`

### Step 5: Font Integration
- Create `internal/render/fyne_font.go` adapter
- Map config fonts to Fyne's resource system
- **Verify:** `go test ./... && go build ./...`

### Step 6: Click Events
- Wire Fyne `Tapped` events to `ClickHandler`
- Map screen coordinates to `ClickRegion` bounds
- **Verify:** `go test ./... && go build ./...`

---

## Phase 3: Dock/Panel Mode

### Step 7: X11 Strut Setup
- Create `internal/display/fyne_x11.go` with cgo for X11 strut properties
- Set `_NET_WM_WINDOW_TYPE_DOCK`, `_NET_WM_STRUT_PARTIAL`
- **Verify:** `go test ./... && go build ./...`

### Step 8: Window Positioning
- Configure window position (top/bottom/left/right)
- SetFixedSize, SetPadded(false), disable decorations
- **Verify:** `go test ./... && go build ./...`

---

## Phase 4: Integration

### Step 9: Module Smoke Test
- Run datetime module with Fyne backend
- Verify text rendering updates
- **Verify:** `go test ./... && go build ./...`

### Step 10: Multi-Module Test
- Run workspace + datetime + traybar modules
- Test click handling across modules
- **Verify:** `go test ./... && go build ./...`

---

## Phase 5: Cleanup

### Step 11: Remove Old Backends
- Delete `internal/display/x11.go`
- Delete `internal/display/wayland.go`
- Delete `internal/display/tray/x11_tray.go`
- Remove `github.com/jezek/xgb` from go.mod
- Update imports
- **Verify:** `go test ./... && go build ./...`

### Step 12: Config Update
- Update `config/default.toml` to use `display = "fyne"`
- Final verification of full bar startup
- **Verify:** `go test ./... && go build ./... && ./my_bar` (manual smoke test)

---

## Notes

- Each step must pass full test suite before proceeding
- Run `go test ./...` after every change
- Run `go build ./...` to verify compilation
- Keep X11 strut code separate (cgo) for Linux-only dock behavior
- Fyne handles cross-platform windowing, but strut requires X11-specific calls