package workspace

import (
	"context"
	"math"
	"strings"
	"testing"

	module "bar/components"
	"bar/components/shared"
	wm "bar/components/wm"
	"toolkit/ui"
	components "toolkit/ui/components"

	module_test "bar/components/testing"
)

// --- Mock WM ---

type mockWM struct {
	name       string
	workspaces []wm.Workspace
	switchErr  error
	closed     bool
	eventChan  chan wm.Event
}

func (m *mockWM) Name() string                           { return m.name }
func (m *mockWM) GetWorkspaces() ([]wm.Workspace, error) { return m.workspaces, nil }
func (m *mockWM) SwitchWorkspace(id string) error        { return m.switchErr }
func (m *mockWM) Subscribe() <-chan wm.Event             { return m.eventChan }
func (m *mockWM) Close() error                           { m.closed = true; return nil }

type mockWMGetError struct{}

func (m *mockWMGetError) Name() string { return "mockError" }
func (m *mockWMGetError) GetWorkspaces() ([]wm.Workspace, error) {
	return nil, assertErr("socket not found")
}
func (m *mockWMGetError) SwitchWorkspace(id string) error { return nil }
func (m *mockWMGetError) Subscribe() <-chan wm.Event      { return nil }
func (m *mockWMGetError) Close() error                    { return nil }

type mockWMOtherError struct{}

func (m *mockWMOtherError) Name() string { return "mockOtherError" }
func (m *mockWMOtherError) GetWorkspaces() ([]wm.Workspace, error) {
	return nil, assertErr("some other error")
}
func (m *mockWMOtherError) SwitchWorkspace(id string) error { return nil }
func (m *mockWMOtherError) Subscribe() <-chan wm.Event      { return nil }
func (m *mockWMOtherError) Close() error                    { return nil }

type assertErr string

func (e assertErr) Error() string { return string(e) }

// --- Config tests ---

func TestDefaultConfigExported(t *testing.T) {
	cfg := DefaultConfig()
	_ = cfg.Style
	if cfg.Style.FocusedBg == "" {
		t.Error("expected non-empty FocusedBg")
	}
}

func TestWorkspaceModuleConfigureMonitorIDNameStruct(t *testing.T) {
	m := New().(*Module)
	err := m.Configure(struct {
		MonitorID   string
		MonitorName string
	}{MonitorID: "DP-2", MonitorName: "DisplayPort-2"})
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	m.mu.RLock()
	if m.monitorID != "DP-2" || m.monitorName != "DisplayPort-2" {
		t.Errorf("expected DP-2/DisplayPort-2, got %q/%q", m.monitorID, m.monitorName)
	}
	m.mu.RUnlock()
}

func TestWorkspaceModuleConfigureStructMonitorIDOnly(t *testing.T) {
	m := New().(*Module)
	err := m.Configure(struct{ MonitorID string }{MonitorID: "HDMI-1"})
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	m.mu.RLock()
	if m.monitorID != "HDMI-1" {
		t.Errorf("expected HDMI-1, got %q", m.monitorID)
	}
	m.mu.RUnlock()
}

// --- ComponentName / NewComponent ---

func TestWorkspaceComponentName(t *testing.T) {
	if Workspace.ComponentName() != "workspace" {
		t.Errorf("expected 'workspace', got %q", Workspace.ComponentName())
	}
}

func TestWorkspaceNewComponent(t *testing.T) {
	c := Workspace.NewComponent()
	if c == nil {
		t.Fatal("expected non-nil component")
	}
}

// --- Start / Stop / watchEvents ---

func TestWorkspaceModuleStartWithMockWM(t *testing.T) {
	m := New().(*Module)
	m.SetBackend(wm.WMTypeGeneric)
	host := module_test.NewMockModuleHost()

	err := m.Start(context.Background(), host)
	if err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	m.mu.RLock()
	if m.wm == nil {
		t.Fatal("expected non-nil wm")
	}
	if m.host != host {
		t.Error("expected host to be set")
	}
	m.mu.RUnlock()
	// stop shouldn't fail
	err = m.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
}

func TestWorkspaceModuleStopNilStopChan(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.stopChan = nil
	m.wm = &mockWM{name: "mock", eventChan: make(chan wm.Event)}
	m.mu.Unlock()
	err := m.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
}

func TestWorkspaceModuleWatchEventsClosesOnCtxDone(t *testing.T) {
	m := New().(*Module)
	mw := &mockWM{name: "mock", eventChan: make(chan wm.Event)}
	m.mu.Lock()
	m.wm = mw
	m.stopChan = make(chan struct{})
	m.host = module_test.NewMockModuleHost()
	m.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	go m.watchEvents(ctx)
	cancel() // cancel context to trigger ctx.Done()
	// Should exit cleanly

	err := m.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
}

