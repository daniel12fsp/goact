package workspace

import (
	"context"
	"math"
	"strings"
	"testing"

	module "bar/components"
	wm "bar/components/wm"
)

func TestWorkspaceModuleNew(t *testing.T) {
	m := New()
	if m == nil {
		t.Fatal("New() returned nil")
	}
}

func TestWorkspaceModuleImplementsModule(t *testing.T) {
	var _ module.Component = New()
}

func TestWorkspaceModuleConfigureNil(t *testing.T) {
	m := New().(*WorkspaceModule)

	err := m.Configure(nil)
	if err != nil {
		t.Errorf("Configure(nil) returned error: %v", err)
	}
}

func TestWorkspaceModuleConfigureWrongType(t *testing.T) {
	m := New().(*WorkspaceModule)

	err := m.Configure("not a config")
	if err != nil {
		t.Errorf("Configure(wrong type) returned error: %v", err)
	}
}

func TestWorkspaceModuleConfigureMonitorOnly(t *testing.T) {
	m := New().(*WorkspaceModule)

	err := m.Configure(struct {
		MonitorID   string
		MonitorName string
	}{MonitorID: "DP-1", MonitorName: "DisplayPort-1"})
	if err != nil {
		t.Fatalf("Configure(monitor only) returned error: %v", err)
	}

	m.mu.RLock()
	monitorID := m.monitorID
	monitorName := m.monitorName
	m.mu.RUnlock()

	if monitorID != "DP-1" {
		t.Fatalf("expected monitor ID DP-1, got %q", monitorID)
	}
	if monitorName != "DisplayPort-1" {
		t.Fatalf("expected monitor name DisplayPort-1, got %q", monitorName)
	}
}

func TestWorkspaceModuleConfigureDoesNotClearMonitorAssignment(t *testing.T) {
	m := New().(*WorkspaceModule)

	err := m.Configure(struct {
		MonitorID   string
		MonitorName string
	}{MonitorID: "DP-1", MonitorName: "DisplayPort-1"})
	if err != nil {
		t.Fatalf("Configure(monitor) returned error: %v", err)
	}

	err = m.Configure(ComponentConfig{})
	if err != nil {
		t.Fatalf("Configure(empty component config) returned error: %v", err)
	}

	m.mu.RLock()
	monitorID := m.monitorID
	monitorName := m.monitorName
	m.mu.RUnlock()

	if monitorID != "DP-1" {
		t.Fatalf("expected monitor ID DP-1, got %q", monitorID)
	}
	if monitorName != "DisplayPort-1" {
		t.Fatalf("expected monitor name DisplayPort-1, got %q", monitorName)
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
		t.Fatal("expected normalized displayport to dp match")
	}
	if !outputMatchesMonitor("HDMI-A-1", "HDMI-1", "") {
		t.Fatal("expected normalized hdmi-a to hdmi match")
	}
	if outputMatchesMonitor("eDP-1", "DP-1", "DisplayPort-1") {
		t.Fatal("did not expect non-matching output")
	}
}

func TestWorkspaceModuleRenderNoWM(t *testing.T) {
	m := New()

	tree, err := m.Render(context.Background())
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}

	if tree == nil || tree.Root == nil {
		t.Fatal("expected non-nil tree")
	}
	if tree.Root.Type != module.NodeContainer {
		t.Errorf("expected NodeContainer, got %d", tree.Root.Type)
	}
	if len(tree.Root.Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(tree.Root.Children))
	}
}

func TestWorkspaceModuleRenderNoWMShowsMessage(t *testing.T) {
	m := New()

	tree, _ := m.Render(context.Background())

	child := tree.Root.Children[0]
	if child.Type != module.NodeText {
		t.Errorf("expected text node, got %d", child.Type)
	}
	if child.Text != "No WM" {
		t.Errorf("expected 'No WM', got '%s'", child.Text)
	}
}

