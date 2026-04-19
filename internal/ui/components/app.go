package components

import (
	"context"
	"fmt"
	"sync"
)

type App struct {
	root          ElementSpec
	app           *Application
	node          *Node
	theme         *Theme
	moduleOutputs map[string]*RenderTree
	getModule     func(string) RuntimeComponent

	mu      sync.RWMutex
	started bool
}

func NewApp(root ElementSpec) *App {
	return &App{
		root:          root,
		moduleOutputs: make(map[string]*RenderTree),
	}
}

func (a *App) ConfigureTheme(t *Theme) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.theme = t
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

func (a *App) Start(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.started {
		return nil
	}

	a.app = NewApplication()
	a.app.OnUpdate = func() {}
	a.node = BuildComponentTree(a.root, a.moduleOutputs, a.getModule)

	go a.app.RunUpdateLoop(ctx)
	TriggerSubtree(a.app.Context(), a.node, a.app.RequestUpdate)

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
	return RenderNodeTree(ctx, node), nil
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
	err := a.app.Close()
	a.node = nil
	a.app = nil
	a.started = false
	return err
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
