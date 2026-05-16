package runtime

import (
	"context"
	"errors"
	"fmt"

	dsl "toolkit/dsl"
	"toolkit/flux"
	"toolkit/log"
	"toolkit/ui/components"
)

// App abstracts the UI app lifecycle used by the shared runtime Core.
//
// The concrete implementation is typically *components.App.
//
// Core intentionally depends only on this interface so apps can supply
// custom implementations for tests.
//
// Note: ComponentNodeTree is optional; Core exposes it via a type assertion.
//
// (mockgen is optional; tests in this repo use hand-written fakes.)
//
//go:generate go run go.uber.org/mock/mockgen -destination=./mocks_test.go -package=runtime . App
type App interface {
	Start(context.Context) error
	Stop() error
	Render(context.Context) (*components.RenderTree, error)
	SetComponentRegistrar(components.ComponentRegistrar)
	RegisterComponents()
}

// AppFactory creates an App from a DSL root element.
type AppFactory func(root dsl.Element) App

// Hooks allow apps to customize lifecycle behavior without forking Core.
//
// Hooks should be side-effect safe and must not panic.
// If a hook panics, Core will recover and log.
type Hooks struct {
	OnBeforeStart func(app App)
	OnAfterStart  func(app App)
}

// Options configures a Core.
type Options struct {
	Store   *flux.Store
	Factory AppFactory
	Hooks   Hooks

	// EmptyTree is returned from Render when no App is present.
	// If nil, Core returns a container-only tree.
	EmptyTree func() *components.RenderTree
}

// Core provides shared runtime lifecycle behavior for apps.
//
// It implements:
// - ui.RuntimeProvider (Render/RuntimeRoot)
// - ui.FluxStoreProvider (FluxStore)
// - ui.ComponentRegistrarProvider (RegisterComponents)
// plus Start/Stop helpers used by app launchers.
type Core struct {
	root  dsl.Element
	app   App
	store *flux.Store
	hooks Hooks

	emptyTree func() *components.RenderTree
}

// NewCore constructs a Core around a DSL root.
func NewCore(root dsl.Element, opts Options) *Core {
	store := opts.Store
	if store == nil {
		store = flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer)))
	}

	var app App
	if opts.Factory != nil {
		app = opts.Factory(root)
	}

	empty := opts.EmptyTree
	if empty == nil {
		empty = func() *components.RenderTree {
			return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}
		}
	}

	return &Core{root: root, app: app, store: store, hooks: opts.Hooks, emptyTree: empty}
}

// RuntimeRoot returns the root DSL element.
func (c *Core) RuntimeRoot() dsl.Element {
	return c.root
}

// FluxStore returns the flux store.
func (c *Core) FluxStore() *flux.Store {
	return c.store
}

// ComponentNodeTree returns the live component tree root for event bubbling, if available.
func (c *Core) ComponentNodeTree() *components.Node {
	if c == nil || c.app == nil {
		return nil
	}
	if p, ok := c.app.(interface{ ComponentNodeTree() *components.Node }); ok {
		return p.ComponentNodeTree()
	}
	return nil
}

// RegisterComponents registers state-enabled components with the given registrar.
func (c *Core) RegisterComponents(registrar components.ComponentRegistrar) {
	if c == nil || registrar == nil {
		return
	}
	if c.app != nil {
		c.app.SetComponentRegistrar(registrar)
		c.app.RegisterComponents()
		return
	}

	// Fallback: build a component tree directly from the DSL root and register any state components.
	tree := components.BuildComponentTree(ToElementSpec(c.root), nil, nil)
	components.RegisterComponentsFromTree(tree, registrar)
}

// Start starts the underlying App.
func (c *Core) Start(ctx context.Context) error {
	if c == nil || c.app == nil {
		return nil
	}
	c.callHook("onBeforeStart", c.hooks.OnBeforeStart)
	if err := c.app.Start(ctx); err != nil {
		return fmt.Errorf("toolkit/runtime: app.Start: %w", err)
	}
	c.callHook("onAfterStart", c.hooks.OnAfterStart)
	return nil
}

func (c *Core) callHook(name string, fn func(App)) {
	if fn == nil || c == nil || c.app == nil {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			log.Error("runtime: hook panicked", "hook", name, "recover", r)
		}
	}()
	fn(c.app)
}

// Stop stops the underlying App.
func (c *Core) Stop() error {
	if c == nil || c.app == nil {
		return nil
	}
	if err := c.app.Stop(); err != nil {
		return fmt.Errorf("toolkit/runtime: app.Stop: %w", err)
	}
	return nil
}

// Render delegates to the underlying App, or returns an empty tree when no App is present.
func (c *Core) Render(ctx context.Context) (*components.RenderTree, error) {
	if c == nil {
		return &components.RenderTree{Root: &components.RenderNode{Type: components.RenderNodeContainer}}, nil
	}
	if c.app == nil {
		return c.emptyTree(), nil
	}
	tree, err := c.app.Render(ctx)
	if err != nil {
		return nil, fmt.Errorf("toolkit/runtime: app.Render: %w", err)
	}
	if tree == nil || tree.Root == nil {
		// Avoid nil trees bubbling into the framework.
		return c.emptyTree(), nil
	}
	return tree, nil
}

// IsCanceled returns whether err is a cancellation/timeout signal.
func IsCanceled(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
