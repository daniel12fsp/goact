// Package module_test provides mock implementations and test helpers for bar modules.
package module_test

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	module "bar/components"
)

// MockModuleHost is a mock implementation of ModuleHost for testing.
type MockModuleHost struct {
	ConfigData   []byte
	Events       chan module.Event
	ScheduledFns []func()
}

// NewMockModuleHost creates a new MockModuleHost.
func NewMockModuleHost() *MockModuleHost {
	return &MockModuleHost{
		Events: make(chan module.Event, 10),
	}
}

// OpenConfig returns mock config data as an io.ReadCloser.
func (m *MockModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(m.ConfigData)), nil
}

// Subscribe returns the mock event channel.
func (m *MockModuleHost) Subscribe(events ...module.EventType) <-chan module.Event {
	return m.Events
}

// Schedule records the function for later inspection.
func (m *MockModuleHost) Schedule(d time.Duration, fn func()) {
	m.ScheduledFns = append(m.ScheduledFns, fn)
}

// GetWindow returns nil (no window in tests).
func (m *MockModuleHost) GetWindow() module.WindowHandle {
	return nil
}

// GetBarHeight returns a default bar height of 30.
func (m *MockModuleHost) GetBarHeight() int {
	return 30
}

// Stop closes the mock event channel.
func (m *MockModuleHost) Stop() {
	close(m.Events)
}

// AssertType asserts that c is of type T and returns it, failing the test otherwise.
func AssertType[T module.Component](t *testing.T, c module.Component) T {
	t.Helper()
	m, ok := c.(T)
	if !ok {
		t.Fatalf("type assertion to %T failed", m)
	}
	return m
}

// AssertRender calls Render and fails the test on error.
func AssertRender(t *testing.T, c module.Component) *module.RenderTree {
	t.Helper()
	tree, err := c.Render(context.TODO())
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	return tree
}
