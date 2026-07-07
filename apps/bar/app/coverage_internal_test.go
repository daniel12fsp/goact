package app

import (
	"errors"
	"io"
	"testing"

	"toolkit/apps/bar/app/services"
	"toolkit/apps/bar/calendar"
	"toolkit/core"
	"toolkit/ui"
)

// recordingWMService records workspace interactions for click-driven tests.
type recordingWMService struct {
	detected     bool
	workspaces   []services.WorkspaceInfo
	getErr       error
	switchCalled string
	switchErr    error
}

func (s *recordingWMService) Detect() bool { return s.detected }

func (s *recordingWMService) GetWorkspaces() ([]services.WorkspaceInfo, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.workspaces, nil
}

func (s *recordingWMService) SwitchWorkspace(id string) error {
	s.switchCalled = id
	return s.switchErr
}

// findButton walks a ui.Node tree and returns the first button's click handler.
func findButton(node *ui.Node) func() {
	if node == nil {
		return nil
	}
	if node.Kind == ui.KindButton {
		if bp, ok := node.Props.(*ui.ButtonProps); ok {
			return bp.OnClick
		}
	}
	for _, c := range node.Children {
		if n, ok := c.(*ui.Node); ok {
			if cb := findButton(n); cb != nil {
				return cb
			}
		}
	}
	return nil
}

// Clicking a workspace button switches the active workspace and refreshes the
// cached list, bumping Dirty.
func TestWorkspaceClick_SwitchesAndRefreshes(t *testing.T) {
	t.Parallel()
	svc := &recordingWMService{
		detected: true,
		workspaces: []services.WorkspaceInfo{{
			ID: "2", Name: "two", Focused: true, Output: "eDP-1",
		}},
	}
	w := NewWorkspace(svc)
	SetWorkspaces(w, svc.workspaces)
	w.WMDetected.Set(true)

	node := w.Render(nil)
	click := findButton(node)
	if click == nil {
		t.Fatal("expected a workspace button to click")
	}

	// Simulate a new list returned on refresh after the switch.
	svc.workspaces = []services.WorkspaceInfo{{ID: "3", Name: "three", Focused: true, Output: "eDP-1"}}
	dirtyBefore := w.Dirty.Get()
	click()

	if svc.switchCalled != "2" {
		t.Fatalf("SwitchWorkspace called with %q, want %q", svc.switchCalled, "2")
	}
	if w.Dirty.Get() <= dirtyBefore {
		t.Fatalf("Dirty = %d after click, want > %d", w.Dirty.Get(), dirtyBefore)
	}
	if w.Err.Get() {
		t.Fatal("Err = true after successful refresh, want false")
	}
}

// A transient GetWorkspaces error during refresh sets Err and ErrTransient while
// keeping the previously cached workspaces.
func TestWorkspaceClick_TransientRefreshErrorSetsErr(t *testing.T) {
	t.Parallel()
	svc := &recordingWMService{
		detected: true,
		workspaces: []services.WorkspaceInfo{{
			ID: "1", Name: "one", Focused: true, Output: "eDP-1",
		}},
	}
	w := NewWorkspace(svc)
	SetWorkspaces(w, svc.workspaces)
	w.WMDetected.Set(true)

	// Render once so the button exists, then make refresh fail transiently.
	node := w.Render(nil)
	click := findButton(node)
	if click == nil {
		t.Fatal("expected a workspace button to click")
	}
	svc.getErr = errors.New("i3 socket not found")

	click()

	if !w.Err.Get() {
		t.Fatal("Err = false after transient refresh error, want true")
	}
	if !w.ErrTransient.Get() {
		t.Fatal("ErrTransient = false after transient refresh error, want true")
	}
	// Cached workspaces are retained across the error.
	if len(w.workspaces) != 1 || w.workspaces[0].ID != "1" {
		t.Fatalf("cached workspaces lost on error: %+v", w.workspaces)
	}
}

// refresh is a no-op when no service is wired (e.g. WM-less environments).
func TestWorkspaceRefresh_NilServiceIsNoOp(t *testing.T) {
	t.Parallel()
	w := NewWorkspace(nil)
	w.refresh() // must not panic
}

// The traybar renders an error node with a message when the tray is unavailable
// or busy, and renders nothing when no tray service is wired.
func TestTrayBar_ErrorStateAndNilService(t *testing.T) {
	t.Parallel()

	// nil service -> no render.
	tb := NewTrayBar(nil)
	if got := tb.Render(nil); got != nil {
		t.Fatalf("Render with nil service = %v, want nil", got)
	}

	// Unavailable -> "No Tray" error node.
	tb = NewTrayBar(&fakeTrayService{})
	tb.State.Set(core.TrayStateUnavailable)
	if got := tb.Render(nil); got == nil || !containsText(got, "No Tray") {
		t.Fatal("expected 'No Tray' error node")
	}
	// Busy -> "Tray Busy" error node.
	tb = NewTrayBar(&fakeTrayService{})
	tb.State.Set(core.TrayStateBusy)
	if got := tb.Render(nil); got == nil || !containsText(got, "Tray Busy") {
		t.Fatal("expected 'Tray Busy' error node")
	}
}