func TestWorkspaceModuleSetBackend(t *testing.T) {
	m := New().(*WorkspaceModule)

	m.SetBackend(wm.WMTypeI3)
	m.mu.RLock()
	wt := m.wmType
	m.mu.RUnlock()

	if wt != wm.WMTypeI3 {
		t.Errorf("expected WMTypeI3, got %s", wt)
	}
}

func TestWorkspaceModuleSetBackendAuto(t *testing.T) {
	m := New().(*WorkspaceModule)

	m.SetBackend(wm.WMTypeAuto)
	m.mu.RLock()
	wt := m.wmType
	m.mu.RUnlock()

	if wt != wm.WMTypeAuto {
		t.Errorf("expected WMTypeAuto, got %s", wt)
	}
}

func TestWorkspaceModuleHandleEventWrongType(t *testing.T) {
	m := New().(*WorkspaceModule)

	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventMotion, Payload: "1"})
	if result {
		t.Error("expected false for wrong event type")
	}
}

func TestWorkspaceModuleHandleEventEmptyPayload(t *testing.T) {
	m := New().(*WorkspaceModule)

	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: ""})
	if result {
		t.Error("expected false for empty payload")
	}
}

func TestWorkspaceModuleHandleEventNoWM(t *testing.T) {
	m := New().(*WorkspaceModule)

	result := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "1"})
	if result {
		t.Error("expected false when no WM available")
	}
}

func TestWorkspaceButtonStyleVisible(t *testing.T) {
	style := WorkspaceStyleConfig{
		Padding:       [4]int{4, 4, 4, 4},
		BorderWidth:   1,
		FocusedFg:     "#ffffffff",
		FocusedBg:     "#0064c8ff",
		FocusedBorder: "#0096ffff",
	}

	ws := wm.Workspace{ID: "1", Focused: true}
	style_result := workspaceButtonStyle(style, ws, "DP-1", "DP-1")

	if style_result.Color == nil {
		t.Error("expected color for visible workspace")
	}
	if style_result.Background == nil {
		t.Error("expected background for visible workspace")
	}
}

func TestWorkspaceButtonStyleUrgent(t *testing.T) {
	style := WorkspaceStyleConfig{
		Padding:     [4]int{4, 4, 4, 4},
		BorderWidth: 1,
		UrgentFg:    "#ffffffff",
		UrgentBg:    "#ff0000ff",
	}

	ws := wm.Workspace{ID: "2", Urgent: true}
	style_result := workspaceButtonStyle(style, ws, "DP-1", "DP-2")

	if style_result.Color == nil {
		t.Error("expected color for urgent workspace")
	}
	if style_result.Background == nil {
		t.Error("expected background for urgent workspace")
	}
}

func TestWorkspaceButtonStyleActiveMonitorInactiveWorkspace(t *testing.T) {
	style := WorkspaceStyleConfig{
		Padding:      [4]int{4, 4, 4, 4},
		BorderWidth:  1,
		ActiveBg:     "#4682b4ff",
		ActiveFg:     "#969696ff",
		ActiveBorder: "#3c3c3cff",
	}

	ws := wm.Workspace{ID: "3", Output: "DP-1"}
	style_result := workspaceButtonStyle(style, ws, "DP-1", "DP-1")

	if style_result.Color == nil {
		t.Error("expected color for active monitor inactive workspace")
	}
	if style_result.Background == nil {
		t.Error("expected background for active monitor inactive workspace")
	}
}

func TestWorkspaceButtonStyleInactiveMonitor(t *testing.T) {
	style := WorkspaceStyleConfig{
		Padding:        [4]int{4, 4, 4, 4},
		BorderWidth:    1,
		InactiveBg:     "#212529ff",
		InactiveFg:     "#495057ff",
		InactiveBorder: "#343a40ff",
	}

	ws := wm.Workspace{ID: "4", Output: "HDMI-1"}
	styleResult := workspaceButtonStyle(style, ws, "DP-1", "DP-1")

	if styleResult.Color == nil {
		t.Error("expected color for inactive monitor workspace")
	}
	if styleResult.Background == nil {
		t.Error("expected background for inactive monitor workspace")
	}
}

