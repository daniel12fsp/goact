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
	root, modules, moduleOrder := render(theme)
	app := uicomponent.NewApp(toElementSpec(root))
	b := &Bar{config: cfg, theme: theme, app: app, modules: modules, moduleOrder: moduleOrder, moduleHosts: make(map[string]*hostImpl, len(moduleOrder))}
	app.SetModuleResolver(b.getModule)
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
	defer b.mu.Unlock()

	if b.started {
		return nil
	}

	b.moduleHosts = make(map[string]*hostImpl, len(b.moduleOrder))

	startedModules := make([]string, 0, len(b.moduleOrder))
	for _, moduleName := range b.moduleOrder {
		mod := b.modules[moduleName]
		if mod == nil {
			continue
		}
		host := NewHost()
		if concreteHost, ok := host.(*hostImpl); ok {
			b.moduleHosts[moduleName] = concreteHost
		}
		if err := mod.Start(ctx, host); err != nil {
			log.Error("bar: failed to start module", "module", moduleName, "error", err)
			delete(b.moduleHosts, moduleName)
			continue
		}
		startedModules = append(startedModules, moduleName)
	}

	if err := b.app.Start(ctx); err != nil {
		for _, name := range startedModules {
			_ = b.modules[name].Stop()
		}
		b.moduleHosts = nil
		return err
	}

	b.started = true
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
	defer b.mu.Unlock()

	if b.app != nil {
		_ = b.app.Stop()
	}

	for _, name := range b.moduleOrder {
		if mod := b.modules[name]; mod != nil {
			_ = mod.Stop()
		}
	}
	b.moduleHosts = nil
	b.started = false
	return nil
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

func toComponentTheme(theme ThemeConfig) *uicomponent.Theme {
	t := &uicomponent.Theme{
		SeparatorWidth: theme.SeparatorWidth,
		BorderRadius:   theme.BorderRadius,
	}
	return t
}
