package bar

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/jezek/xgb/xproto"

	"my_bar/internal/config"
	"my_bar/internal/display"
	"my_bar/internal/log"
	"my_bar/internal/module"
	"my_bar/internal/registry"
	"my_bar/internal/render"
	"my_bar/internal/tray"
)

type orderItem struct {
	name    string
	flex    int
	justify string
}

type Bar struct {
	config         *config.Config
	backend        display.DisplayBackend
	surface        display.BarSurface
	traySurface    display.BarSurface
	trayProcess    *tray.TrayProcess
	canvasRenderer *render.CanvasRenderer
	fonts          *render.FontManager
	modules        []module.Module
	hosts          []module.ModuleHost
	clickHdlr      *ClickHandler
	debugLayout    bool
	parsedOrder    []orderItem

	mu         sync.RWMutex
	running    bool
	updateChan chan struct{}
	stopChan   chan struct{}
}

func New(cfg *config.Config, debugLayout bool) *Bar {
	return &Bar{
		config:      cfg,
		debugLayout: debugLayout,
		modules:     make([]module.Module, 0),
		hosts:       make([]module.ModuleHost, 0),
		updateChan:  make(chan struct{}, 100),
		stopChan:    make(chan struct{}),
	}
}

const groupPrefix = "modules.groups."

func (b *Bar) parseOrder() []orderItem {
	var result []orderItem
	seenGroups := make(map[string]bool)

	for _, item := range b.config.Modules.Order {
		var groupName string
		var isGroup bool

		if strings.HasPrefix(item, groupPrefix) {
			groupName = strings.TrimPrefix(item, groupPrefix)
			isGroup = true
		} else if _, exists := b.config.Modules.Groups[item]; exists {
			groupName = item
			isGroup = true
		}

		if isGroup {
			groupConfig, exists := b.config.Modules.Groups[groupName]
			if !exists {
				log.Warn("group not found", "group", groupName)
				continue
			}
			if seenGroups[groupName] {
				continue
			}
			seenGroups[groupName] = true
			result = append(result, orderItem{
				name:    groupName,
				flex:    groupConfig.Flex,
				justify: groupConfig.JustifyContent,
			})
		} else {
			result = append(result, orderItem{
				name: item,
				flex: 0})
		}
	}

	return result
}

