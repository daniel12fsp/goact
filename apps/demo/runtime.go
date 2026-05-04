package demo

import (
	"context"

	dsl "ui_toolkit/dsl"
	"ui_toolkit/flux"
	"ui_toolkit/log"
	uicomponent "ui_toolkit/ui/components"
)

func defaultAppFactory(root dsl.Element) runtimeApp {
	return uicomponent.NewApp(toElementSpec(root))
}

// Runtime manages the demo application lifecycle.
type Runtime struct {
	root  dsl.Element
	app   runtimeApp
	store *flux.Store
}

// NewRuntime creates a demo runtime with the default factory.
func NewRuntime(onClose func()) *Runtime {
	return NewRuntimeWithDeps(onClose, nil)
}

// NewRuntimeWithDeps creates a demo runtime with a custom factory.
func NewRuntimeWithDeps(onClose func(), factory appFactory) *Runtime {
	root := RenderRoot(onClose)
	if factory == nil {
		factory = defaultAppFactory
	}
	return &Runtime{
		root:  root,
		app:   factory(root),
		store: flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer))),
	}
}

// FluxStore returns the flux store.
func (r *Runtime) FluxStore() *flux.Store {
	return r.store
}

// RegisterComponents registers all StateComponents with the given registrar.
func (r *Runtime) RegisterComponents(registrar uicomponent.ComponentRegistrar) {
	if registrar == nil {
		return
	}

	log.Info("demo: register components start")
	if r.app != nil {
		r.app.SetComponentRegistrar(registrar)
		r.app.RegisterComponents()
		log.Info("demo: register components complete", "path", "app_tree", "app_present", true)
		return
	}

	if tree := uicomponent.BuildComponentTree(toElementSpec(r.root), nil, nil); tree != nil {
		log.Info("demo: register components tree built", "path", "fallback_tree", "root_type", tree.Type)
		uicomponent.RegisterComponentsFromTree(tree, registrar)
	} else {
		log.Warn("demo: register components tree is nil", "path", "fallback_tree")
	}
	log.Info("demo: register components complete", "path", "fallback_tree", "app_present", false)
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
	return r.app.Start(ctx)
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

// RuntimeWindowGeometry returns window geometry.
func (r *Runtime) RuntimeWindowGeometry(_ *uicomponent.RenderTree) (int, int, bool) {
	return 1920, 1080, false
}