// fakeTrayService is a minimal TrayService for traybar rendering tests.
type fakeTrayService struct{}

func (fakeTrayService) State() core.TrayState  { return core.TrayStateUnavailable }
func (fakeTrayService) Icons() []core.TrayIcon { return nil }
func (fakeTrayService) Count() int             { return 0 }

// calendarSyncSourceBodies sanitizes, truncates, and skips empty bodies.
func TestCalendarSyncSourceBodies(t *testing.T) {
	t.Parallel()
	results := []calendar.SyncResult{
		{CalendarID: "work", RawBody: []byte("SECRET secret alice@example.com vevent")},
		{CalendarID: "empty"}, // skipped: no body
	}
	got := calendarSyncSourceBodies(results)
	if !contains(got, "<redacted-email>") {
		t.Errorf("body not redacted: %q", got)
	}
	if contains(got, "alice@example.com") {
		t.Errorf("email leaked into body log: %q", got)
	}

	// Long bodies are truncated to the cap.
	long := make([]byte, maxCalendarSyncLoggedBody+50)
	for i := range long {
		long[i] = 'x'
	}
	trunc := calendarSyncSourceBodies([]calendar.SyncResult{{CalendarID: "big", RawBody: long}})
	if !contains(trunc, "...") {
		t.Errorf("long body not truncated: %q", trunc[:minInt(len(trunc), 40)])
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// --- app lifecycle wiring ---

type fakeTrayHost struct {
	started     bool
	startWindow uintptr
	startErr    error
	stopped     bool
	diagWriter  io.Writer
}

func (h *fakeTrayHost) Start(windowID uintptr) error {
	h.started = true
	h.startWindow = windowID
	return h.startErr
}

func (h *fakeTrayHost) Stop() error {
	h.stopped = true
	return nil
}

func (h *fakeTrayHost) SetDiagnosticWriter(w io.Writer) {
	h.diagWriter = w
}

// ConfigureLaunch attaches the diagnostic writer when diagnostics are enabled.
func TestApp_ConfigureLaunch_AttachesDiagnostics(t *testing.T) {
	t.Parallel()
	app := &App{trayHost: &fakeTrayHost{}}
	if err := app.ConfigureLaunch(core.LaunchContext{Diagnostics: true}); err != nil {
		t.Fatalf("ConfigureLaunch: %v", err)
	}
	if th, ok := app.trayHost.(*fakeTrayHost); !ok || th.diagWriter == nil {
		t.Fatal("diagnostic writer not attached to tray host")
	}
}

// ConfigureLaunch is a no-op without diagnostics.
func TestApp_ConfigureLaunch_NoopWithoutDiagnostics(t *testing.T) {
	t.Parallel()
	app := &App{trayHost: &fakeTrayHost{}}
	if err := app.ConfigureLaunch(core.LaunchContext{}); err != nil {
		t.Fatalf("ConfigureLaunch: %v", err)
	}
}

// OnDriverReady starts the tray host once the window is ready.
func TestApp_OnDriverReady_StartsTray(t *testing.T) {
	t.Parallel()
	host := &fakeTrayHost{}
	app := &App{trayHost: host}
	app.OnDriverReady(0x1234)
	if !host.started {
		t.Fatal("tray host not started on driver ready")
	}
	if host.startWindow != 0x1234 {
		t.Fatalf("Start called with window %v, want 0x1234", host.startWindow)
	}
}

// OnDriverReady ignores a zero window id or missing tray host.
func TestApp_OnDriverReady_NoStartWithoutWindow(t *testing.T) {
	t.Parallel()
	host := &fakeTrayHost{}
	app := &App{trayHost: host}
	app.OnDriverReady(0)
	if host.started {
		t.Fatal("tray host started with zero window id, want no-op")
	}
	// nil tray host must not panic.
	(&App{}).OnDriverReady(0x1234)
}

// DefaultConfig returns an empty configuration.
func TestApp_DefaultConfigIsEmpty(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	if cfg.DiskMountPoint != "" {
		t.Errorf("DiskMountPoint = %q, want empty", cfg.DiskMountPoint)
	}
}

// AssetDir and WindowPlacement return the bar defaults.
func TestApp_AssetAndPlacementDefaults(t *testing.T) {
	t.Parallel()
	app := &App{}
	if dir := app.AssetDir(); dir != "apps/bar/assets/icons" {
		t.Errorf("AssetDir = %q, want apps/bar/assets/icons", dir)
	}
	if p := app.WindowPlacement(); p != core.PlaceBarBottomLeft {
		t.Errorf("WindowPlacement = %v, want PlaceBarBottomLeft", p)
	}
}
