package bar

import (
	"context"
	"fmt"
	"sync"

	module "my_bar/internal/bar/components"
	"my_bar/internal/bar/components/battery"
	"my_bar/internal/bar/components/cpu"
	"my_bar/internal/bar/components/datetime"
	"my_bar/internal/bar/components/disk"
	"my_bar/internal/bar/components/microphone"
	"my_bar/internal/bar/components/ram"
	"my_bar/internal/bar/components/traybar"
	"my_bar/internal/bar/components/volume"
	"my_bar/internal/bar/components/workspace"
	"my_bar/internal/config"
	flex "my_bar/internal/flex"
	"my_bar/internal/log"
	"my_bar/internal/ui"
	uicomponent "my_bar/internal/ui/components"
)

var moduleConstructors = map[string]func() module.Module{
	"workspace":  func() module.Module { return workspace.New() },
	"cpu":        func() module.Module { return cpu.New() },
	"ram":        func() module.Module { return ram.New() },
	"disk":       func() module.Module { return disk.New() },
	"battery":    func() module.Module { return battery.New() },
	"volume":     func() module.Module { return volume.New() },
	"microphone": func() module.Module { return microphone.New() },
	"datetime":   func() module.Module { return datetime.New() },
	"traybar":    func() module.Module { return traybar.New() },
}

var dslModuleOrder = []string{
	"workspace",
	"cpu",
	"ram",
	"disk",
	"battery",
	"volume",
	"microphone",
	"datetime",
	"traybar",
}

type Bar struct {
	config         *config.Config
	modules        []module.Module
	moduleKeys     []string
	hosts          []module.ModuleHost
	theme          *uicomponent.Theme
	debugImagePath string
	debugWidth     int

	mu      sync.RWMutex
	started bool
}

func New(cfg *config.Config, _ bool, _ bool) *Bar {
	if cfg == nil {
		cfg = &config.Config{Theme: config.DefaultThemeConfig()}
	}
	return &Bar{config: cfg, theme: toComponentTheme(cfg.Theme)}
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

	for _, moduleName := range dslModuleOrder {
		ctor, ok := moduleConstructors[moduleName]
		if !ok {
			continue
		}
		mod := ctor()
		host := NewHost()
		if err := mod.Start(ctx, host); err != nil {
			log.Error("bar: failed to start module", "module", moduleName, "error", err)
			continue
		}
		b.modules = append(b.modules, mod)
		b.moduleKeys = append(b.moduleKeys, moduleName)
		b.hosts = append(b.hosts, host)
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
	b.mu.RLock()
	keys := append([]string(nil), b.moduleKeys...)
	mods := append([]module.Module(nil), b.modules...)
	theme := b.theme
	b.mu.RUnlock()

	moduleOutputs := make(map[string]*module.RenderTree, len(mods))
	for i, mod := range mods {
		if i >= len(keys) {
			continue
		}
		tree, err := mod.Render(ctx)
		if err != nil {
			moduleOutputs[keys[i]] = &module.RenderTree{
				Root: &module.Node{Type: module.NodeText, Text: fmt.Sprintf("Error: %v", err)},
			}
			continue
		}
		moduleOutputs[keys[i]] = tree
	}

	root := render(theme)
	return uicomponent.RenderElementTree(ctx, toElementSpec(root), moduleOutputs, nil), nil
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

func (b *Bar) Stop() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, mod := range b.modules {
		_ = mod.Stop()
	}
	b.modules = nil
	b.moduleKeys = nil
	b.hosts = nil
	b.started = false
	return nil
}

func toComponentTheme(theme config.ThemeConfig) *uicomponent.Theme {
	t := &uicomponent.Theme{
		SeparatorWidth: theme.SeparatorWidth,
		BorderRadius:   theme.BorderRadius,
	}
	if theme.Background != nil {
		t.Background = &uicomponent.RenderColor{R: theme.Background.R, G: theme.Background.G, B: theme.Background.B, A: theme.Background.A}
	}
	if theme.Foreground != nil {
		t.Foreground = &uicomponent.RenderColor{R: theme.Foreground.R, G: theme.Foreground.G, B: theme.Foreground.B, A: theme.Foreground.A}
	}
	return t
}
