package bar

import (
	"context"
	"fmt"
	"sync"

	module "my_bar/internal/bar/components"
	"my_bar/internal/log"
	dsl "my_bar/internal/ui_toolkit/dsl"
	flex "my_bar/internal/ui_toolkit/flex"
	"my_bar/internal/ui_toolkit/ui"
	uicomponent "my_bar/internal/ui_toolkit/ui/components"
)

type Bar struct {
	config         *BarConfig
	modules        map[string]module.Module
	moduleHosts    map[string]*hostImpl
	moduleOrder    []string
	app            *uicomponent.App
	theme          *uicomponent.Theme
	debugImagePath string
	debugWidth     int

	mu      sync.RWMutex
	started bool
}

type BarConfig struct {
	Display        string
	Position       string
	Height         int
	Font           string
	JustifyContent string
	AlignItems     string
	MaxUpdateHz    int
	TrayEnabled    bool
	TrayWidth      int
	TrayPosition   string
	Theme          ThemeConfig
}

type trayOffsetModule interface {
	SetXOffset(offset int)
}

func New(cfg *BarConfig, _ bool, _ bool) *Bar {
	if cfg == nil {
		cfg = &BarConfig{Theme: DefaultThemeConfig()}
	}
	theme := toComponentTheme(cfg.Theme)
	root, moduleOrder := render(theme)
	modules := collectRuntimeModules(root)
	app := uicomponent.NewApp(toElementSpec(root))
	b := &Bar{config: cfg, theme: theme, app: app, modules: modules, moduleOrder: moduleOrder, moduleHosts: make(map[string]*hostImpl, len(moduleOrder))}
	app.SetModuleHostFactory(b.createModuleHost)
	app.ConfigureTheme(theme)
	return b
}

func (b *Bar) SetDebugImagePath(path string) {
	b.debugImagePath = path
}

func (b *Bar) SetDebugWidth(width int) {
	b.debugWidth = width
}

func (b *Bar) StartHeadless() error {
	return b.Start(context.Background())
}

func (b *Bar) Start(ctx context.Context) error {
	b.mu.Lock()
	if b.started {
		b.mu.Unlock()
		return nil
	}
	b.moduleHosts = make(map[string]*hostImpl, len(b.moduleOrder))
	app := b.app
	b.mu.Unlock()

	if err := app.Start(ctx); err != nil {
		log.Error("bar: failed to start ui app", "error", err)
		b.mu.Lock()
		b.moduleHosts = nil
		b.mu.Unlock()
		return err
	}

	b.mu.Lock()
	b.started = true
	b.mu.Unlock()
	return nil
}

func (b *Bar) Trigger(_ context.Context, requestUpdate func()) {
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (b *Bar) Render(ctx context.Context) (*module.RenderTree, error) {
	tree, err := b.app.Render(ctx)
	if err != nil {
		return &module.RenderTree{Root: &module.Node{Type: module.NodeText, Text: fmt.Sprintf("Error: %v", err)}}, nil
	}
	return tree, nil
}

func (b *Bar) GetLayout() flex.Item {
	return flex.Item{}
}

func (b *Bar) Handle(_ context.Context, _ uicomponent.Event) bool {
	return false
}

func (b *Bar) Run(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func (b *Bar) RunDebugRender(ctx context.Context) error {
	tree, err := b.Render(ctx)
	if err != nil {
		return err
	}
	if tree == nil || tree.Root == nil {
		fmt.Println("module_count=0")
		return nil
	}
	count := len(ui.FlattenRenderTree(tree))
	fmt.Printf("module_count=%d\n", count)
	return nil
}

func (b *Bar) RuntimeRoot() dsl.Element {
	b.mu.RLock()
	theme := b.config.Theme
	b.mu.RUnlock()
	return RenderRoot(theme)
}

func (b *Bar) ThemeConfig() ThemeConfig {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.config.Theme
}

func (b *Bar) Stop() error {
	b.mu.Lock()
	app := b.app
	b.mu.Unlock()

	var stopErr error
	if app != nil {
		stopErr = app.Stop()
	}

	b.mu.Lock()
	b.moduleHosts = nil
	b.started = false
	b.mu.Unlock()

	return stopErr
}

func (b *Bar) createModuleHost(moduleName string) uicomponent.ModuleHost {
	host := NewHost()
	concreteHost, ok := host.(*hostImpl)
	if !ok {
		return host
	}

	b.mu.Lock()
	if b.moduleHosts == nil {
		b.moduleHosts = make(map[string]*hostImpl)
	}
	b.moduleHosts[moduleName] = concreteHost
	b.mu.Unlock()

	return host
}

func (b *Bar) SetRuntimeWindow(window any, barHeight int) {
	b.mu.RLock()
	hosts := make([]*hostImpl, 0, len(b.moduleHosts))
	for _, host := range b.moduleHosts {
		hosts = append(hosts, host)
	}
	b.mu.RUnlock()

	for _, host := range hosts {
		host.SetWindow(window)
		host.SetBarHeight(barHeight)
	}
}

func (b *Bar) DispatchModuleEvent(ctx context.Context, moduleName, payload string) bool {
	b.mu.RLock()
	mod := b.modules[moduleName]
	b.mu.RUnlock()

	if mod == nil || payload == "" {
		return false
	}

	return mod.HandleEvent(ctx, module.UIEvent{Type: module.UIEventButtonPress, Payload: payload})
}

func (b *Bar) SetModuleOffset(moduleName string, x int) {
	b.mu.RLock()
	mod := b.modules[moduleName]
	b.mu.RUnlock()
	if mod == nil {
		return
	}

	if m, ok := mod.(trayOffsetModule); ok {
		m.SetXOffset(x)
	}
}

func (b *Bar) getModule(name string) uicomponent.RuntimeComponent {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.modules == nil {
		return nil
	}
	return b.modules[name]
}

func collectRuntimeModules(root dsl.Element) map[string]module.Module {
	modules := make(map[string]module.Module)
	var visit func(dsl.Element)
	visit = func(el dsl.Element) {
		if el.Type == "module" && el.Props != nil {
			name, _ := el.Props["name"].(string)
			mod, _ := el.Props[dsl.PropModuleInstance].(module.Module)
			if name != "" && mod != nil {
				modules[name] = mod
			}
		}
		for _, child := range el.Children {
			visit(child)
		}
	}
	visit(root)
	return modules
}

func toComponentTheme(theme ThemeConfig) *uicomponent.Theme {
	t := &uicomponent.Theme{
		SeparatorWidth: theme.SeparatorWidth,
		BorderRadius:   theme.BorderRadius,
	}
	return t
}
