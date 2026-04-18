package components

import (
	"context"
	"sync"

	"my_bar/internal/flex"
	"my_bar/internal/bar_components"
)

type mockComponent struct {
	triggerCalls int
	handleCalls  int
	handleReturn bool
	mu           sync.Mutex
}

func (m *mockComponent) Trigger(ctx context.Context, requestUpdate func()) {
	m.mu.Lock()
	m.triggerCalls++
	m.mu.Unlock()
	if requestUpdate != nil {
		requestUpdate()
	}
	_ = ctx
}

func (m *mockComponent) Render(ctx context.Context) (*module.RenderTree, error) {
	_ = ctx
	return nil, nil
}

func (m *mockComponent) GetLayout() flex.Item {
	return flex.Item{IntrinsicW: 10, IntrinsicH: 10}
}

func (m *mockComponent) Handle(ctx context.Context, ev Event) bool {
	m.mu.Lock()
	m.handleCalls++
	m.mu.Unlock()
	_ = ctx
	_ = ev
	return m.handleReturn
}

type fakeBackend struct {
	mu         sync.Mutex
	nextID     WindowID
	parentOf   map[WindowID]WindowID
	created    []WindowID
	destroyed  []WindowID
	configured map[WindowID]Box
}

func newFakeBackend() *fakeBackend {
	return &fakeBackend{
		nextID:     1,
		parentOf:   make(map[WindowID]WindowID),
		configured: make(map[WindowID]Box),
	}
}

func (b *fakeBackend) CreateWindow(parent WindowID, box Box) (WindowID, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	id := b.nextID
	b.nextID++
	b.parentOf[id] = parent
	b.created = append(b.created, id)
	b.configured[id] = box
	return id, nil
}

func (b *fakeBackend) DestroyWindow(id WindowID) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.destroyed = append(b.destroyed, id)
	delete(b.parentOf, id)
	delete(b.configured, id)
	return nil
}

func (b *fakeBackend) ConfigureWindow(id WindowID, box Box) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.configured[id] = box
	return nil
}

func (b *fakeBackend) SetParent(child, parent WindowID) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.parentOf[child] = parent
	return nil
}
