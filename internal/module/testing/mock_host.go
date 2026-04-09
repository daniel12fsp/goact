package module_test

import (
	"bytes"
	"io"
	"time"

	"my_bar/internal/module"
)

type MockModuleHost struct {
	ConfigData   []byte
	Events       chan module.Event
	ScheduledFns []func()
}

func NewMockModuleHost() *MockModuleHost {
	return &MockModuleHost{
		Events: make(chan module.Event, 10),
	}
}

func (m *MockModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(m.ConfigData)), nil
}

func (m *MockModuleHost) Subscribe(events ...module.EventType) <-chan module.Event {
	return m.Events
}

func (m *MockModuleHost) Schedule(d time.Duration, fn func()) {
	m.ScheduledFns = append(m.ScheduledFns, fn)
}

func (m *MockModuleHost) GetWindow() module.WindowHandle {
	return nil
}

func (m *MockModuleHost) GetX11Connection() module.X11Connection {
	return nil
}

func (m *MockModuleHost) GetBarHeight() int {
	return 30
}

func (m *MockModuleHost) Stop() {
	close(m.Events)
}
