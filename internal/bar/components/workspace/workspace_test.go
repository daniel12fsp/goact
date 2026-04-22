package workspace

import (
	"context"
	"testing"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/shared"
	wm "my_bar/internal/bar/components/wm"
)

func TestWorkspaceModuleNew(t *testing.T) {
	m := New()
	if m == nil {
		t.Fatal("New() returned nil")
	}
}

func TestWorkspaceModuleImplementsModule(t *testing.T) {
	var _ module.Module = New()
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
		SelectedFg:     &shared.ColorConfig{R: 255, G: 255, B: 255, A: 255},
		SelectedBg:     &shared.ColorConfig{R: 0, G: 100, B: 200, A: 255},
		SelectedBorder: &shared.ColorConfig{R: 0, G: 150, B: 255, A: 255},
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
		UrgentFg:    &shared.ColorConfig{R: 255, G: 255, B: 255, A: 255},
		UrgentBg:    &shared.ColorConfig{R: 255, G: 0, B: 0, A: 255},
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
		NormalBg:     &shared.ColorConfig{R: 70, G: 130, B: 180, A: 255},
		NormalFg:     &shared.ColorConfig{R: 150, G: 150, B: 150, A: 255},
		NormalBorder: &shared.ColorConfig{R: 60, G: 60, B: 60, A: 255},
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

func TestColorConfigToModule(t *testing.T) {
	cfg := &shared.ColorConfig{R: 255, G: 128, B: 64, A: 255}

	modColor := colorConfigToModule(cfg)
	if modColor == nil {
		t.Error("expected non-nil color")
		return
	}
	if modColor.R != 255 {
		t.Errorf("expected R=255, got %d", modColor.R)
	}
}

func TestColorConfigToModuleNil(t *testing.T) {
	modColor := colorConfigToModule(nil)
	if modColor != nil {
		t.Error("expected nil for nil config")
	}
}
