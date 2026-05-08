// Package components provides a composable UI component model with layout, event
// dispatch, rendering, and runtime lifecycle management.
package components

import (
	"context"
	"fmt"
	"sync"

	"toolkit/log"
)

// App manages the lifecycle of a component tree built from an element spec.
type App struct {
	root           ElementSpec
	app            *Application
	node           *Node
	moduleOutputs  map[string]*RenderTree
	getModule      func(string) RuntimeComponent
	moduleHost     func(string) ModuleHost
	startedModules []RuntimeComponent
	registrar      ComponentRegistrar

	mu      sync.RWMutex
	started bool
}

// NewApp creates a new App with the given root element spec.
func NewApp(root ElementSpec) *App {
	return &App{
		root:          root,
		moduleOutputs: make(map[string]*RenderTree),
	}
}

// SetModuleOutputs sets the render outputs for embedded modules.
func (a *App) SetModuleOutputs(outputs map[string]*RenderTree) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if outputs == nil {
		a.moduleOutputs = make(map[string]*RenderTree)
		return
	}
	a.moduleOutputs = outputs
}

// SetModuleResolver sets the function used to resolve module components.
func (a *App) SetModuleResolver(getModule func(string) RuntimeComponent) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.getModule = getModule
}

// SetModuleHostFactory sets the factory for creating module hosts.
func (a *App) SetModuleHostFactory(factory func(string) ModuleHost) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.moduleHost = factory
}

// SetComponentRegistrar sets the registrar for state component registration.
func (a *App) SetComponentRegistrar(reg ComponentRegistrar) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.registrar = reg
}

// RegisterComponents walks the component tree and registers state components.
func (a *App) RegisterComponents() {
	a.mu.RLock()
	reg := a.registrar
	node := a.node
	a.mu.RUnlock()

	if reg != nil && node != nil {
		RegisterComponentsFromTree(node, reg)
	}
}

// Start builds the component tree and begins the application update loop.
func (a *App) Start(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.started {
		return nil
	}

	a.app = NewApplication()
	a.app.OnUpdate = func() {}
	if a.registrar != nil {
		a.node = BuildComponentTreeWithRegistrar(a.root, a.moduleOutputs, a.getModule, a.registrar)
	} else {
		a.node = BuildComponentTree(a.root, a.moduleOutputs, a.getModule)
	}
	modules := collectRuntimeModules(a.node)
	started := make([]RuntimeComponent, 0, len(modules))
	for _, entry := range modules {
		var host ModuleHost
		if a.moduleHost != nil {
			host = a.moduleHost(entry.name)
		}
		if err := entry.module.Start(ctx, host); err != nil {
			for i := len(started) - 1; i >= 0; i-- {
				if sErr := started[i].Stop(); sErr != nil {
					log.Error("components: module.Stop failed", "err", sErr)
				}
			}
			if cErr := a.app.Close(); cErr != nil {
				log.Error("components: app.Close failed", "err", cErr)
			}
			a.app = nil
			a.node = nil
			return err
		}
		started = append(started, entry.module)
	}
	a.startedModules = started

	go a.app.RunUpdateLoop(ctx)

	a.started = true
	return nil
}

// ComponentNodeTree returns the root node of the live component tree, or nil.
func (a *App) ComponentNodeTree() *Node {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.node
}

// Render produces a render tree from the component tree.
func (a *App) Render(ctx context.Context) (*RenderTree, error) {
	a.mu.RLock()
	started := a.started
	node := a.node
	a.mu.RUnlock()

	if !started {
		if err := a.Start(ctx); err != nil {
			return nil, err
		}
		a.mu.RLock()
		node = a.node
		a.mu.RUnlock()
	}

	if node == nil {
		return &RenderTree{Root: &RenderNode{Type: RenderNodeContainer}}, nil
	}
	return RenderNodeTree(ctx, a.app, node), nil
}

// Stop shuts down the application and cleans up all modules.
func (a *App) Stop() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.started {
		return nil
	}

	if a.app == nil {
		return fmt.Errorf("ui app missing application state")
	}

	CleanupSubtree(a.node)
	for i := len(a.startedModules) - 1; i >= 0; i-- {
		if sErr := a.startedModules[i].Stop(); sErr != nil {
			log.Error("components: module.Stop failed", "err", sErr)
		}
	}
	a.startedModules = nil
	err := a.app.Close()
	a.node = nil
	a.app = nil
	a.started = false
	return err
}

type runtimeModuleEntry struct {
	name   string
	module RuntimeComponent
}

func collectRuntimeModules(root *Node) []runtimeModuleEntry {
	if root == nil {
		return nil
	}

	modules := make([]runtimeModuleEntry, 0)
	seen := make(map[RuntimeComponent]struct{})
	var visit func(*Node)
	visit = func(node *Node) {
		if node == nil {
			return
		}
		provider, ok := node.Component.(runtimeModuleProvider)
		if ok {
			name, mod := provider.runtimeModuleInfo()
			if mod != nil {
				if _, exists := seen[mod]; !exists {
					seen[mod] = struct{}{}
					modules = append(modules, runtimeModuleEntry{name: name, module: mod})
				}
			}
		}
		for _, child := range node.Children {
			visit(child)
		}
	}
	visit(root)
	return modules
}

// Application holds the runtime state and update loop for a component tree.
type Application struct {
	updates  chan struct{}
	OnUpdate func()

	ctx    context.Context
	cancel context.CancelFunc

	triggerOnce sync.Map
}

// NewApplication creates a new Application with a background context.
func NewApplication() *Application {
	ctx, cancel := context.WithCancel(context.Background())
	return &Application{
		updates: make(chan struct{}, 1),
		ctx:     ctx,
		cancel:  cancel,
	}
}

// Context returns the application's context.
func (a *Application) Context() context.Context {
	return a.ctx
}

// RequestUpdate signals the application that a re-render is needed.
func (a *Application) RequestUpdate() {
	select {
	case a.updates <- struct{}{}:
	default:
	}
}

// RunUpdateLoop starts the update loop, blocking until the context is cancelled.
func (a *Application) RunUpdateLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.ctx.Done():
			return
		case <-a.updates:
			if a.OnUpdate != nil {
				a.OnUpdate()
			}
		}
	}
}

// Close cancels the application context, shutting down the update loop.
func (a *Application) Close() error {
	a.cancel()
	return nil
}
