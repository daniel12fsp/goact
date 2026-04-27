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
		Padding:        [4]int{4, 4, 4, 4},
		BorderWidth:    1,
		SelectedFg:     "#ffffffff",
		SelectedBg:     "#0064c8ff",
		SelectedBorder: "#0096ffff",
	}

	ws := wm.Workspace{ID: "1", Visible: true}
	style_result := workspaceButtonStyle(style, ws)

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
	style_result := workspaceButtonStyle(style, ws)

	if style_result.Color == nil {
		t.Error("expected color for urgent workspace")
	}
	if style_result.Background == nil {
		t.Error("expected background for urgent workspace")
	}
}

func TestWorkspaceButtonStyleNormal(t *testing.T) {
	style := WorkspaceStyleConfig{
		Padding:      [4]int{4, 4, 4, 4},
		BorderWidth:  1,
		NormalBg:     "#4682b4ff",
		NormalFg:     "#969696ff",
		NormalBorder: "#3c3c3cff",
	}

	ws := wm.Workspace{ID: "3"}
	style_result := workspaceButtonStyle(style, ws)

	if style_result.Color == nil {
		t.Error("expected color for normal workspace")
	}
	if style_result.Background == nil {
		t.Error("expected background for normal workspace")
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

	contrast := contrastRatioHex(cfg.Style.SelectedBg, cfg.Style.SelectedFg)
	if contrast < 4.5 {
		t.Fatalf("focused workspace contrast %.2f is below 4.5", contrast)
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