func TestWorkspaceModuleWatchEventsChannelClosed(t *testing.T) {
	m := New().(*Module)
	evChan := make(chan wm.Event, 1)
	evChan <- wm.Event{Type: wm.EventWorkspaceChange}
	close(evChan)
	mw := &mockWM{name: "mock", eventChan: evChan}
	m.mu.Lock()
	m.wm = mw
	m.stopChan = make(chan struct{})
	m.host = module_test.NewMockModuleHost()
	m.mu.Unlock()

	go m.watchEvents(context.Background())
	// Give it a moment to process the event
	// It should exit when channel closes

	err := m.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
}

func TestWorkspaceModuleWatchEventsNoWM(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = nil
	m.stopChan = make(chan struct{})
	m.mu.Unlock()
	// Should return immediately
	m.watchEvents(context.Background())
}

// --- Render with mock WM ---

func TestWorkspaceModuleRenderWithMockWM(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWM{
		name: "mock",
		workspaces: []wm.Workspace{
			{ID: "1", Name: "main", Focused: true, Visible: true, Output: "DP-1"},
			{ID: "2", Name: "web", Visible: true, Output: "DP-1"},
			{ID: "3", Name: "music", Urgent: true, Output: "HDMI-1"},
		},
	}
	m.style = defaultConfig().Style
	m.segment = defaultConfig().Segment
	m.mu.Unlock()
	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	if len(tree.Root.Children) < 3 {
		t.Fatalf("expected at least 3 children, got %d", len(tree.Root.Children))
	}
}

func TestWorkspaceModuleRenderEmptyWorkspaces(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWM{name: "mock", workspaces: []wm.Workspace{}}
	m.style = defaultConfig().Style
	m.segment = defaultConfig().Segment
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root == nil {
		t.Fatal("expected non-nil root")
	}
}

func TestWorkspaceModuleRenderWorkspaceEmptyNameAndID(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWM{
		name: "mock",
		workspaces: []wm.Workspace{
			{ID: "", Name: "", Output: "DP-1"}, // Both empty - should be skipped
			{ID: "2", Name: "web", Visible: true, Output: "DP-1"},
		},
	}
	m.style = defaultConfig().Style
	m.segment = defaultConfig().Segment
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) != 1 {
		t.Errorf("expected 1 child (empty name/id skipped), got %d", len(tree.Root.Children))
	}
}

func TestWorkspaceModuleRenderWorkspaceNameNoID(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWM{
		name: "mock",
		workspaces: []wm.Workspace{
			{ID: "", Name: "custom-name", Visible: true, Output: "DP-1"},
		},
	}
	m.style = defaultConfig().Style
	m.segment = defaultConfig().Segment
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) < 1 {
		t.Fatal("expected at least 1 child")
	}
}

func TestWorkspaceModuleRenderUpdatesButtons(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWM{
		name:       "mock",
		workspaces: []wm.Workspace{{ID: "1", Name: "main", Focused: true, Visible: true, Output: "DP-1"}},
	}
	m.style = defaultConfig().Style
	m.segment = defaultConfig().Segment
	m.mu.Unlock()
	_, _ = m.Render(context.Background())
	m.mu.RLock()
	c1 := len(m.buttons)
	m.mu.RUnlock()
	_, _ = m.Render(context.Background())
	m.mu.RLock()
	c2 := len(m.buttons)
	m.mu.RUnlock()
	if c2 != c1 {
		t.Errorf("expected %d buttons reused, got %d", c1, c2)
	}
}

// --- Helpers ---

func TestOutputMatchesMonitorEmptyOutput(t *testing.T) {
	if outputMatchesMonitor("", "DP-1", "DisplayPort-1") {
		t.Error("expected false for empty output")
	}
}

func TestOutputMatchesMonitorNormalizedOnly(t *testing.T) {
	if !outputMatchesMonitor("DisplayPort-1", "DP-1", "") {
		t.Error("expected true for normalized match")
	}
	if outputMatchesMonitor("eDP-1", "DP-1", "DisplayPort-1") {
		t.Error("expected false for eDP vs DP")
	}
}

func TestWorkspaceActionPayloadEmpty(t *testing.T) {
	ws := wm.Workspace{ID: "", Name: ""}
	if workspaceActionPayload(ws) != "" {
		t.Errorf("expected empty, got %q", workspaceActionPayload(ws))
	}
}

