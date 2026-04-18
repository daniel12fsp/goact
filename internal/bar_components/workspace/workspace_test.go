package workspace

import (
	"context"
	"io"
	"testing"
	"time"

	"my_bar/internal/config"
	"my_bar/internal/bar_components"
	"my_bar/internal/wm"
)

func TestWorkspaceModuleName(t *testing.T) {
	m := New()
	if m.Name() != "workspace" {
		t.Errorf("expected name 'workspace', got '%s'", m.Name())
	}
}

func TestWorkspaceModuleCapabilities(t *testing.T) {
	m := New()
	caps := m.Capabilities()

	if len(caps) != 1 {
		t.Fatalf("expected 1 capability, got %d", len(caps))
	}

	if caps[0] != module.CapIPC {
		t.Errorf("expected capability CapIPC, got %s", caps[0])
	}
}

func TestWorkspaceModuleOutputNoWM(t *testing.T) {
	m := New()
	ctx := context.Background()

	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatalf("Output() returned error: %v", err)
	}

	if tree.Root == nil {
		t.Fatal("Root node is nil")
	}

	if tree.Root.Type != module.NodeContainer {
		t.Errorf("expected root type NodeContainer, got %d", tree.Root.Type)
	}

	if len(tree.Root.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(tree.Root.Children))
	}

	child := tree.Root.Children[0]
	if child.Type != module.NodeText {
		t.Errorf("expected child type NodeText, got %d", child.Type)
	}

	if child.Text != "No WM" {
		t.Errorf("expected text 'No WM', got '%s'", child.Text)
	}
}

func TestWorkspaceModuleLifecycle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	m := New().(*WorkspaceModule)
	m.wmType = wm.WMTypeGeneric

	mockHost := &mockModuleHost{}

	err := m.Start(ctx, mockHost)
	if err != nil {
		t.Fatalf("Start() returned error: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	err = m.Stop()
	if err != nil {
		t.Fatalf("Stop() returned error: %v", err)
	}
}

func TestWorkspaceModuleSetBackend(t *testing.T) {
	m := New().(*WorkspaceModule)

	m.SetBackend(wm.WMTypeAuto)

	if m.wmType != wm.WMTypeAuto {
		t.Errorf("expected wmType 'auto', got '%s'", m.wmType)
	}
}

func TestWorkspaceModuleRegistration(t *testing.T) {
	mod := New()
	if mod.Name() != "workspace" {
		t.Errorf("workspace module not properly registered")
	}
}

func TestWorkspaceModuleDefaultStyle(t *testing.T) {
	m := New().(*WorkspaceModule)

	m.mu.Lock()
	style := m.style
	m.mu.Unlock()

	if style.Padding != [4]int{4, 4, 4, 4} {
		t.Errorf("expected padding [4,4,4,4], got %v", style.Padding)
	}
	if style.BorderWidth != 1 {
		t.Errorf("expected border width 1, got %d", style.BorderWidth)
	}
	if style.SelectedFg == nil {
		t.Error("expected selected_fg to be set")
	}
	if style.SelectedBg == nil {
		t.Error("expected selected_bg to be set")
	}
	if style.SelectedBorder == nil {
		t.Error("expected selected_border to be set")
	}
	if style.NormalFg == nil {
		t.Error("expected normal_fg to be set")
	}
	if style.NormalBorder == nil {
		t.Error("expected normal_border to be set")
	}
}

func TestWorkspaceModuleConfigure(t *testing.T) {
	m := New().(*WorkspaceModule)

	cfg := &config.WorkspaceConfig{
		Enabled: true,
		Backend: "i3",
		Style: config.WorkspaceStyleConfig{
			Padding:        [4]int{5, 10, 5, 10},
			BorderWidth:    2,
			SelectedBg:     &config.ColorConfig{R: 50, G: 100, B: 200, A: 255},
			SelectedFg:     &config.ColorConfig{R: 255, G: 255, B: 255, A: 255},
			SelectedBorder: &config.ColorConfig{R: 100, G: 150, B: 255, A: 255},
			UrgentBg:       &config.ColorConfig{R: 255, G: 0, B: 0, A: 255},
			UrgentFg:       &config.ColorConfig{R: 255, G: 255, B: 255, A: 255},
			UrgentBorder:   &config.ColorConfig{R: 255, G: 50, B: 50, A: 255},
			NormalFg:       &config.ColorConfig{R: 150, G: 150, B: 150, A: 255},
			NormalBorder:   &config.ColorConfig{R: 60, G: 60, B: 60, A: 255},
		},
	}

	err := m.Configure(cfg)
	if err != nil {
		t.Fatalf("Configure() returned error: %v", err)
	}

	m.mu.Lock()
	style := m.style
	m.mu.Unlock()

	if style.Padding != [4]int{5, 10, 5, 10} {
		t.Errorf("expected padding [5,10,5,10], got %v", style.Padding)
	}
	if style.BorderWidth != 2 {
		t.Errorf("expected border width 2, got %d", style.BorderWidth)
	}
}

func TestWorkspaceModuleCreateNodeVisible(t *testing.T) {
	m := New().(*WorkspaceModule)

	ws := wm.Workspace{ID: "1", Name: "main", Visible: true}
	node := m.createWorkspaceNode(ws)

	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(node.Children))
	}

	child := node.Children[0]
	if child.Text != "main" {
		t.Errorf("expected text 'main', got '%s'", child.Text)
	}
	if child.Style.Padding != [4]int{4, 4, 4, 4} {
		t.Errorf("expected padding [4,4,4,4], got %v", child.Style.Padding)
	}
	if child.Style.BorderWidth != 1 {
		t.Errorf("expected border width 1, got %d", child.Style.BorderWidth)
	}
	if child.Style.Background == nil {
		t.Error("expected background color for visible workspace")
	}
	if child.Style.BorderColor == nil {
		t.Error("expected border color for visible workspace")
	}
	if !child.Interactive {
		t.Error("expected interactive node on visible workspace")
	}
	if child.EventPayload != "main" {
		t.Errorf("expected event payload 'main', got '%s'", child.EventPayload)
	}
}

