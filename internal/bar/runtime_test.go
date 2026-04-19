package bar

import (
	"context"
	"testing"

	module "my_bar/internal/bar/components"
)

func TestBarSetRuntimeWindow_UpdatesModuleHosts(t *testing.T) {
	hostA := NewHost().(*hostImpl)
	hostB := NewHost().(*hostImpl)

	b := &Bar{moduleHosts: map[string]*hostImpl{
		"workspace": hostA,
		"traybar":   hostB,
	}}

	b.SetRuntimeWindow(uintptr(1234), 33)

	if got := hostA.GetWindow(); got != uintptr(1234) {
		t.Fatalf("hostA window = %v, want %v", got, uintptr(1234))
	}
	if got := hostB.GetWindow(); got != uintptr(1234) {
		t.Fatalf("hostB window = %v, want %v", got, uintptr(1234))
	}
	if got := hostA.GetBarHeight(); got != 33 {
		t.Fatalf("hostA barHeight = %d, want %d", got, 33)
	}
	if got := hostB.GetBarHeight(); got != 33 {
		t.Fatalf("hostB barHeight = %d, want %d", got, 33)
	}
}

func TestBarDispatchModuleEvent_ForwardsButtonPress(t *testing.T) {
	m := &mockRuntimeModule{}
	b := &Bar{modules: map[string]module.Module{"workspace": m}}

	handled := b.DispatchModuleEvent(context.Background(), "workspace", "2:web")
	if !handled {
		t.Fatal("expected handled=true")
	}
	if m.lastEvent.Type != module.UIEventButtonPress {
		t.Fatalf("event type = %v, want %v", m.lastEvent.Type, module.UIEventButtonPress)
	}
	if m.lastEvent.Payload != "2:web" {
		t.Fatalf("payload = %q, want %q", m.lastEvent.Payload, "2:web")
	}
}

type mockRuntimeModule struct {
	lastEvent module.UIEvent
}

func (m *mockRuntimeModule) Render(ctx context.Context) (*module.RenderTree, error) {
	_ = ctx
	return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}, nil
}

func (m *mockRuntimeModule) Start(ctx context.Context, host module.ModuleHost) error {
	_ = ctx
	_ = host
	return nil
}

func (m *mockRuntimeModule) Stop() error {
	return nil
}

func (m *mockRuntimeModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	m.lastEvent = ev
	return true
}