func TestColorHexToModuleInvalid(t *testing.T) {
	for _, hex := range []string{"#xyz", "#12345", "#GGGGGG", "#zzzzzz", "#ffffffgggg"} {
		if colorHexToModule(hex) != nil {
			t.Errorf("expected nil for %q", hex)
		}
	}
}

func TestColorHexToModuleThreeChar(t *testing.T) {
	if colorHexToModule("#123") != nil {
		t.Error("expected nil for 3-char hex")
	}
}

// --- Button component ---

func TestWorkspaceButtonStyleActiveMonitor(t *testing.T) {
	style := StyleConfig{
		Padding:      [4]int{4, 4, 4, 4},
		BorderWidth:  1,
		ActiveBg:     "#4682b4ff",
		ActiveFg:     "#969696ff",
		ActiveBorder: "#3c3c3cff",
	}
	s := workspaceButtonStyle(style, wm.Workspace{ID: "3", Output: "DP-1"}, "DP-1", "DP-1")
	if s.Color == nil || s.Background == nil {
		t.Error("expected colors for active monitor workspace")
	}
}

func TestWorkspaceModuleConfigureEmptyMonitorID(t *testing.T) {
	m := New().(*Module)
	err := m.Configure(struct{ MonitorID string }{MonitorID: ""})
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
}

func TestOutputMatchesMonitorEmptyNormalized(t *testing.T) {
	// When normalizeOutputName returns empty (all non-alphanumeric chars)
	// but the original strings differ
	if outputMatchesMonitor("!!!", "---", "") {
		t.Error("expected false when normalized is empty and strings don't match exactly")
	}
}

func TestColorHexToModuleInvalidAlpha(t *testing.T) {
	// 8-char hex with invalid alpha byte
	c := colorHexToModule("#ffffffGG")
	if c != nil {
		t.Error("expected nil for invalid alpha")
	}
}

func TestWorkspaceModuleStartError(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wmType = wm.Type("invalid")
	m.mu.Unlock()
	err := m.Start(context.Background(), module_test.NewMockModuleHost())
	if err == nil {
		t.Error("expected error for invalid WM type")
	}
}

func TestWorkspaceModuleConfigureComponentConfigWithMonitor(t *testing.T) {
	m := New().(*Module)
	err := m.Configure(ComponentConfig{
		MonitorID:   "DP-3",
		MonitorName: "DP3",
	})
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	m.mu.RLock()
	if m.monitorID != "DP-3" || m.monitorName != "DP3" {
		t.Errorf("expected DP-3/DP3, got %q/%q", m.monitorID, m.monitorName)
	}
	m.mu.RUnlock()
}

func TestWorkspaceModuleRenderWithNilButtons(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.buttons = nil
	m.wm = &mockWM{
		name: "mock",
		workspaces: []wm.Workspace{
			{ID: "1", Name: "main", Focused: true, Visible: true, Output: "DP-1"},
		},
	}
	m.style = defaultConfig().Style
	m.segment = defaultConfig().Segment
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree.Root == nil || len(tree.Root.Children) < 1 {
		t.Error("expected non-nil tree with workspaces")
	}
}

func TestWorkspaceModuleWatchEventsNilHost(t *testing.T) {
	m := New().(*Module)
	evChan := make(chan wm.Event, 1)
	evChan <- wm.Event{Type: wm.EventWorkspaceChange}
	close(evChan)
	m.mu.Lock()
	m.wm = &mockWM{name: "mock", eventChan: evChan}
	m.stopChan = make(chan struct{})
	m.host = nil
	m.mu.Unlock()
	// Should not panic even with nil host
	m.watchEvents(context.Background())
}

func TestWorkspaceModuleConfigureEmptyMonitorIDAndName(t *testing.T) {
	m := New().(*Module)
	err := m.Configure(struct {
		MonitorID   string
		MonitorName string
	}{MonitorID: "", MonitorName: ""})
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
}

func TestWorkspaceModuleRenderFilterOutWorkspace(t *testing.T) {
	// Workspace on HDMI-1 should be filtered when monitorID is DP-1
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWM{
		name: "mock",
		workspaces: []wm.Workspace{
			{ID: "1", Name: "main", Focused: true, Visible: true, Output: "DP-1"},
			{ID: "2", Name: "web", Visible: true, Output: "HDMI-1"},
			{ID: "3", Name: "code", Visible: true, Output: "VGA-1"},
		},
	}
	m.style = defaultConfig().Style
	m.segment = defaultConfig().Segment
	m.monitorID = "DP-1"
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if len(tree.Root.Children) != 1 {
		t.Errorf("expected 1 filtered workspace, got %d", len(tree.Root.Children))
	}
}

