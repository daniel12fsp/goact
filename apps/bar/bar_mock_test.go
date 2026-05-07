package bar

import (
	"context"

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
