//go:build !linux

package plugin

import (
	"context"
	"sync"

	"my_bar/internal/bar_components"
)

type SeccompSandbox struct {
	enabled bool
	applied bool
	mu      sync.Mutex
}

func NewSeccompSandbox() *SeccompSandbox {
	return &SeccompSandbox{
		enabled: false,
		applied: false,
	}
}

func (s *SeccompSandbox) Enable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = false
}

func (s *SeccompSandbox) Disable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = false
}

func (s *SeccompSandbox) Apply() error {
	return nil
}

type PluginSandbox struct {
	limits     module.Limits
	moduleSbox *module.Sandbox
}

func NewPluginSandbox(limits module.Limits) *PluginSandbox {
	return &PluginSandbox{
		limits:     limits,
		moduleSbox: module.NewSandbox(limits),
	}
}

func (s *PluginSandbox) ApplySeccomp() error {
	return nil
}

func (s *PluginSandbox) DisableSeccomp() {
}

func (s *PluginSandbox) WrapModule(m module.Module) module.Module {
	return module.WrapModuleWithCaps(m, m.Capabilities(), s.moduleSbox)
}

func (s *PluginSandbox) GetLimits() module.Limits {
	return s.limits
}

func (s *PluginSandbox) SetLimits(limits module.Limits) {
	s.limits = limits
	s.moduleSbox = module.NewSandbox(limits)
}

type GoSandbox struct {
	maxGoroutines int
	maxMemory     int64
	mu            sync.Mutex
}

func NewGoSandbox() *GoSandbox {
	return &GoSandbox{
		maxGoroutines: 10,
		maxMemory:     50 * 1024 * 1024,
	}
}

func (g *GoSandbox) SetMaxGoroutines(n int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.maxGoroutines = n
}

func (g *GoSandbox) SetMaxMemory(bytes int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.maxMemory = bytes
}

func (g *GoSandbox) GetMaxGoroutines() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.maxGoroutines
}

func (g *GoSandbox) GetMaxMemory() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.maxMemory
}

type PluginSandboxWrapper struct {
	module        module.Module
	pluginSandbox *PluginSandbox
	goSandbox     *GoSandbox
}

func NewPluginSandboxWrapper(m module.Module, pluginSandbox *PluginSandbox, goSandbox *GoSandbox) *PluginSandboxWrapper {
	return &PluginSandboxWrapper{
		module:        m,
		pluginSandbox: pluginSandbox,
		goSandbox:     goSandbox,
	}
}

func (w *PluginSandboxWrapper) Name() string {
	return w.module.Name()
}

func (w *PluginSandboxWrapper) Capabilities() []module.Capability {
	return w.module.Capabilities()
}

func (w *PluginSandboxWrapper) Render(ctx context.Context) (*module.RenderTree, error) {
	return w.module.Render(ctx)
}

func (w *PluginSandboxWrapper) Start(ctx context.Context, host module.ModuleHost) error {
	return w.module.Start(ctx, host)
}

func (w *PluginSandboxWrapper) Stop() error {
	return w.module.Stop()
}

func (w *PluginSandboxWrapper) SetPosition(x int) {
	w.module.SetPosition(x)
}

func (w *PluginSandboxWrapper) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	return w.module.HandleEvent(ctx, ev)
}
