package searchtower

import (
	"context"

	"my_bar_root/apps/search_tower/tabs"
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
	root       dsl.Element
	app        runtimeApp
	controller *SearchTower
	store      *flux.Store
}

func NewRuntime(config SearchTowerConfig, history []HistoryEntry, sources map[string]tabs.TabSource) *Runtime {
	return NewRuntimeWithDeps(config, history, sources, nil)
}

func NewRuntimeWithDeps(config SearchTowerConfig, history []HistoryEntry, sources map[string]tabs.TabSource, factory appFactory) *Runtime {
	controller, _ := New(config, history, sources)
	root := RenderRoot(config, controller)
	if factory == nil {
		factory = defaultAppFactory
	}
	return &Runtime{
		root:       root,
		app:        factory(root),
		controller: controller,
		store:      flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer))),
	}
}

func (r *Runtime) FluxStore() *flux.Store {
	return r.store
}

func (r *Runtime) Controller() *SearchTower {
	return r.controller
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
	switch n := v.(type) {
	case int:
		if n > 0 {
			return n
		}
	case int32:
		if n > 0 {
			return int(n)
		}
	case int64:
		if n > 0 {
			return int(n)
		}
	case float64:
		if n > 0 {
			return int(n)
		}
	}
	return fallback
}
