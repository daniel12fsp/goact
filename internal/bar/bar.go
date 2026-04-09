package bar

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/BurntSushi/toml"

	"my_bar/internal/config"
	"my_bar/internal/display"
	"my_bar/internal/log"
	"my_bar/internal/module"
	"my_bar/internal/registry"
	"my_bar/internal/render"
)

type Bar struct {
	config    *config.Config
	backend   display.DisplayBackend
	surface   display.BarSurface
	renderer  *render.Renderer
	fonts     *render.FontManager
	modules   []module.Module
	hosts     []module.ModuleHost
	clickHdlr *ClickHandler

	mu         sync.RWMutex
	running    bool
	updateChan chan struct{}
	stopChan   chan struct{}
}

func New(cfg *config.Config) *Bar {
	return &Bar{
		config:     cfg,
		modules:    make([]module.Module, 0),
		hosts:      make([]module.ModuleHost, 0),
		updateChan: make(chan struct{}, 100),
		stopChan:   make(chan struct{}),
	}
}

func (b *Bar) Start(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	fonts, err := render.NewFontManager(b.config.Bar.Font)
	if err != nil {
		return fmt.Errorf("failed to initialize font manager: %w", err)
	}
	b.fonts = fonts

	renderer, err := render.NewRenderer(fonts)
	if err != nil {
		fonts.Close()
		return fmt.Errorf("failed to initialize renderer: %w", err)
	}
	b.renderer = renderer

	backendType := b.config.Bar.Display
	if backendType == display.DisplayAuto {
		var err error
		backendType, err = display.DetectDisplay()
		if err != nil {
			return fmt.Errorf("failed to detect display: %w", err)
		}
	}

	var backend display.DisplayBackend
	switch backendType {
	case display.DisplayX11:
		backend = display.NewX11Backend()
	case display.DisplayWayland:
		backend = display.NewWaylandBackend()
	default:
		backend = display.NewX11Backend()
	}

	position := display.PositionTop
	switch b.config.Bar.Position {
	case "bottom":
		position = display.PositionBottom
	case "left":
		position = display.PositionLeft
	case "right":
		position = display.PositionRight
	}

	displayCfg := &display.DisplayConfig{
		Type:     backendType,
		Position: position,
		Height:   b.config.Bar.Height,
	}

	if err := backend.Init(displayCfg); err != nil {
		return fmt.Errorf("failed to initialize display backend: %w", err)
	}
	b.backend = backend

	surface, err := backend.CreateBar(display.BarOptions{
		Position: position,
		Height:   b.config.Bar.Height,
		Width:    0,
	})
	if err != nil {
		backend.Close()
		return fmt.Errorf("failed to create bar surface: %w", err)
	}
	b.surface = surface

	b.clickHdlr = NewClickHandler()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("backend event processing panic", "panic", r)
			}
		}()
		if err := backend.ProcessEvents(); err != nil {
			log.Error("backend event processing error", "error", err)
		}
	}()

	if err := b.loadModules(ctx); err != nil {
		backend.Close()
		return fmt.Errorf("failed to load modules: %w", err)
	}

	if err := surface.Show(); err != nil {
		b.stopModules()
		backend.Close()
		return fmt.Errorf("failed to show bar: %w", err)
	}

	b.running = true
	return nil
}

func (b *Bar) Run(ctx context.Context) error {
	b.mu.RLock()
	running := b.running
	b.mu.RUnlock()

	if !running {
		return fmt.Errorf("bar not started")
	}

	updateInterval := time.Second / time.Duration(b.config.Security.MaxUpdateHz)
	updateTicker := time.NewTicker(updateInterval)
	defer updateTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-b.stopChan:
			return nil

		case <-updateTicker.C:
			if err := b.updateDisplay(ctx); err != nil {
			}

		case <-b.updateChan:
			_ = b.updateDisplay(ctx)
		}
	}
}

func (b *Bar) Stop() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.running {
		return nil
	}

	b.stopModules()

	if b.surface != nil {
		b.surface.Close()
	}

	if b.backend != nil {
		b.backend.Close()
	}

	if b.renderer != nil {
		b.renderer.Close()
	}

	if b.fonts != nil {
		b.fonts.Close()
	}

	b.running = false
	close(b.stopChan)

	return nil
}

