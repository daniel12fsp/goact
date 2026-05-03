package bar

import (
	"context"
	"fmt"
	"sync"

	module "bar/components"
	dsl "ui_toolkit/dsl"
	flex "ui_toolkit/flex"
	"ui_toolkit/flux"
	"ui_toolkit/log"
	"ui_toolkit/ui"
	uicomponent "ui_toolkit/ui/components"
)

type runtimeApp interface {
	Start(context.Context) error
	Stop() error
	Render(context.Context) (*uicomponent.RenderTree, error)
	SetModuleHostFactory(func(string) uicomponent.ModuleHost)
	RegisterComponents()
}

type runtimeModuleHost interface {
	uicomponent.ModuleHost
	SetWindow(module.WindowHandle)
	SetBarHeight(int)
}

type appFactory func(root dsl.Element) runtimeApp

func defaultAppFactory(root dsl.Element) runtimeApp {
	return uicomponent.NewApp(toElementSpec(root))
}

type Bar struct {
	config         *BarConfig
	monitorID      string
	components     map[string]module.Component
	moduleHosts    map[string]runtimeModuleHost
	moduleOrder    []string
	app            runtimeApp
	debugImagePath string
	debugWidth     int
	store          *flux.Store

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
}

type trayOffsetModule interface {
	SetXOffset(offset int)
}

func New(cfg *BarConfig, a bool, b bool) *Bar {
	return NewWithDeps(cfg, a, b, defaultAppFactory)
}

func NewWithDeps(cfg *BarConfig, _ bool, _ bool, factory appFactory) *Bar {
	if cfg == nil {
		cfg = &BarConfig{}
	}
	root, moduleOrder := render(nil)
	components := collectComponents(root)
	configureComponentsForMonitor(components, nil)
	if factory == nil {
		factory = defaultAppFactory
	}
	app := factory(root)
	b := &Bar{config: cfg, app: app, components: components, moduleOrder: moduleOrder, moduleHosts: make(map[string]runtimeModuleHost, len(moduleOrder)), store: flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))}
	app.SetModuleHostFactory(b.createModuleHost)
	return b
}

func NewForMonitor(monitorID string, cfg *BarConfig, a bool, b bool) *Bar {
	return NewForMonitorWithDeps(monitorID, cfg, a, b, defaultAppFactory)
}

func NewForMonitorWithDeps(monitorID string, cfg *BarConfig, _ bool, _ bool, factory appFactory) *Bar {
	if cfg == nil {
		cfg = &BarConfig{}
	}
	monitor := getMonitorInfo(monitorID)
	root, moduleOrder := render(monitor)
	components := collectComponents(root)
	configureComponentsForMonitor(components, monitor)
	if factory == nil {
		factory = defaultAppFactory
	}
	app := factory(root)
	b := &Bar{config: cfg, monitorID: monitorID, app: app, components: components, moduleOrder: moduleOrder, moduleHosts: make(map[string]runtimeModuleHost, len(moduleOrder)), store: flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer)))}
	app.SetModuleHostFactory(b.createModuleHost)
	return b
}

func getMonitorInfo(monitorID string) *MonitorInfo {
	for _, m := range monitorInfos {
		if m.ID == monitorID {
			return &m
		}
	}
	return nil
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
	b.moduleHosts = make(map[string]runtimeModuleHost, len(b.moduleOrder))
	app := b.app
	b.mu.Unlock()

	if err := app.Start(ctx); err != nil {
		log.Error("bar: failed to start ui app", "error", err)
		b.mu.Lock()
		b.moduleHosts = nil
		b.mu.Unlock()
		return err
	}

	app.RegisterComponents()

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
	if b.monitorID != "" {
		return RenderRootForMonitor(b.monitorID)
	}
	return RenderRoot()
}

func (b *Bar) FluxStore() *flux.Store {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.store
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
	extHost, ok := host.(runtimeModuleHost)
	if !ok {
		return host
	}

	b.mu.Lock()
	if b.moduleHosts == nil {
		b.moduleHosts = make(map[string]runtimeModuleHost)
	}
	b.moduleHosts[moduleName] = extHost
	b.mu.Unlock()

	return host
}

func (b *Bar) SetRuntimeWindow(window any, barHeight int) {
	b.mu.RLock()
	hosts := make([]runtimeModuleHost, 0, len(b.moduleHosts))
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
	mod := b.components[moduleName]
	b.mu.RUnlock()

	if mod == nil || payload == "" {
		return false
	}

	return mod.HandleEvent(ctx, module.UIEvent{Type: module.UIEventButtonPress, Payload: payload})
}

func (b *Bar) SetModuleOffset(moduleName string, x int) {
	b.mu.RLock()
	mod := b.components[moduleName]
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
	if b.components == nil {
		return nil
	}
	return b.components[name]
}

func collectComponents(root dsl.Element) map[string]module.Component {
	components := make(map[string]module.Component)
	var visit func(dsl.Element)
	visit = func(el dsl.Element) {
		if el.Type == "module" && el.Props != nil {
			name, _ := el.Props["name"].(string)
			if name != "" {
				if _, exists := components[name]; !exists {
					if inst, ok := el.Props["_instance"].(module.Component); ok && inst != nil {
						components[name] = inst
					}
				}
			}
		}
		for _, child := range el.Children {
			visit(child)
		}
	}
	visit(root)
	return components
}

func configureComponentsForMonitor(components map[string]module.Component, monitor *MonitorInfo) {
	if monitor == nil {
		return
	}

	if ws, ok := components["workspace"]; ok {
		if configurable, ok := ws.(module.ConfigurableComponent); ok {
			type wsCfg struct {
				MonitorID   string
				MonitorName string
			}
			_ = configurable.Configure(wsCfg{MonitorID: monitor.ID, MonitorName: monitor.Name})
		}
	}

	if tb, ok := components["traybar"]; ok {
		if configurable, ok := tb.(interface{ Configure(interface{}) error }); ok {
			tbCfg := struct {
				forceTake bool
				monitorID string
				isPrimary bool
			}{
				forceTake: traybarForceTake,
				monitorID: monitor.ID,
				isPrimary: monitor.Primary,
			}
			_ = configurable.Configure(tbCfg)
		}
	}
}
