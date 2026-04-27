package components

import (
	"context"
	"fmt"
	"sync"
)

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

func NewApp(root ElementSpec) *App {
	return &App{
		root:          root,
		moduleOutputs: make(map[string]*RenderTree),
	}
}

func (a *App) SetModuleOutputs(outputs map[string]*RenderTree) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if outputs == nil {
		a.moduleOutputs = make(map[string]*RenderTree)
		return
	}
	a.moduleOutputs = outputs
}

func (a *App) SetModuleResolver(getModule func(string) RuntimeComponent) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.getModule = getModule
}

func (a *App) SetModuleHostFactory(factory func(string) ModuleHost) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.moduleHost = factory
}

func (a *App) SetComponentRegistrar(reg ComponentRegistrar) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.registrar = reg
}

func (a *App) RegisterComponents() {
	a.mu.RLock()
	reg := a.registrar
	node := a.node
	a.mu.RUnlock()

	if reg != nil && node != nil {
		RegisterComponentsFromTree(node, reg)
	}
}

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
				_ = started[i].Stop()
			}
			_ = a.app.Close()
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
		_ = a.startedModules[i].Stop()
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

type runtimeModuleProvider interface {
	runtimeModuleInfo() (string, RuntimeComponent)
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

type Application struct {
	updates  chan struct{}
	OnUpdate func()

	ctx    context.Context
	cancel context.CancelFunc

	triggerOnce sync.Map
}

func NewApplication() *Application {
	ctx, cancel := context.WithCancel(context.Background())
	return &Application{
		updates: make(chan struct{}, 1),
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (a *Application) Context() context.Context {
	return a.ctx
}

func (a *Application) RequestUpdate() {
	select {
	case a.updates <- struct{}{}:
	default:
	}
}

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

func (a *Application) Close() error {
	a.cancel()
	return nil
}