func TestWorkspaceButtonStyleUrgentOverridesAllStates(t *testing.T) {
	style := WorkspaceStyleConfig{
		Padding:      [4]int{4, 4, 4, 4},
		BorderWidth:  1,
		UrgentBg:     "#ff4757ff",
		UrgentFg:     "#ffffffff",
		UrgentBorder: "#ff6b78ff",
	}

	ws := wm.Workspace{ID: "9", Output: "HDMI-1", Focused: true, Urgent: true}
	styleResult := workspaceButtonStyle(style, ws, "DP-1", "DP-1")

	if styleResult.Color == nil {
		t.Error("expected urgent color")
	}
	if styleResult.Background == nil {
		t.Error("expected urgent background")
	}
}

func TestWorkspaceTextUsesID(t *testing.T) {
	ws := wm.Workspace{ID: "1", Name: "main"}

	text := workspaceText(ws)
	if text != "1" {
		t.Errorf("expected '1', got '%s'", text)
	}
}

func TestWorkspaceTextUsesNameWhenIDEmpty(t *testing.T) {
	ws := wm.Workspace{Name: "web"}

	text := workspaceText(ws)
	if text != "web" {
		t.Errorf("expected 'web', got '%s'", text)
	}
}

func TestWorkspaceTextEmptyIDAndName(t *testing.T) {
	ws := wm.Workspace{}

	text := workspaceText(ws)
	if text != "" {
		t.Errorf("expected empty, got '%s'", text)
	}
}

func TestWorkspaceTextNumberFromName(t *testing.T) {
	ws := wm.Workspace{Name: "2:web"}

	text := workspaceText(ws)
	if text != "2" {
		t.Errorf("expected '2', got '%s'", text)
	}
}

func TestWorkspaceActionPayloadID(t *testing.T) {
	ws := wm.Workspace{ID: "1"}

	payload := workspaceActionPayload(ws)
	if payload != "1" {
		t.Errorf("expected '1', got '%s'", payload)
	}
}

func TestWorkspaceActionPayloadName(t *testing.T) {
	ws := wm.Workspace{Name: "web"}

	payload := workspaceActionPayload(ws)
	if payload != "web" {
		t.Errorf("expected 'web', got '%s'", payload)
	}
}

func TestWorkspaceNumber(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"1", "1"},
		{"10", "10"},
		{"2:web", "2"},
		{"abc", ""},
		{"", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := workspaceNumber(tt.input)
			if result != tt.expected {
				t.Errorf("workspaceNumber(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestWorkspaceNumberEdgeCases(t *testing.T) {
	number := workspaceNumber("0")
	if number != "0" {
		t.Errorf("expected '0', got '%s'", number)
	}

	number = workspaceNumber("999")
	if number != "999" {
		t.Errorf("expected '999', got '%s'", number)
	}
}

func TestColorHexToModule(t *testing.T) {
	modColor := colorHexToModule("#ff8040")
	if modColor == nil {
		t.Error("expected non-nil color")
		return
	}
	if modColor.R != 255 {
		t.Errorf("expected R=255, got %d", modColor.R)
	}
}

func TestColorHexToModuleNil(t *testing.T) {
	modColor := colorHexToModule("")
	if modColor != nil {
		t.Error("expected nil for nil config")
	}
}

func TestDefaultConfigFocusedContrastReadable(t *testing.T) {
	cfg := defaultConfig()

	contrast := contrastRatioHex(cfg.Style.FocusedBg, cfg.Style.FocusedFg)
	if contrast < 3.0 {
		t.Fatalf("focused workspace contrast %.2f is below 3.0", contrast)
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