func (b *Bar) Start(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	fonts, err := render.NewFontManager(b.config.Bar.Font)
	if err != nil {
		return fmt.Errorf("failed to initialize font manager: %w", err)
	}
	b.fonts = fonts

	canvasRenderer, err := render.NewCanvasRenderer(fonts)
	if err != nil {
		fonts.Close()
		return fmt.Errorf("failed to initialize canvas renderer: %w", err)
	}
	b.canvasRenderer = canvasRenderer

	backendType := b.config.Bar.Display
	if backendType == display.DisplayAuto {
		var err error
		backendType, err = display.DetectDisplay()
		if err != nil {
			return fmt.Errorf("failed to detect display: %w", err)
		}
	}

	backend, err := display.NewDisplayBackend(backendType)
	if err != nil {
		return fmt.Errorf("failed to create display backend: %w", err)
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

	// Start tray process if enabled (for split-window mode with Fyne + X11 tray)
	if b.config.Bar.TrayEnabled {
		trayCfg := tray.Config{
			Width:    b.config.Bar.TrayWidth,
			Height:   b.config.Bar.Height,
			Position: b.config.Bar.TrayPosition,
			IconSize: 24,
		}
		tp := tray.New(trayCfg)
		if err := tp.Start(); err != nil {
			log.Warn("bar: failed to start tray process", "error", err)
		} else {
			b.trayProcess = tp
			log.Info("bar: tray process started")
		}
	}

	b.clickHdlr = NewClickHandler()

	// Note: ProcessEvents() will be called from Run() on main thread for Fyne
	// Show surface BEFORE loading modules so GetWindow() returns valid window
	if err := surface.Show(); err != nil {
		backend.Close()
		return fmt.Errorf("failed to show bar: %w", err)
	}

	if err := b.loadModules(ctx); err != nil {
		backend.Close()
		return fmt.Errorf("failed to load modules: %w", err)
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

	// Position tray window relative to bar window if tray is enabled
	if b.trayProcess != nil && b.surface != nil {
		go func() {
			time.Sleep(500 * time.Millisecond)
			if getter, ok := b.surface.(interface{ GetWindow() any }); ok {
				win := getter.GetWindow()
				log.Debug("bar: got window from surface", "window", win, "type", fmt.Sprintf("%T", win))
				if win != nil {
					var barWindow uint32
					switch w := win.(type) {
					case uintptr:
						barWindow = uint32(w)
					case uint32:
						barWindow = w
					}
					log.Debug("bar: barWindow value", "barWindow", barWindow)
					if barWindow != 0 {
						log.Debug("bar: positioning tray relative to bar", "barWindow", barWindow)
						b.trayProcess.PositionRelativeTo(xproto.Window(barWindow), b.config.Bar.TrayPosition)
					} else {
						log.Warn("bar: bar window ID is 0, cannot position tray")
					}
				} else {
					log.Warn("bar: GetWindow returned nil")
				}
			} else {
				log.Warn("bar: surface does not implement GetWindow")
			}
		}()
	}

	// For Fyne, ProcessEvents() blocks and must run on main thread
	// Run update loop in background goroutine
	updateCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	updateErrChan := make(chan error, 1)
	go func() {
		updateErrChan <- b.runUpdateLoop(updateCtx)
	}()

	// Block on main thread with Fyne event loop
	err := b.backend.ProcessEvents()

	// Signal update loop to stop
	cancel()

	// Wait for update loop to finish
	select {
	case updateErr := <-updateErrChan:
		if updateErr != nil && updateErr != context.Canceled {
			log.Error("bar: update loop error", "error", updateErr)
		}
	case <-time.After(2 * time.Second):
		log.Error("bar: update loop did not stop gracefully")
	}

	// Stop tray process if running
	if b.trayProcess != nil {
		b.trayProcess.Stop()
	}

	return err
}

func (b *Bar) runUpdateLoop(ctx context.Context) error {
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
				log.Error("bar: update display failed", "error", err)
			}
		case <-b.updateChan:
			if err := b.updateDisplay(ctx); err != nil {
				log.Error("bar: update display failed", "error", err)
			}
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

	if b.canvasRenderer != nil {
		// CanvasRenderer doesn't need explicit close
	}

	if b.fonts != nil {
		b.fonts.Close()
	}

	b.running = false
	close(b.stopChan)

	return nil
}

func (b *Bar) loadModules(ctx context.Context) error {
	b.parsedOrder = b.parseOrder()
	log.Debug("parsed order", "items", len(b.parsedOrder))

	moduleOrder := b.expandOrderToModules()
	log.Debug("loading modules", "order", moduleOrder)

	loadedModules := make(map[string]bool)
	for _, moduleName := range moduleOrder {
		if loadedModules[moduleName] {
			continue
		}

		mod, ok := registry.Get(moduleName)
		if !ok {
			log.Warn("module not found", "module", moduleName)
			continue
		}

		caps := mod.Capabilities()
		host := NewHost(caps)

		if h, ok := host.(*hostImpl); ok && b.surface != nil {
			log.Debug("bar: checking surface for GetWindow", "surface_type", fmt.Sprintf("%T", b.surface))

			// Skip traybar module - handled by external tray process
			if moduleName == "traybar" && b.trayProcess != nil {
				log.Debug("bar: skipping traybar module (using external tray process)")
				loadedModules[moduleName] = true
				continue
			}

			// For other modules, use bar window
			var win any
			if getter, ok := b.surface.(interface{ GetWindow() any }); ok {
				log.Debug("bar: surface implements GetWindow")
				win = getter.GetWindow()
			}

			if win != nil {
				log.Debug("bar: setting module host window", "module", moduleName, "window", win, "type", fmt.Sprintf("%T", win))
				h.SetWindow(win)
			} else {
				log.Debug("bar: surface does NOT implement GetWindow", "surface", fmt.Sprintf("%T", b.surface))
			}

			// Use bar height from surface
			if s, ok := b.surface.(interface{ GetHeight() int }); ok {
				height := s.GetHeight()
				log.Debug("bar: setting bar height", "height", height)
				h.SetBarHeight(height)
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
				case "datetime":
					cfg, err = config.ParseDateTimeConfig(primitive)
				case "traybar":
					cfg, err = config.ParseTraybarConfig(primitive)
				case "space":
					cfg, err = config.ParseSpaceConfig(primitive)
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
		loadedModules[moduleName] = true

		if clickable, ok := mod.(module.ClickableModule); ok {
			b.clickHdlr.RegisterModule(mod.Name(), clickable.HandleAction)
		}
	}

	log.Debug("modules loaded", "count", len(b.modules))
	return nil
}

func (b *Bar) expandOrderToModules() []string {
	var result []string
	for _, item := range b.parsedOrder {
		groupConfig, isGroup := b.config.Modules.Groups[item.name]
		if isGroup {
			for _, modName := range groupConfig.Modules {
				result = append(result, modName)
			}
		} else {
			result = append(result, item.name)
		}
	}
	return result
}

func (b *Bar) stopModules() {
	for _, mod := range b.modules {
		mod.Stop()
	}
	b.modules = b.modules[:0]
	b.hosts = b.hosts[:0]
}

func (b *Bar) updateDisplay(ctx context.Context) error {
	trees := make([]*module.RenderTree, len(b.modules))

	for i, mod := range b.modules {
		tree, err := mod.Output(ctx)
		if err != nil {
			log.Error("bar: module output error", "module", mod.Name(), "error", err)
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
		trees[i] = tree
	}

	barWidth := 1920
	if b.surface != nil {
		if s, ok := b.surface.(interface{ GetWidth() int }); ok {
			barWidth = s.GetWidth()
		}
	}

	height := b.config.Bar.Height

	// Use CanvasRenderer to produce Fyne canvas objects
	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}

	output, err := b.canvasRenderer.RenderWithBackground(trees, barWidth, height, bg, fg)
	if err != nil {
		log.Error("bar: canvas render failed", "error", err)
		return fmt.Errorf("canvas render failed: %w", err)
	}

	b.clickHdlr.SetRegions(output.Regions)

	if b.surface == nil {
		return nil
	}

	img, regions, err := b.canvasRenderer.Image(trees, barWidth, height, bg, fg)
	if err != nil {
		log.Error("bar: canvas image render failed", "error", err)
		return fmt.Errorf("canvas image render failed: %w", err)
	}

	err = b.surface.Update(img, regions, func(x, y int) error {
		return b.clickHdlr.HandleClick(x, y)
	}, nil)
	if err != nil {
		log.Error("bar: Update failed", "error", err)
		return fmt.Errorf("Update failed: %w", err)
	}

	return nil
}

func (b *Bar) buildLayoutUnits(moduleNames []string, moduleFlexValues []int) []module.LayoutUnit {
	var units []module.LayoutUnit

	moduleNameToIndex := make(map[string]int)
	for i, name := range moduleNames {
		moduleNameToIndex[name] = i
	}

	barJustify := b.config.Bar.JustifyContent
	if barJustify == "" {
		barJustify = "flex-start"
	}

	for _, item := range b.parsedOrder {
		groupConfig, isGroup := b.config.Modules.Groups[item.name]

		if isGroup {
			var indices []int
			for _, modName := range groupConfig.Modules {
				if idx, exists := moduleNameToIndex[modName]; exists {
					indices = append(indices, idx)
				}
			}

			if len(indices) > 0 {
				flexToUse := groupConfig.Flex
				for _, idx := range indices {
					if idx < len(moduleFlexValues) && moduleFlexValues[idx] > 0 {
						flexToUse = moduleFlexValues[idx]
						break
					}
				}

				groupJustify := groupConfig.JustifyContent
				if groupJustify == "" {
					groupJustify = barJustify
				}

				units = append(units, module.LayoutUnit{
					Name:          item.name,
					ModuleIndices: indices,
					Flex:          flexToUse,
					Justify:       groupJustify,
				})
			}
		} else {
			if idx, exists := moduleNameToIndex[item.name]; exists {
				flexValue := 0
				if idx < len(moduleFlexValues) {
					flexValue = moduleFlexValues[idx]
				}
				units = append(units, module.LayoutUnit{
					Name:          item.name,
					ModuleIndices: []int{idx},
					Flex:          flexValue,
					Justify:       barJustify,
				})
			}
		}
	}

	return units
}

func (b *Bar) calculateFlexLayout(units []module.LayoutUnit, widths []int, barWidth int) []module.LayoutUnit {
	fixedWidth := 0
	flexUnits := []int{}

	for i, unit := range units {
		unitWidth := 0
		for _, idx := range unit.ModuleIndices {
			if idx < len(widths) {
				unitWidth += widths[idx]
			}
		}
		units[i].Width = unitWidth

		if unit.Flex == 0 {
			fixedWidth += unitWidth
		} else {
			flexUnits = append(flexUnits, i)
		}
	}

	remaining := barWidth - fixedWidth
	if remaining > 0 && len(flexUnits) > 0 {
		totalFlex := 0
		for _, idx := range flexUnits {
			totalFlex += units[idx].Flex
		}

		if totalFlex > 0 {
			for _, idx := range flexUnits {
				flexWidth := (remaining * units[idx].Flex) / totalFlex
				units[idx].Width = flexWidth
			}
		}
	}

	return units
}

func (b *Bar) positionUnits(units []module.LayoutUnit, barWidth int, justify string) []module.LayoutUnit {
	totalWidth := 0
	for _, unit := range units {
		totalWidth += unit.Width
	}

	if len(units) == 0 {
		return units
	}

	allFlexZero := true
	for _, unit := range units {
		if unit.Flex > 0 {
			allFlexZero = false
			break
		}
	}

	switch justify {
	case "space-between":
		if allFlexZero && len(units) > 1 && barWidth > totalWidth {
			spacing := (barWidth - totalWidth) / (len(units) - 1)
			x := 0
			for i := range units {
				units[i].XOffset = x
				x += units[i].Width + spacing
			}
			return units
		}
	case "space-around":
		if allFlexZero && barWidth > totalWidth && len(units) > 0 {
			spacing := (barWidth - totalWidth) / len(units)
			x := spacing / 2
			for i := range units {
				units[i].XOffset = x
				x += units[i].Width + spacing
			}
			return units
		}
	case "space-evenly":
		if allFlexZero && barWidth > totalWidth && len(units) > 0 {
			spacing := (barWidth - totalWidth) / (len(units) + 1)
			x := spacing
			for i := range units {
				units[i].XOffset = x
				x += units[i].Width + spacing
			}
			return units
		}
	case "center":
		if allFlexZero && barWidth > totalWidth {
			x := (barWidth - totalWidth) / 2
			for i := range units {
				units[i].XOffset = x
				x += units[i].Width
			}
			return units
		}
	case "flex-end", "right":
		if allFlexZero && barWidth > totalWidth {
			x := barWidth - totalWidth
			for i := range units {
				units[i].XOffset = x
				x += units[i].Width
			}
			return units
		}
	}

	x := 0
	for i := range units {
		units[i].XOffset = x
		x += units[i].Width
	}
	return units
}