func TestColorHexToModuleInvalidChannel(t *testing.T) {
	// Invalid hex chars in R channel
	if colorHexToModule("#GG0000") != nil {
		t.Error("expected nil for invalid R")
	}
	// Invalid hex chars in G channel
	if colorHexToModule("#00GG00") != nil {
		t.Error("expected nil for invalid G")
	}
	// Invalid hex chars in B channel
	if colorHexToModule("#0000GG") != nil {
		t.Error("expected nil for invalid B")
	}
}

func TestWorkspaceModuleStopNilWM(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.stopChan = nil
	m.wm = nil
	m.mu.Unlock()
	err := m.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
}

func TestWorkspaceModuleWatchEventsStopChan(t *testing.T) {
	m := New().(*Module)
	stopChan := make(chan struct{})
	m.mu.Lock()
	m.wm = &mockWM{name: "mock", eventChan: make(chan wm.Event)}
	m.stopChan = stopChan
	m.mu.Unlock()

	close(stopChan)                     // close before starting
	m.watchEvents(context.Background()) // should exit immediately
}

func TestWorkspaceModuleWatchEventsProcessesEvent(t *testing.T) {
	m := New().(*Module)
	evChan := make(chan wm.Event, 1)
	evChan <- wm.Event{Type: wm.EventWorkspaceChange}
	close(evChan)
	host := module_test.NewMockModuleHost()
	m.mu.Lock()
	m.wm = &mockWM{name: "mock", eventChan: evChan}
	m.stopChan = make(chan struct{})
	m.host = host
	m.mu.Unlock()

	// Run watchEvents synchronously (it will exit when channel closes)
	m.watchEvents(context.Background())

	// The event should have triggered Schedule
	if len(host.ScheduledFns) == 0 {
		t.Error("expected at least one Schedule call from event")
	}
}

func TestWorkspaceButtonStyleInactive(t *testing.T) {
	style := StyleConfig{
		Padding:        [4]int{4, 4, 4, 4},
		BorderWidth:    1,
		InactiveBg:     "#212529ff",
		InactiveFg:     "#495057ff",
		InactiveBorder: "#343a40ff",
	}
	s := workspaceButtonStyle(style, wm.Workspace{ID: "4", Output: "HDMI-1"}, "DP-1", "DP-1")
	if s.Color == nil || s.Background == nil {
		t.Error("expected colors for inactive workspace")
	}
}

func TestWorkspaceButtonComponentTriggerWithCallback(t *testing.T) {
	style := module.Style{}
	c := NewWorkspaceButtonComponent("1", "test", "1", style)
	called := false
	c.Trigger(context.Background(), func() { called = true })
	if c.TriggerCalls() != 1 {
		t.Errorf("TriggerCalls() = %d, want 1", c.TriggerCalls())
	}
	if !called {
		t.Error("expected callback to be called")
	}
}

func TestWorkspaceButtonComponentGetLayout(t *testing.T) {
	c := NewWorkspaceButtonComponent("1", "test", "1", module.Style{})
	layout := c.GetLayout()
	_ = layout // just ensure it doesn't panic
}

func TestWorkspaceButtonComponentHandle(t *testing.T) {
	c := NewWorkspaceButtonComponent("1", "test", "1", module.Style{})
	result := c.Handle(context.Background(), components.Event{})
	if result {
		t.Error("Handle should return false")
	}
}

func TestWorkspaceModuleStopClearsWM(t *testing.T) {
	m := New().(*Module)
	mw := &mockWM{name: "mock"}
	m.mu.Lock()
	m.wm = mw
	m.stopChan = make(chan struct{})
	m.mu.Unlock()
	err := m.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}
	m.mu.RLock()
	if m.wm != nil {
		t.Error("expected wm to be cleared")
	}
	m.mu.RUnlock()
	if !mw.closed {
		t.Error("expected mock WM Close called")
	}
}

func TestWorkspaceModuleSwitchWorkspaceNoWM(t *testing.T) {
	m := New().(*Module)
	err := m.SwitchWorkspace("1")
	if err == nil {
		t.Error("expected error when no WM available")
	}
}

func TestWorkspaceModuleSwitchWorkspaceWithMockWM(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWM{name: "mock"}
	m.mu.Unlock()
	err := m.SwitchWorkspace("1")
	if err != nil {
		t.Errorf("SwitchWorkspace() error: %v", err)
	}
}

