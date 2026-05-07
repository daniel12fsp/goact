package bar

import (
	"context"
	"fmt"
	"sync"

	module "bar/components"
	"bar/components/traybar"
	dsl "toolkit/dsl"
	flex "toolkit/flex"
	"toolkit/flux"
	"toolkit/log"
	"toolkit/ui"
	uicomponent "toolkit/ui/components"
)

func defaultAppFactory(root dsl.Element) runtimeApp {
	return uicomponent.NewApp(toElementSpec(root))
}

// Bar manages a single bar instance on one monitor, holding components, the UI
// app, and the flux store.
type Bar struct {
	config         *Config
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

// Config holds configuration for a bar instance.
type Config struct {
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

// New creates a new Bar with the given config.
func New(cfg *Config, a bool, b bool) *Bar {
	return NewWithDeps(cfg, a, b, defaultAppFactory)
}

// NewWithDeps creates a new Bar with the given dependencies.
func NewWithDeps(cfg *Config, _ bool, _ bool, factory appFactory) *Bar {
	if cfg == nil {
		cfg = &Config{}
	}
	root, moduleOrder := render(nil)
	components := collectComponents(root)
	configureComponentsForMonitor(components, nil)
	if factory == nil {
		factory = defaultAppFactory
	}
	app := factory(root)
	b := &Bar{config: cfg, app: app, components: components, moduleOrder: moduleOrder, moduleHosts: make(map[string]runtimeModuleHost, len(moduleOrder)), store: flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer)))}
	app.SetModuleHostFactory(b.createModuleHost)
	return b
}

// NewForMonitor creates a new Bar for a specific monitor.
func NewForMonitor(monitorID string, cfg *Config, a bool, b bool) *Bar {
	return NewForMonitorWithDeps(monitorID, cfg, a, b, defaultAppFactory)
}

// NewForMonitorWithDeps creates a new Bar for a specific monitor with dependencies.
func NewForMonitorWithDeps(monitorID string, cfg *Config, _ bool, _ bool, factory appFactory) *Bar {
	if cfg == nil {
		cfg = &Config{}
	}
	monitor := getMonitorInfo(monitorID)
	root, moduleOrder := render(monitor)
	components := collectComponents(root)
	configureComponentsForMonitor(components, monitor)
	if factory == nil {
		factory = defaultAppFactory
	}
	app := factory(root)
	b := &Bar{config: cfg, monitorID: monitorID, app: app, components: components, moduleOrder: moduleOrder, moduleHosts: make(map[string]runtimeModuleHost, len(moduleOrder)), store: flux.NewStore(flux.State{}, flux.WithVersioning(flux.Chain(flux.ComponentStateReducer, flux.FocusReducer)))}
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

// SetDebugImagePath sets the path for debug image output.
func (b *Bar) SetDebugImagePath(path string) {
	b.debugImagePath = path
}

// SetDebugWidth sets the debug rendering width.
func (b *Bar) SetDebugWidth(width int) {
	b.debugWidth = width
}

// StartHeadless starts the bar in headless mode (without a display).
func (b *Bar) StartHeadless() error {
	return b.Start(context.Background())
}

// Start initializes the bar's UI app and registers components.
func (b *Bar) Start(ctx context.Context) error {
	b.mu.Lock()
	if b.started {
		b.mu.Unlock()
		return nil
	}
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

// Trigger handles a trigger event for the bar.
func (b *Bar) Trigger(_ context.Context, requestUpdate func()) {
	if requestUpdate != nil {
		requestUpdate()
	}
}

// Render produces the bar's render tree.
func (b *Bar) Render(ctx context.Context) (*module.RenderTree, error) {
	tree, err := b.app.Render(ctx)
	if err != nil {
		return &module.RenderTree{Root: &module.Node{Type: module.NodeText, Text: fmt.Sprintf("Error: %v", err)}}, nil
	}
	return tree, nil
}

// GetLayout returns the bar's layout configuration.
func (b *Bar) GetLayout() flex.Item {
	return flex.Item{}
}

// Handle processes component events. Currently a no-op.
func (b *Bar) Handle(_ context.Context, _ uicomponent.Event) bool {
	return false
}

// Run blocks until the context is cancelled.
func (b *Bar) Run(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

// RunDebugRender renders the bar and prints a module count for debugging.
func (b *Bar) RunDebugRender(ctx context.Context) error {
	tree, err := b.Render(ctx)
	if err != nil {
		log.Debug("bar: debug render error", "error", err)
	}
	if tree == nil || tree.Root == nil {
		fmt.Println("module_count=0")
		return nil
	}
	count := len(ui.FlattenRenderTree(tree))
	fmt.Printf("module_count=%d\n", count)
	return nil
}

// RuntimeRoot returns the DSL element tree for the bar.
func (b *Bar) RuntimeRoot() dsl.Element {
	if b.monitorID != "" {
		return RenderRootForMonitor(b.monitorID)
	}
	return RenderRoot()
}

// FluxStore returns the bar's flux store.
func (b *Bar) FluxStore() *flux.Store {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.store
}

// RegisterComponents registers all bar components with the given registrar.
func (b *Bar) RegisterComponents(registrar uicomponent.ComponentRegistrar) {
	b.mu.RLock()
	app := b.app
	b.mu.RUnlock()
	if app == nil || registrar == nil {
		return
	}
	app.SetComponentRegistrar(registrar)
	app.RegisterComponents()
}

// Stop shuts down the bar's UI app and clears module hosts.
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
		log.Error("bar: host does not implement runtimeModuleHost")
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

// SetRuntimeWindow sets the window handle and bar height on all module hosts.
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

// DispatchModuleEvent dispatches a UI event to a named module.
func (b *Bar) DispatchModuleEvent(ctx context.Context, moduleName, payload string) bool {
	b.mu.RLock()
	mod := b.components[moduleName]
	b.mu.RUnlock()

	if mod == nil || payload == "" {
		return false
	}

	return mod.HandleEvent(ctx, module.UIEvent{Type: module.UIEventButtonPress, Payload: payload})
}

// SetModuleOffset sets the X offset for a tray module.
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
			name, ok := el.Props["name"].(string)
			if !ok {
				name = ""
			}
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
			if err := configurable.Configure(wsCfg{MonitorID: monitor.ID, MonitorName: monitor.Name}); err != nil {
				log.Debug("bar: workspace config failed", "error", err)
			}
		}
	}

	if tb, ok := components["traybar"]; ok {
		if configurable, ok := tb.(interface{ Configure(interface{}) error }); ok {
			tbCfg := traybar.MonitorConfig{
				ForceTake: traybarForceTake,
				MonitorID: monitor.ID,
				IsPrimary: monitor.Primary,
			}
			if err := configurable.Configure(tbCfg); err != nil {
				log.Debug("bar: traybar config failed", "error", err)
			}
		}
	}
}
