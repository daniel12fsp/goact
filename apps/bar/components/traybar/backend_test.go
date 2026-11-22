package traybar

import (
	"context"
	"fmt"
	"image"
	"testing"

	module "bar/components"
	"toolkit/tray"
)

type fakeBackend struct {
	items     []tray.Item
	started   bool
	closed    bool
	activated string
	err       error
}

func (b *fakeBackend) Start(context.Context) error { b.started = true; return b.err }
func (b *fakeBackend) Items() []tray.Item          { return b.items }
func (b *fakeBackend) Activate(_ context.Context, id string, _, _ int) error {
	b.activated = id
	return b.err
}
func (b *fakeBackend) Close() error { b.closed = true; return b.err }

func backendModule(b tray.Host) *Module {
	// Keep tests independent of the selected display backend.
	m := NewWithBackend(b)
	result, ok := m.(*Module)
	if !ok {
		panic("unexpected component type")
	}
	return result
}

func TestPortableBackend(t *testing.T) {
	icon := image.NewNRGBA(image.Rect(0, 0, 24, 24))
	backend := &fakeBackend{items: []tray.Item{{ID: "item", Title: "Icon", Image: icon}}}
	m := backendModule(backend)
	ctx := context.Background()
	if err := m.Configure(MonitorConfig{IsPrimary: true}); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(ctx, nil); err != nil {
		t.Fatal(err)
	}
	tree, err := m.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	backendExpect(t, tree.Root.Children[0].Image == icon && tree.Root.Children[0].EventPayload == "item" && backend.started, "backend icon not rendered")
	backendExpect(t, m.CalculateWidth() == calculateWidthForCount(1, 24, 4), "incorrect backend width")
	backendExpect(t, m.HandleEvent(ctx, module.UIEvent{Type: module.UIEventButtonPress, Payload: "item"}) && backend.activated == "item", "activation not dispatched")
	backendExpect(t, !m.HandleEvent(ctx, module.UIEvent{Type: module.UIEventMotion, Payload: "item"}), "motion event consumed")
	backendExpect(t, !m.HandleEvent(ctx, module.UIEvent{Type: module.UIEventButtonPress}), "empty event consumed")
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
	backendExpect(t, backend.closed, "backend not closed")
}

func backendExpect(t *testing.T, condition bool, message string) {
	t.Helper()
	if !condition {
		t.Fatal(message)
	}
}

func TestPortableBackendErrors(t *testing.T) {
	backend := &fakeBackend{err: fmt.Errorf("test backend failure")}
	m := backendModule(backend)
	if err := m.Start(context.Background(), nil); err == nil {
		t.Fatal("start error discarded")
	}
	if !m.HandleEvent(context.Background(), module.UIEvent{Type: module.UIEventButtonPress, Payload: "item"}) {
		t.Fatal("failed activation not consumed")
	}
	if err := m.Stop(); err == nil {
		t.Fatal("close error discarded")
	}
	if err := m.Stop(); err != nil {
		t.Fatal(err)
	}
}