func TestWorkspaceModuleHandleEventWithMockWM(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWM{name: "mock"}
	m.mu.Unlock()
	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "2"})
	if !result {
		t.Error("expected true for valid event with mock WM")
	}
}

// --- Existing essential tests ---

func TestWorkspaceModuleNew(t *testing.T) {
	if New() == nil {
		t.Fatal("New() returned nil")
	}
}

func TestWorkspaceModuleImplementsModule(t *testing.T) {
	var _ module.Component = New()
}

func TestWorkspaceModuleSetBackend(t *testing.T) {
	m := New().(*Module)
	m.SetBackend(wm.WMTypeI3)
	m.mu.RLock()
	if m.wmType != wm.WMTypeI3 {
		t.Errorf("expected WMTypeI3, got %s", m.wmType)
	}
	m.mu.RUnlock()
}

func TestWorkspaceButtonStyleFocused(t *testing.T) {
	style := StyleConfig{
		Padding:       [4]int{4, 4, 4, 4},
		BorderWidth:   1,
		FocusedFg:     "#ffffffff",
		FocusedBg:     "#0064c8ff",
		FocusedBorder: "#0096ffff",
	}
	s := workspaceButtonStyle(style, wm.Workspace{ID: "1", Focused: true}, "DP-1", "DP-1")
	if s.Color == nil || s.Background == nil {
		t.Error("expected colors for focused")
	}
}

func TestWorkspaceButtonStyleUrgent(t *testing.T) {
	style := StyleConfig{
		Padding:       [4]int{4, 4, 4, 4},
		BorderWidth:   1,
		FocusedFg:     "#ffffffff",
		FocusedBg:     "#0064c8ff",
		FocusedBorder: "#0096ffff",
		UrgentFg:      "#ffffffff",
		UrgentBg:      "#ff0000ff",
		UrgentBorder:  "#ff0000ff",
	}
	// Focused overrides urgent (priority 1 > 2)
	s := workspaceButtonStyle(style, wm.Workspace{ID: "2", Focused: true, Urgent: true}, "DP-1", "DP-2")
	if s.Color == nil || s.Background == nil {
		t.Error("expected colors for focused")
	}
	// Verify focused background (blue), not urgent (red)
	if s.Background.R != 0 || s.Background.G != 100 || s.Background.B != 200 {
		t.Errorf("expected focused background #0064c8, got #%02x%02x%02x", s.Background.R, s.Background.G, s.Background.B)
	}
}

