package searchtower

import (
	"context"

	"my_bar_root/apps/search_tower/tabs"
	dsl "ui_toolkit/dsl"
	"ui_toolkit/flux"
	uicomponent "ui_toolkit/ui/components"
)

func defaultAppFactory(root dsl.Element) runtimeApp {
	return uicomponent.NewApp(toElementSpec(root))
}

// Runtime manages the search tower application lifecycle.
type Runtime struct {
	root       dsl.Element
	app        runtimeApp
	controller *SearchTower
	store      *flux.Store
}

// NewRuntime creates a new search tower runtime with the default factory.
func NewRuntime(config Config, history []HistoryEntry, sources map[string]tabs.TabSource) *Runtime {
	return NewRuntimeWithDeps(config, history, sources, nil)
}

// NewRuntimeWithDeps creates a search tower runtime with a custom factory.
func NewRuntimeWithDeps(config Config, history []HistoryEntry, sources map[string]tabs.TabSource, factory appFactory) *Runtime {
	controller, ctrlErr := New(config, history, sources)
	_ = ctrlErr
	root := RenderRoot(config, controller)
	if factory == nil {
		factory = defaultAppFactory
	}
	return &Runtime{
		root:       root,
		app:        factory(root),
		controller: controller,
		store:      flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer))),
	}
}

// FluxStore returns the flux store.
func (r *Runtime) FluxStore() *flux.Store {
	return r.store
}

// RegisterComponents registers all StateComponents with the given registrar.
func (r *Runtime) RegisterComponents(registrar uicomponent.ComponentRegistrar) {
	if r.app == nil || registrar == nil {
		return
	}
	r.app.SetComponentRegistrar(registrar)
	r.app.RegisterComponents()
}

// Controller returns the SearchTower controller.
func (r *Runtime) Controller() *SearchTower {
	return r.controller
}

// RuntimeRoot returns the root DSL element.
func (r *Runtime) RuntimeRoot() dsl.Element {
	return r.root
}

// Start starts the runtime application.
func (r *Runtime) Start(ctx context.Context) error {
	if r.app == nil {
		return nil
	}
	if err := r.app.Start(ctx); err != nil {
		return err
	}
	r.app.RegisterComponents()
	return nil
}

// Stop stops the runtime application.
func (r *Runtime) Stop() error {
	if r.app == nil {
		return nil
	}
	return r.app.Stop()
}

// Render renders the current application tree.
func (r *Runtime) Render(ctx context.Context) (*uicomponent.RenderTree, error) {
	if r.app == nil {
		return &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer}}, nil
	}
	return r.app.Render(ctx)
}

// RuntimeWindowGeometry returns the window geometry from root element properties.
func (r *Runtime) RuntimeWindowGeometry(_ *uicomponent.RenderTree) (int, int, bool) {
	width := rootIntProp(r.root, "width", 0)
	height := rootIntProp(r.root, "height", 0)
	return width, height, true
}

func rootIntProp(root dsl.Element, key string, fallback int) int {
	if root.Props == nil {
		return fallback
	}
	v, ok := root.Props[key]
	if !ok {
		return fallback
	}
	if n, ok := positiveIntProp(v); ok {
		return n
	}
	return fallback
}

func positiveIntProp(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		if n > 0 {
			return n, true
		}
	case int32:
		if n > 0 {
			return int(n), true
		}
	case int64:
		if n > 0 {
			return int(n), true
		}
	case float64:
		if n > 0 {
			return int(n), true
		}
	}
	return 0, false
}
