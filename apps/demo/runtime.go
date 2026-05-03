package demo

import (
	"context"

	dsl "ui_toolkit/dsl"
	"ui_toolkit/flux"
	uicomponent "ui_toolkit/ui/components"
)

type runtimeApp interface {
	Start(context.Context) error
	Stop() error
	Render(context.Context) (*uicomponent.RenderTree, error)
	RegisterComponents()
}

type appFactory func(root dsl.Element) runtimeApp

func defaultAppFactory(root dsl.Element) runtimeApp {
	return uicomponent.NewApp(toElementSpec(root))
}

type Runtime struct {
	root  dsl.Element
	app   runtimeApp
	store *flux.Store
}

func NewRuntime(onClose func()) *Runtime {
	return NewRuntimeWithDeps(onClose, nil)
}

func NewRuntimeWithDeps(onClose func(), factory appFactory) *Runtime {
	root := RenderRoot(onClose)
	if factory == nil {
		factory = defaultAppFactory
	}
	return &Runtime{
		root:  root,
		app:   factory(root),
		store: flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer))),
	}
}

func (r *Runtime) FluxStore() *flux.Store {
	return r.store
}

func (r *Runtime) RuntimeRoot() dsl.Element {
	return r.root
}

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

func (r *Runtime) Stop() error {
	if r.app == nil {
		return nil
	}
	return r.app.Stop()
}

func (r *Runtime) Render(ctx context.Context) (*uicomponent.RenderTree, error) {
	if r.app == nil {
		return &uicomponent.RenderTree{Root: &uicomponent.RenderNode{Type: uicomponent.RenderNodeContainer}}, nil
	}
	return r.app.Render(ctx)
}

func (r *Runtime) RuntimeWindowGeometry(_ *uicomponent.RenderTree) (int, int, bool) {
	return 1920, 1080, false
}