func TestNormalizeOutputName(t *testing.T) {
	tests := []struct{ input, expected string }{
		{"", ""},
		{"DP-1", "dp1"},
		{"  HDmi-1  ", "hdmi1"},
		{"DisplayPort-1", "dp1"},
		{"display port-1", "dp1"},
		{"HDMI-A-1", "hdmi1"},
		{"HDMI-1", "hdmi1"},
		{"eDP-1", "edp1"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if result := normalizeOutputName(tt.input); result != tt.expected {
				t.Errorf("normalizeOutputName(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestWorkspaceNumber(t *testing.T) {
	tests := []struct{ input, expected string }{
		{"1", "1"}, {"10", "10"}, {"2:web", "2"}, {"abc", ""}, {"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if result := workspaceNumber(tt.input); result != tt.expected {
				t.Errorf("workspaceNumber(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestActiveOutputID(t *testing.T) {
	ws := []wm.Workspace{
		{ID: "1", Focused: false, Output: "DP-1"},
		{ID: "2", Focused: true, Output: "HDMI-1"},
	}
	if activeOutputID(ws) != "HDMI-1" {
		t.Errorf("expected HDMI-1")
	}
}

func TestActiveOutputIDNone(t *testing.T) {
	if activeOutputID([]wm.Workspace{}) != "" {
		t.Error("expected empty")
	}
}

func TestWorkspaceModuleRenderNoWM(t *testing.T) {
	m := New()
	tree, _ := m.Render(context.Background())
	if tree.Root == nil || tree.Root.Children[0].Text != "No WM" {
		t.Error("expected No WM message")
	}
}

func TestWorkspaceModuleRenderError(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWMGetError{}
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree != nil {
		t.Error("expected nil tree for socket not found")
	}
}

func TestWorkspaceModuleRenderOtherError(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWMOtherError{}
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	if tree == nil || len(tree.Root.Children) != 2 || tree.Root.Children[1].Text != "workspace" {
		t.Error("expected error display")
	}
}

func TestWorkspaceModuleConfigure(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.style = StyleConfig{FocusedBg: "#old"}
	m.mu.Unlock()
	err := m.Configure(ComponentConfig{Style: StyleConfig{FocusedBg: "#new"}})
	if err != nil {
		t.Fatalf("Configure() error: %v", err)
	}
	m.mu.RLock()
	if m.style.FocusedBg != "#new" {
		t.Errorf("expected #new, got %q", m.style.FocusedBg)
	}
	m.mu.RUnlock()
}

func TestWorkspaceModuleConfigureNil(t *testing.T) {
	m := New().(*Module)
	if err := m.Configure(nil); err != nil {
		t.Errorf("Configure(nil) error: %v", err)
	}
}

func TestWorkspaceModuleConfigureWrongType(t *testing.T) {
	m := New().(*Module)
	if err := m.Configure("wrong"); err != nil {
		t.Errorf("Configure(wrong) error: %v", err)
	}
}

func TestWorkspaceModuleHandleEventWrongType(t *testing.T) {
	m := New().(*Module)
	if m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventMotion, Payload: "1"}) {
		t.Error("expected false")
	}
}

func TestWorkspaceModuleHandleEventEmptyPayload(t *testing.T) {
	m := New().(*Module)
	if m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: ""}) {
		t.Error("expected false")
	}
}

func TestWorkspaceModuleHandleEventNoWM(t *testing.T) {
	m := New().(*Module)
	if m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "1"}) {
		t.Error("expected false")
	}
}

func TestOutputMatchesMonitor(t *testing.T) {
	if !outputMatchesMonitor("DP-1", "DP-1", "DisplayPort-1") {
		t.Fatal("expected exact ID match")
	}
	if !outputMatchesMonitor("DisplayPort-1", "DP-1", "DisplayPort-1") {
		t.Fatal("expected exact name match")
	}
	if !outputMatchesMonitor("DisplayPort-1", "DP-1", "") {
		t.Fatal("expected normalized match")
	}
	if !outputMatchesMonitor("HDMI-A-1", "HDMI-1", "") {
		t.Fatal("expected hdmi-a to hdmi match")
	}
	if outputMatchesMonitor("eDP-1", "DP-1", "DisplayPort-1") {
		t.Fatal("did not expect non-match")
	}
}

func TestWorkspaceTextUsesID(t *testing.T) {
	if workspaceText(wm.Workspace{ID: "1", Name: "main"}) != "1" {
		t.Error("expected '1'")
	}
}

func TestWorkspaceTextUsesNameWhenIDEmpty(t *testing.T) {
	if workspaceText(wm.Workspace{Name: "web"}) != "web" {
		t.Error("expected 'web'")
	}
}

func TestWorkspaceTextEmptyIDAndName(t *testing.T) {
	if workspaceText(wm.Workspace{}) != "" {
		t.Error("expected empty")
	}
}

func TestWorkspaceTextNumberFromName(t *testing.T) {
	if workspaceText(wm.Workspace{Name: "2:web"}) != "2" {
		t.Error("expected '2'")
	}
}

func TestWorkspaceActionPayloadID(t *testing.T) {
	if workspaceActionPayload(wm.Workspace{ID: "1"}) != "1" {
		t.Error("expected '1'")
	}
}

func TestWorkspaceActionPayloadName(t *testing.T) {
	if workspaceActionPayload(wm.Workspace{Name: "web"}) != "web" {
		t.Error("expected 'web'")
	}
}

func TestColorHexToModuleValid(t *testing.T) {
	c := colorHexToModule("#ff8040")
	if c == nil || c.R != 255 || c.G != 128 || c.B != 64 {
		t.Error("expected valid color")
	}
}

func TestColorHexToModuleNil(t *testing.T) {
	if colorHexToModule("") != nil {
		t.Error("expected nil")
	}
}

func TestWorkspaceButtonComponentKey(t *testing.T) {
	c := NewWorkspaceButtonComponent("1", "test", "1", module.Style{})
	if c.Key() != "1" {
		t.Errorf("Key() = %q, want '1'", c.Key())
	}
}

func TestWorkspaceButtonComponentSetState(t *testing.T) {
	c := NewWorkspaceButtonComponent("1", "test", "1", module.Style{})
	c.SetState("test2", "2", module.Style{})
	if c.Key() != "1" {
		t.Error("key should not change")
	}
	tree, _ := c.Render(context.Background())
	if tree.Root.Children[0].Text != "test2" {
		t.Errorf("expected 'test2', got %q", tree.Root.Children[0].Text)
	}
}

func TestWorkspaceButtonComponentRender(t *testing.T) {
	c := NewWorkspaceButtonComponent("1", "test", "1", module.Style{})
	tree, _ := c.Render(context.Background())
	if !tree.Root.Children[0].Interactive {
		t.Error("expected interactive when payload non-empty")
	}
}

func TestWorkspaceButtonComponentNonInteractive(t *testing.T) {
	c := NewWorkspaceButtonComponent("1", "test", "", module.Style{})
	tree, _ := c.Render(context.Background())
	if tree.Root.Children[0].Interactive {
		t.Error("expected non-interactive when payload empty")
	}
}

func TestWorkspaceOnActiveMonitorOutputMatch(t *testing.T) {
	if !workspaceOnActiveMonitor(wm.Workspace{Output: "DP-1"}, "DP-1", "") {
		t.Error("expected true when output matches monitorID")
	}
}

func TestOutputMatchesMonitorNormalizedMutual(t *testing.T) {
	// Test when both need normalization
	if !outputMatchesMonitor("DisplayPort-1", "DisplayPort-1", "") {
		t.Error("expected match")
	}
}

func TestColorHexToModuleSixChar(t *testing.T) {
	c := colorHexToModule("#ffffff")
	if c == nil || c.R != 255 || c.G != 255 || c.B != 255 || c.A != 255 {
		t.Error("expected white")
	}
}

func TestColorHexToModuleInvalidLength(t *testing.T) {
	if colorHexToModule("#123") != nil {
		t.Error("expected nil for 3-char")
	}
	if colorHexToModule("#123456789") != nil {
		t.Error("expected nil for 9-char")
	}
}

func TestWorkspaceModuleRenderWithMonitorID(t *testing.T) {
	m := New().(*Module)
	m.mu.Lock()
	m.wm = &mockWM{
		name: "mock",
		workspaces: []wm.Workspace{
			{ID: "1", Name: "main", Focused: true, Visible: true, Output: "DP-1"},
			{ID: "2", Name: "web", Visible: true, Output: "HDMI-1"},
		},
	}
	m.style = defaultConfig().Style
	m.segment = defaultConfig().Segment
	m.monitorID = "DP-1"
	m.mu.Unlock()
	tree, _ := m.Render(context.Background())
	// Should only show DP-1 workspaces
	if len(tree.Root.Children) != 1 {
		t.Errorf("expected 1 filtered workspace, got %d", len(tree.Root.Children))
	}
}

func TestWorkspaceOnActiveMonitor(t *testing.T) {
	if !workspaceOnActiveMonitor(wm.Workspace{Output: "DP-1"}, "", "DP-1") {
		t.Error("expected true for matching activeOutput")
	}
	// Empty output with monitorID set and no activeOutput returns true
	if !workspaceOnActiveMonitor(wm.Workspace{Output: ""}, "DP-1", "") {
		t.Error("expected true for empty output with monitorID")
	}
	// Neither set
	if workspaceOnActiveMonitor(wm.Workspace{Output: "DP-1"}, "", "") {
		t.Error("expected false when both activeOutput and monitorID are empty")
	}
}

func TestDefaultConfigFocusedContrastReadable(t *testing.T) {
	cfg := defaultConfig()
	contrast := contrastRatioHex(cfg.Style.FocusedBg, cfg.Style.FocusedFg)
	if contrast < 3.0 {
		t.Fatalf("focused contrast %.2f is below 3.0", contrast)
	}
}

func contrastRatioHex(a, b string) float64 {
	l1 := relativeLuminanceHex(a)
	l2 := relativeLuminanceHex(b)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func relativeLuminanceHex(hexColor string) float64 {
	value := strings.TrimSpace(strings.TrimPrefix(hexColor, "#"))
	if len(value) != 6 && len(value) != 8 {
		return 0
	}
	r, ok := parseHexByte(value[0:2])
	if !ok {
		return 0
	}
	g, ok := parseHexByte(value[2:4])
	if !ok {
		return 0
	}
	b, ok := parseHexByte(value[4:6])
	if !ok {
		return 0
	}
	rl := linearizedChannel(r)
	gl := linearizedChannel(g)
	bl := linearizedChannel(b)
	return 0.2126*rl + 0.7152*gl + 0.0722*bl
}

func linearizedChannel(v uint8) float64 {
	c := float64(v) / 255.0
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func TestWorkspaceButtonRenderTreeHasModuleNameAfterFlatten(t *testing.T) {
	// Simulate what the framework does: workspace Module returns a tree,
	// moduleBase sets ModuleName="workspace", FlattenRenderTree processes it.
	style := defaultConfig().Style
	segment := defaultConfig().Segment
	s := workspaceButtonStyle(style, wm.Workspace{ID: "1", Focused: true}, "", "")

	button := NewWorkspaceButtonComponent("1", "1", "1", s)
	btnTree, _ := button.Render(context.Background())
	if btnTree.Root == nil {
		t.Fatal("button render returned nil root")
	}

	// Build the workspace module's render tree
	moduleTree := &components.RenderTree{
		Root: &components.RenderNode{
			Type:       components.RenderNodeContainer,
			ModuleName: "workspace", // set by moduleBase
			Style: components.RenderStyle{
				Background:   styleColor(segment.Background),
				BorderRadius: segment.BorderRadius,
				SeparatorBg:  styleColor(segment.SeparatorBackground),
			},
			Children: []*components.RenderNode{btnTree.Root},
		},
	}

	// Wrap in the app shell (Flex container, no ModuleName)
	appTree := &components.RenderTree{
		Root: &components.RenderNode{
			Type: components.RenderNodeContainer,
			Style: components.RenderStyle{
				Direction: "row",
				Justify:   "space-between",
				Gap:       0,
			},
			Children: []*components.RenderNode{
				moduleTree.Root,
				{Type: components.RenderNodeText, Text: "dummy-metrics"},
			},
		},
	}

	// Flatten as the framework does
	flattened := ui.FlattenRenderTree(appTree)
	if len(flattened) == 0 {
		t.Fatal("FlattenRenderTree returned empty")
	}

	assertFlattenedWorkspaceButton(t, flattened)
}

func assertFlattenedWorkspaceButton(t *testing.T, flattened []*components.RenderTree) {
	t.Helper()
	// Find the tree containing the workspace button
	var found bool
	for _, ft := range flattened {
		if ft.Root == nil {
			continue
		}
		if len(ft.Root.Children) == 0 {
			continue
		}
		// Check if this child has the workspace module's markers
		child := ft.Root.Children[0]
		if child.ModuleName == "workspace" {
			// Verify the button container has ModuleName propagated
			if len(child.Children) > 0 {
				assertWorkspaceButtonMarkers(t, child.Children[0])
				found = true
			}
		}
	}
	if !found {
		t.Error("could not find workspace button with ModuleName='workspace' in flattened tree")
	}
}

func assertWorkspaceButtonMarkers(t *testing.T, btn *components.RenderNode) {
	t.Helper()
	if btn.ModuleName != "workspace" {
		t.Errorf("button container ModuleName = %q, want 'workspace'", btn.ModuleName)
	}
	if !btn.Interactive {
		t.Error("button container should be interactive")
	}
	if btn.EventPayload != "1" {
		t.Errorf("button container EventPayload = %q, want '1'", btn.EventPayload)
	}
}

func TestFlattenRenderTreePropagatesModuleNameToButtonText(t *testing.T) {
	segment := defaultConfig().Segment
	style := defaultConfig().Style
	s := workspaceButtonStyle(style, wm.Workspace{ID: "3", Focused: true, Urgent: false}, "", "")

	button := NewWorkspaceButtonComponent("3", "3", "3", s)
	btnTree, _ := button.Render(context.Background())

	moduleTree := &components.RenderTree{
		Root: &components.RenderNode{
			Type:       components.RenderNodeContainer,
			ModuleName: "workspace",
			Style: components.RenderStyle{
				Background:  styleColor(segment.Background),
				SeparatorBg: styleColor(segment.SeparatorBackground),
			},
			Children: []*components.RenderNode{btnTree.Root},
		},
	}

	flattened := ui.FlattenRenderTree(moduleTree)
	if len(flattened) == 0 {
		t.Fatal("expected non-empty flattened tree")
	}

	// The flattened root should be the button container with ModuleName="workspace"
	for _, ft := range flattened {
		if ft.Root != nil && ft.Root.ModuleName == "workspace" {
			// Button container's text child should also inherit ModuleName
			if len(ft.Root.Children) == 0 {
				t.Error("button container has no children")
				return
			}
			textNode := ft.Root.Children[0]
			if textNode.ModuleName != "workspace" {
				t.Errorf("text node ModuleName = %q, want 'workspace'", textNode.ModuleName)
			}
			if !textNode.Interactive {
				t.Error("text node should be interactive")
			}
			if textNode.EventPayload != "3" {
				t.Errorf("text node EventPayload = %q, want '3'", textNode.EventPayload)
			}
			return
		}
	}
	t.Error("did not find button container with ModuleName='workspace' in flattened tree")
}

func styleColor(c *shared.ColorConfig) *components.RenderColor {
	if c == nil {
		return nil
	}
	return &components.RenderColor{R: c.R, G: c.G, B: c.B, A: c.A}
}