func (b *Bar) loadModules(ctx context.Context) error {
	log.Debug("loading modules", "order", b.config.Modules.Order)
	for _, moduleName := range b.config.Modules.Order {
		mod, ok := registry.Get(moduleName)
		if !ok {
			log.Warn("module not found", "module", moduleName)
			continue
		}

		caps := mod.Capabilities()
		host := NewHost(caps)

		if h, ok := host.(*hostImpl); ok && b.surface != nil {
			if s, ok := b.surface.(interface{ GetWindow() any }); ok {
				h.SetWindow(s.GetWindow())
			}
			if s, ok := b.surface.(interface{ GetX11Connection() interface{} }); ok {
				h.SetX11Connection(s.GetX11Connection())
			}
			if s, ok := b.surface.(interface{ GetHeight() int }); ok {
				h.SetBarHeight(s.GetHeight())
			}
		}

		if primitive, exists := b.config.Modules.Modules[moduleName]; exists {
			if configurable, ok := mod.(module.ConfigurableModule); ok {
				var cfg interface{}
				var err error

				switch moduleName {
				case "battery":
					cfg, err = config.ParseBatteryConfig(primitive)
				case "volume":
					cfg, err = config.ParseVolumeConfig(primitive)
				case "microphone":
					cfg, err = config.ParseMicrophoneConfig(primitive)
				case "cpu":
					cfg, err = config.ParseCPUConfig(primitive)
				case "ram":
					cfg, err = config.ParseRAMConfig(primitive)
				case "disk":
					cfg, err = config.ParseDiskConfig(primitive)
				default:
					var moduleCfg config.ModuleConfig
					err = toml.PrimitiveDecode(primitive, &moduleCfg)
					if err == nil {
						cfg = &moduleCfg
					}
				}

				if err != nil {
					log.Error("failed to parse module config", "module", moduleName, "error", err)
				} else if cfg != nil {
					if err := configurable.Configure(cfg); err != nil {
						log.Error("failed to configure module", "module", moduleName, "error", err)
					}
				}
			}
		}

		if err := mod.Start(ctx, host); err != nil {
			log.Error("failed to start module", "module", moduleName, "error", err)
			continue
		}

		log.Debug("module started", "module", moduleName)
		b.modules = append(b.modules, mod)
		b.hosts = append(b.hosts, host)

		if clickable, ok := mod.(module.ClickableModule); ok {
			b.clickHdlr.RegisterModule(mod.Name(), clickable.HandleAction)
		}
	}

	log.Debug("modules loaded", "count", len(b.modules))
	return nil
}

func (b *Bar) stopModules() {
	for _, mod := range b.modules {
		mod.Stop()
	}
	b.modules = b.modules[:0]
	b.hosts = b.hosts[:0]
}

func (b *Bar) updateDisplay(ctx context.Context) error {
	trees := make([]*module.RenderTree, 0, len(b.modules))
	moduleNames := make([]string, 0, len(b.modules))

	for _, mod := range b.modules {
		tree, err := mod.Output(ctx)
		if err != nil {
			tree = &module.RenderTree{
				Root: &module.Node{
					Type: module.NodeText,
					Text: fmt.Sprintf("Error: %v", err),
					Style: module.Style{
						Color: &module.Color{R: 255, G: 100, B: 100, A: 255},
					},
				},
			}
		}
		if tree != nil {
			trees = append(trees, tree)
			moduleNames = append(moduleNames, mod.Name())
		}
	}

	xOffset := 0
	for i, mod := range b.modules {
		mod.SetPosition(xOffset)
		if i < len(trees) && trees[i] != nil {
			w := b.renderer.MeasureTree(trees[i])
			xOffset += w
		}
	}

	width := 1920
	if b.surface != nil {
		if s, ok := b.surface.(interface{ GetWidth() int }); ok {
			width = s.GetWidth()
		}
	}
	height := b.config.Bar.Height

	img, regions, err := b.renderer.RenderWithModules(trees, width, height, moduleNames)
	if err != nil {
		return fmt.Errorf("failed to render: %w", err)
	}

	b.clickHdlr.SetRegions(regions)

	if b.surface == nil {
		return nil
	}

	err = b.surface.Update(img, regions, func(x, y int) error {
		return b.clickHdlr.HandleClick(x, y)
	})
	if err != nil {
		return err
	}

	return nil
}