func TestWorkspaceModuleCreateNodeUsesIDWhenNameMissing(t *testing.T) {
	m := New().(*WorkspaceModule)

	ws := wm.Workspace{ID: "4", Name: "", Visible: true}
	node := m.createWorkspaceNode(ws)

	child := node.Children[0]
	if !child.Interactive {
		t.Fatal("expected interactive node")
	}
	if child.EventPayload != "4" {
		t.Errorf("expected event payload '4', got '%s'", child.EventPayload)
	}
}

func TestWorkspaceModuleHandleActionSwitchesWorkspace(t *testing.T) {
	m := New().(*WorkspaceModule)
	testWM := &mockWM{}
	m.wm = testWM

	handled := m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "2:web"})
	if !handled {
		t.Fatal("HandleEvent() should handle workspace click payload")
	}

	if testWM.switchedTo != "2:web" {
		t.Errorf("expected switch target '2:web', got '%s'", testWM.switchedTo)
	}
}

func TestWorkspaceModuleCreateNodeUrgent(t *testing.T) {
	m := New().(*WorkspaceModule)

	ws := wm.Workspace{ID: "2", Name: "urgent", Urgent: true}
	node := m.createWorkspaceNode(ws)

	child := node.Children[0]
	if child.Style.Background == nil {
		t.Error("expected background color for urgent workspace")
	}
	if child.Style.Color == nil {
		t.Error("expected text color for urgent workspace")
	}
}

func TestWorkspaceModuleCreateNodeNormal(t *testing.T) {
	m := New().(*WorkspaceModule)

	ws := wm.Workspace{ID: "3", Name: "other"}
	node := m.createWorkspaceNode(ws)

	child := node.Children[0]
	if child.Style.Background != nil {
		t.Error("expected nil background for normal workspace")
	}
	if child.Style.Color == nil {
		t.Error("expected text color for normal workspace")
	}
	if child.Style.BorderColor == nil {
		t.Error("expected border color for normal workspace")
	}
}

type mockModuleHost struct{}

type mockWM struct {
	switchedTo string
}

func (m *mockWM) Name() string {
	return "mock"
}

func (m *mockWM) GetWorkspaces() ([]wm.Workspace, error) {
	return nil, nil
}

func (m *mockWM) SwitchWorkspace(id string) error {
	m.switchedTo = id
	return nil
}

func (m *mockWM) Subscribe() <-chan wm.WMEvent {
	ch := make(chan wm.WMEvent)
	close(ch)
	return ch
}

func (m *mockWM) Close() error {
	return nil
}

func (m *mockModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	return nil, nil
}

func (m *mockModuleHost) Subscribe(events ...module.EventType) <-chan module.Event {
	ch := make(chan module.Event, 100)
	return ch
}

func (m *mockModuleHost) Schedule(d time.Duration, fn func()) {
	go func() {
		time.Sleep(d)
		fn()
	}()
}

func (m *mockModuleHost) GetWindow() module.WindowHandle {
	return nil
}

func (m *mockModuleHost) GetBarHeight() int {
	return 30
}
