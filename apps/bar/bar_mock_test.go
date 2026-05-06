package bar

import (
	"context"
	"errors"
	"io"
	"time"

	uicomponent "toolkit/ui/components"
)

// mockRuntimeApp implements runtimeApp for testing Bar lifecycle methods.
type mockRuntimeApp struct {
	startErr    error
	renderErr   error
	stopErr     error
	started     bool
	renderTree  *uicomponent.RenderTree
	hostFactory func(string) uicomponent.ModuleHost
	registrar   uicomponent.ComponentRegistrar
	registered  bool
}

func (m *mockRuntimeApp) Start(_ context.Context) error {
	if m.startErr != nil {
		return m.startErr
	}
	m.started = true
	return nil
}

func (m *mockRuntimeApp) Stop() error {
	m.started = false
	return m.stopErr
}

func (m *mockRuntimeApp) Render(_ context.Context) (*uicomponent.RenderTree, error) {
	if m.renderErr != nil {
		return nil, m.renderErr
	}
	if m.renderTree != nil {
		return m.renderTree, nil
	}
	return &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer}}, nil
}

func (m *mockRuntimeApp) SetModuleHostFactory(f func(string) uicomponent.ModuleHost) {
	m.hostFactory = f
}

func (m *mockRuntimeApp) SetComponentRegistrar(r uicomponent.ComponentRegistrar) {
	m.registrar = r
}

func (m *mockRuntimeApp) RegisterComponents() {
	m.registered = true
}

// mockRuntimeComponent is a minimal RuntimeComponent for testing dispatch methods.
type mockRuntimeComponent struct {
	lastEvent uicomponent.UIEvent
	handleRet bool
}

func (m *mockRuntimeComponent) Render(_ context.Context) (*uicomponent.RenderTree, error) {
	return &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer}}, nil
}

func (m *mockRuntimeComponent) Start(_ context.Context, _ uicomponent.ModuleHost) error {
	return nil
}

func (m *mockRuntimeComponent) Stop() error {
	return nil
}

func (m *mockRuntimeComponent) HandleEvent(_ context.Context, ev uicomponent.UIEvent) bool {
	m.lastEvent = ev
	return m.handleRet
}

// mockTrayOffset is used for SetModuleOffset tests.
type mockTrayOffset struct {
	mockRuntimeComponent
	lastXOffset int
}

func (m *mockTrayOffset) SetXOffset(offset int) {
	m.lastXOffset = offset
}

// mockFullModuleHost implements ModuleHost + SetWindow/SetBarHeight for runtimeModuleHost.
type mockFullModuleHost struct {
	openConfigFn func(path string) (io.ReadCloser, error)
	events       chan uicomponent.HostEvent
	window       uicomponent.WindowHandle
	barHeight    int
	scheduleFn   func(d time.Duration, fn func())
}

func newMockFullModuleHost() *mockFullModuleHost {
	return &mockFullModuleHost{
		events:     make(chan uicomponent.HostEvent, 10),
		scheduleFn: func(d time.Duration, fn func()) { go fn() },
	}
}

func (m *mockFullModuleHost) OpenConfig(path string) (io.ReadCloser, error) {
	if m.openConfigFn != nil {
		return m.openConfigFn(path)
	}
	return nil, errors.New("not implemented")
}

func (m *mockFullModuleHost) Subscribe(events ...uicomponent.HostEventType) <-chan uicomponent.HostEvent {
	return m.events
}

func (m *mockFullModuleHost) Schedule(d time.Duration, fn func()) {
	if m.scheduleFn != nil {
		m.scheduleFn(d, fn)
	}
}

func (m *mockFullModuleHost) GetWindow() uicomponent.WindowHandle {
	return m.window
}

func (m *mockFullModuleHost) GetBarHeight() int {
	return m.barHeight
}

func (m *mockFullModuleHost) SetWindow(w uicomponent.WindowHandle) {
	m.window = w
}

func (m *mockFullModuleHost) SetBarHeight(h int) {
	m.barHeight = h
}

// errRuntimeApp always returns errors.
type errRuntimeApp struct{}

func (e *errRuntimeApp) Start(_ context.Context) error { return errors.New("start failed") }
func (e *errRuntimeApp) Stop() error                   { return errors.New("stop failed") }
func (e *errRuntimeApp) Render(_ context.Context) (*uicomponent.RenderTree, error) {
	return nil, errors.New("render failed")
}
func (e *errRuntimeApp) SetModuleHostFactory(_ func(string) uicomponent.ModuleHost) {}
func (e *errRuntimeApp) SetComponentRegistrar(_ uicomponent.ComponentRegistrar)     {}
func (e *errRuntimeApp) RegisterComponents()                                        {}
