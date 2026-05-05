package bar

import (
	"context"
	"testing"

	module "bar/components"
)

func TestBarSetRuntimeWindow_UpdatesModuleHosts(t *testing.T) {
	hostA := NewHost().(*hostImpl)
	hostB := NewHost().(*hostImpl)

	b := &Bar{moduleHosts: map[string]runtimeModuleHost{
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
	b := &Bar{components: map[string]module.Component{"workspace": m}}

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

func TestBarSetModuleOffset_ForwardsToTraybar(t *testing.T) {
	m := &mockTrayOffsetModule{}
	b := &Bar{components: map[string]module.Component{"traybar": m}}

	b.SetModuleOffset("traybar", 123)
	if m.lastXOffset != 123 {
		t.Fatalf("lastXOffset=%d, want %d", m.lastXOffset, 123)
	}
}

type mockTrayOffsetModule struct {
	lastXOffset int
}

func (m *mockTrayOffsetModule) Render(context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}, nil
}
func (m *mockTrayOffsetModule) Start(context.Context, module.ModuleHost) error { return nil }
func (m *mockTrayOffsetModule) Stop() error                                    { return nil }
func (m *mockTrayOffsetModule) HandleEvent(context.Context, module.UIEvent) bool {
	return false
}
func (m *mockTrayOffsetModule) SetXOffset(offset int) { m.lastXOffset = offset }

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
