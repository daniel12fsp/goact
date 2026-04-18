package bar

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"strconv"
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
	"my_bar/internal/ui"
)

type orderItem struct {
	name     string
	flex     int
	justify  string
	position string
	isGroup  bool
	children []orderItem
}

var (
	detectDisplay     = display.DetectDisplay
	newDisplayBackend = display.NewDisplayBackend
)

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
	debugRender    bool
	parsedOrder    []orderItem
	justifyContent string
	alignItems     string
	debugImagePath string
	debugWidth     int

	mu         sync.RWMutex
	running    bool
	stopped    bool
	updateChan chan struct{}
	stopChan   chan struct{}
}

func New(cfg *config.Config, debugLayout, debugRender bool) *Bar {
	return &Bar{
		config:      cfg,
		debugLayout: debugLayout,
		debugRender: debugRender,
		modules:     make([]module.Module, 0),
		hosts:       make([]module.ModuleHost, 0),
		updateChan:  make(chan struct{}, 100),
		stopChan:    make(chan struct{}),
	}
}

func (b *Bar) SetDebugImagePath(path string) {
	b.debugImagePath = path
}

func (b *Bar) SetDebugWidth(width int) {
	b.debugWidth = width
}

func (b *Bar) StartHeadless() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	log.Info("bar: starting headless initialization")

	fonts, err := render.NewFontManager(b.config.Bar.Font)
	if err != nil {
		return fmt.Errorf("failed to initialize font manager: %w", err)
	}
	b.fonts = fonts

	canvasRenderer, err := render.NewCanvasRendererWithIcons(fonts, render.NewIconProvider())
	if err != nil {
		fonts.Close()
		return fmt.Errorf("failed to initialize canvas renderer: %w", err)
	}
	b.canvasRenderer = canvasRenderer
	b.canvasRenderer.SetTheme(b.config.Theme)
	b.canvasRenderer.SetDebugRender(b.debugRender)

	b.clickHdlr = NewClickHandler()
	b.running = true
	b.stopped = false

	log.Info("bar: headless position", "position", b.config.Bar.Position)

	return nil
}

func (b *Bar) parseOrder() []orderItem {
	var result []orderItem

	if b.config.UI.Enabled {
		uiTree := ui.BarUI()
		return parseUIOrder(uiTree, result)
	}

	for _, item := range b.config.Modules.Order {
		result = append(result, orderItem{
			name:     item,
			flex:     0,
			position: "",
		})
	}

	return result
}

func parseUIOrder(el ui.Element, result []orderItem) []orderItem {
	switch el.Type {
	case "window":
		for _, child := range el.Children {
			result = parseUIOrder(child, result)
		}
	case "flex":
		for _, child := range el.Children {
			switch child.Type {
			case "module":
				if name, ok := child.Props["name"].(string); ok {
					result = append(result, orderItem{
						name:     name,
						flex:     parseElementFlex(child),
						position: parseElementPosition(child),
					})
				}
			case "flex":
				childItems := parseUIFlexChildren(child)
				if len(childItems) > 0 {
					result = append(result, orderItem{
						name:     "",
						flex:     parseElementFlex(child),
						position: parseElementPosition(child),
						isGroup:  true,
						children: childItems,
					})
				}
			case "text", "button":
				result = append(result, orderItem{
					name:     child.Type,
					flex:     parseElementFlex(child),
					position: parseElementPosition(child),
				})
			}
		}
	case "module":
		if name, ok := el.Props["name"].(string); ok {
			result = append(result, orderItem{
				name:     name,
				flex:     parseElementFlex(el),
				position: parseElementPosition(el),
			})
		}
	case "button", "text":
	}

	return result
}

func parseUIFlexChildren(el ui.Element) []orderItem {
	var items []orderItem
	for _, child := range el.Children {
		switch child.Type {
		case "flex":
			childItems := parseUIFlexChildren(child)
			if len(childItems) > 0 {
				items = append(items, orderItem{
					name:     "",
					flex:     parseElementFlex(child),
					position: parseElementPosition(child),
					isGroup:  true,
					children: childItems,
				})
			}
		case "module":
			if name, ok := child.Props["name"].(string); ok {
				items = append(items, orderItem{
					name:     name,
					flex:     parseElementFlex(child),
					position: parseElementPosition(child),
				})
			}
		case "text", "button":
			items = append(items, orderItem{
				name:     child.Type,
				flex:     parseElementFlex(child),
				position: parseElementPosition(child),
			})
		}
	}
	return items
}

func parseElementFlex(el ui.Element) int {
	if el.Props == nil {
		return 0
	}

	if v, ok := el.Props["flex"]; ok {
		switch n := v.(type) {
		case int:
			if n > 0 {
				return n
			}
		case float64:
			if n > 0 {
				return int(n)
			}
		case string:
			if parsed, err := strconv.Atoi(n); err == nil && parsed > 0 {
				return parsed
			}
		}
	}

	if v, ok := el.Props["flexGrow"]; ok {
		switch n := v.(type) {
		case int:
			if n > 0 {
				return n
			}
		case float64:
			if n > 0 {
				return int(n)
			}
		case string:
			if parsed, err := strconv.Atoi(n); err == nil && parsed > 0 {
				return parsed
			}
		}
	}

	return 0
}

func parseElementPosition(el ui.Element) string {
	if el.Props == nil {
		return ""
	}
	if v, ok := el.Props["position"].(string); ok {
		if v == "left" || v == "center" || v == "right" {
			return v
		}
	}
	return ""
}

func (b *Bar) Start(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	log.Info("bar: starting initialization")

	fonts, err := render.NewFontManager(b.config.Bar.Font)
	if err != nil {
		return fmt.Errorf("failed to initialize font manager: %w", err)
	}
	b.fonts = fonts
	log.Debug("bar: font manager initialized", "font", b.config.Bar.Font)

	canvasRenderer, err := render.NewCanvasRendererWithIcons(fonts, render.NewIconProvider())
	if err != nil {
		fonts.Close()
		return fmt.Errorf("failed to initialize canvas renderer: %w", err)
	}
	b.canvasRenderer = canvasRenderer
	b.canvasRenderer.SetTheme(b.config.Theme)
	b.canvasRenderer.SetDebugRender(b.debugRender)
	log.Debug("bar: canvas renderer initialized")

	backendType := b.config.Bar.Display
	if backendType == display.DisplayAuto {
		var err error
		backendType, err = detectDisplay()
		if err != nil {
			return fmt.Errorf("failed to detect display: %w", err)
		}
	}
	log.Debug("bar: display backend", "type", backendType)

	backend, err := newDisplayBackend(backendType)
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
	b.clickHdlr = NewClickHandler()

	if setter, ok := backend.(interface{ SetClickHandler(func(interface{}) error) }); ok {
		setter.SetClickHandler(func(action interface{}) error {
			switch a := action.(type) {
			case display.ClickPoint:
				return b.clickHdlr.HandleClick(a.X, a.Y)
			case *display.ClickPoint:
				if a == nil {
					return nil
				}
				return b.clickHdlr.HandleClick(a.X, a.Y)
			case *module.Action:
				if a == nil {
					return nil
				}
				modName := ""
				if len(a.Payload) > 0 {
					parts := strings.SplitN(a.Payload, ":", 2)
					if len(parts) > 1 {
						modName = parts[0]
						a.Payload = parts[1]
					}
				}
				handler := b.clickHdlr.GetHandler(modName)
				if handler != nil {
					return handler(a)
				}
			}
			return nil
		})
	}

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

	// Start tray process if enabled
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

	// Position the bar window on screen based on config
	barX, barY := calculateBarPositionFromSurface(surface, position)
	if err := surface.SetPosition(barX, barY); err != nil {
		log.Warn("bar: failed to set position", "x", barX, "y", barY, "error", err)
	}

	if err := b.loadModules(ctx); err != nil {
		backend.Close()
		return fmt.Errorf("failed to load modules: %w", err)
	}

	if err := b.updateDisplay(ctx); err != nil {
		backend.Close()
		return fmt.Errorf("failed initial render: %w", err)
	}

	if err := surface.Show(); err != nil {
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

	// Run update loop in background goroutine
	updateCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	updateErrChan := make(chan error, 1)
	go func() {
		updateErrChan <- b.runUpdateLoop(updateCtx)
	}()

	// Block on main thread with backend event loop
	err := b.backend.ProcessEvents(ctx)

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

	if b.stopped {
		return nil
	}

	b.stopped = true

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

	if b.config.UI.Enabled {
		b.justifyContent = ui.GetOuterFlexJustify(ui.BarUI())
		if b.justifyContent == "" {
			b.justifyContent = b.config.Bar.JustifyContent
		}
		b.alignItems = ui.GetOuterFlexAlign(ui.BarUI())
		if b.alignItems == "" {
			b.alignItems = b.config.Bar.AlignItems
		}
	} else {
		b.justifyContent = b.config.Bar.JustifyContent
		b.alignItems = b.config.Bar.AlignItems
	}
	if b.justifyContent == "" {
		b.justifyContent = "flex-start"
	}
	if b.alignItems == "" {
		b.alignItems = "center"
	}
	log.Info("bar: using justify content", "value", b.justifyContent)
	log.Info("bar: using align items", "value", b.alignItems)

	moduleOrder := b.expandOrderToModules()
	log.Debug("loading modules", "order", moduleOrder)

	loadedModules := make(map[string]bool)
	for _, moduleName := range moduleOrder {
		if loadedModules[moduleName] {
			continue
		}

		if primitive, exists := b.config.Modules.Modules[moduleName]; exists {
			if modCfg, err := config.ParseModuleConfig(primitive); err == nil && modCfg != nil && !modCfg.Enabled {
				log.Info("module skipped (disabled)", "module", moduleName)
				loadedModules[moduleName] = true
				continue
			}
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

			// Use bar barHeight from surface
			if s, ok := b.surface.(interface{ GetHeight() int }); ok {
				barHeight := s.GetHeight()
				log.Debug("bar: setting bar barHeight", "barHeight", barHeight)
				h.SetBarHeight(barHeight)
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
		if item.isGroup && len(item.children) > 0 {
			for _, child := range item.children {
				if child.name != "" && child.name != "text" && child.name != "button" {
					result = append(result, child.name)
				}
			}
		} else if item.name != "" {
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
	if len(b.modules) == 0 {
		log.Debug("bar: no modules to display")
		return nil
	}

	log.Debug("bar: updateDisplay starting", "module_count", len(b.modules))

	moduleOutputs := make(map[string]*module.RenderTree, len(b.modules))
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
		if tree != nil && tree.Root != nil {
			log.Debug("bar: module output", "module", mod.Name(), "has_content", true)
		} else {
			log.Debug("bar: module output nil", "module", mod.Name())
		}
		moduleOutputs[mod.Name()] = tree
		trees[i] = tree
	}

	mergedTree, err := ui.RenderBarWithModules(ctx, moduleOutputs)
	if err != nil {
		log.Error("bar: merged render failed", "error", err)
	}

	log.Debug("bar: merged tree", "root_type", mergedTree.Root.Type, "children", len(mergedTree.Root.Children))

	if err := b.registerUIClickHandlers(ctx); err != nil {
		log.Error("bar: failed to register UI click handlers", "error", err)
	}

	trees = ui.FlattenRenderTree(mergedTree)
	if len(trees) == 0 {
		return nil
	}

	trees = ui.FlattenRenderTree(mergedTree)
	log.Debug("bar: flattened tree count", "count", len(trees))
	if len(trees) == 0 {
		log.Debug("bar: no trees to render after flatten")
		return nil
	}

	barWidth := 1920
	if b.surface != nil {
		if s, ok := b.surface.(interface{ GetWidth() int }); ok {
			barWidth = s.GetWidth()
		}
	}
	if b.debugWidth > 0 {
		barWidth = b.debugWidth
	}

	barHeight := b.config.Bar.Height

	separatorWidth := b.config.Theme.SeparatorWidth
	moduleWidths := b.getModuleWidthsWithSeparators(trees, separatorWidth)
	units := b.buildTreeLayoutUnits(trees)

	for i := range units {
		for _, idx := range units[i].ModuleIndices {
			if idx >= 0 && idx < len(trees) && trees[idx] != nil && trees[idx].Root != nil {
				style := trees[idx].Root.Style
				units[i].Segment = module.SegmentStyle{
					Background:   style.Background,
					Foreground:   style.Color,
					SeparatorBg:  style.SeparatorBg,
					BorderRadius: style.BorderRadius,
				}
				units[i].Margin = style.Margin
				units[i].Padding = style.Padding
				_, ch := b.canvasRenderer.MeasureNodeDimensions(trees[idx].Root)
				if ch > 0 {
					units[i].ContentHeight = ch
				}
				break
			}
		}
		if units[i].ContentHeight == 0 {
			units[i].ContentHeight = barHeight
		}
	}

	units = computeFlexLayout(units, moduleWidths, barWidth, barHeight, b.justifyContent, b.alignItems)
	if hasExplicitPosition(units) {
		units = b.positionUnitsByPosition(units, barWidth)
	}

	if b.debugLayout {
		log.Info("bar: layout debug", "units", len(units), "justify", b.justifyContent)
		for i, unit := range units {
			log.Info("bar: unit", "index", i, "name", unit.Name, "x", unit.XOffset, "y", unit.YOffset, "width", unit.Width)
		}
	}

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}
	if b.config.Theme.Background != nil {
		bg = &module.Color{R: b.config.Theme.Background.R, G: b.config.Theme.Background.G, B: b.config.Theme.Background.B, A: b.config.Theme.Background.A}
	}
	if b.config.Theme.Foreground != nil {
		fg = &module.Color{R: b.config.Theme.Foreground.R, G: b.config.Theme.Foreground.G, B: b.config.Theme.Foreground.B, A: b.config.Theme.Foreground.A}
	}

	log.Debug("bar: calling canvasRenderer.Image", "surface_type", fmt.Sprintf("%T", b.surface))
	img, regions, err := b.canvasRenderer.Image(trees, barWidth, barHeight, bg, fg, units)
	if err != nil {
		log.Error("bar: canvas image render failed", "error", err)
		return fmt.Errorf("canvas image render failed: %w", err)
	}
	if img == nil {
		log.Error("bar: canvas returned nil image")
		return fmt.Errorf("canvas returned nil image")
	}
	log.Debug("bar: canvas rendered", "width", img.Bounds().Dx(), "barHeight", img.Bounds().Dy(), "region_count", len(regions))

	for i, r := range regions {
		log.Debug("bar: click region", "index", i, "bounds", r.Bounds, "action", r.Action, "moduleName", r.ModuleName)
	}

	b.clickHdlr.SetRegions(regions)
	b.applyModulePositionsFromRegions(regions)

	for _, r := range regions {
		handler := b.clickHdlr.GetHandler(r.ModuleName)
		if handler != nil {
			log.Debug("bar: handler registered for module", "moduleName", r.ModuleName, "found", true)
		}
		handler = b.clickHdlr.GetHandler("")
		if handler != nil {
			log.Debug("bar: handler registered for empty module", "found", true)
		}
	}

	if b.surface == nil {
		log.Warn("bar: surface is nil, skipping update")
		return nil
	}

	log.Debug("bar: calling surface.Update", "surface_type", fmt.Sprintf("%T", b.surface))
	err = b.surface.Update(img, regions, func(x, y int) error {
		return b.clickHdlr.HandleClick(x, y)
	}, func(x, y int, tooltip string) {
		// hover handler - not implemented yet
	})
	if err != nil {
		log.Error("bar: Update failed", "error", err)
		return fmt.Errorf("Update failed: %w", err)
	}

	log.Debug("bar: updateDisplay complete")

	return nil
}

func (b *Bar) getModuleWidths(trees []*module.RenderTree) []int {
	const modulePadding = 10
	widths := make([]int, len(trees))
	for i, tree := range trees {
		if tree != nil && tree.Root != nil {
			widths[i] = b.canvasRenderer.MeasureNode(tree.Root) + modulePadding
		}
	}
	return widths
}

func (b *Bar) getModuleWidthsWithSeparators(trees []*module.RenderTree, separatorWidth int) []int {
	const modulePadding = 10
	widths := make([]int, len(trees))
	for i, tree := range trees {
		if tree != nil && tree.Root != nil {
			w := b.canvasRenderer.MeasureNode(tree.Root) + modulePadding
			if w > modulePadding && separatorWidth > 0 {
				w += separatorWidth
			}
			widths[i] = w
		}
	}
	return widths
}

func (b *Bar) buildTreeLayoutUnits(trees []*module.RenderTree) []module.LayoutUnit {
	units := make([]module.LayoutUnit, 0, len(trees))
	order := b.layoutOrderItems()

	barJustify := b.justifyContent
	if barJustify == "" {
		barJustify = "flex-start"
	}

	for i := range trees {
		name := ""
		flexValue := 0
		positionValue := ""
		if i < len(order) {
			if order[i].isGroup {
				name = "group"
			} else {
				name = order[i].name
			}
			flexValue = order[i].flex
			positionValue = order[i].position
		}
		if trees[i] != nil && trees[i].Root != nil && trees[i].Root.ModuleName != "" && name == "" {
			name = trees[i].Root.ModuleName
		}

		units = append(units, module.LayoutUnit{
			Name:          name,
			ModuleIndices: []int{i},
			Flex:          flexValue,
			Justify:       barJustify,
			Position:      positionValue,
		})
	}

	return units
}

func (b *Bar) layoutOrderItems() []orderItem {
	items := make([]orderItem, 0, len(b.parsedOrder))
	for _, item := range b.parsedOrder {
		if item.isGroup {
			hasRenderableChild := false
			for _, child := range item.children {
				if child.name != "" && child.name != "text" && child.name != "button" {
					hasRenderableChild = true
					break
				}
			}
			if hasRenderableChild {
				items = append(items, item)
			}
			continue
		}

		if item.name == "" || item.name == "text" || item.name == "button" {
			continue
		}
		items = append(items, item)
	}
	return items
}

func (b *Bar) applyModulePositionsFromRegions(regions []render.ClickRegion) {
	moduleX := make(map[string]int)
	for _, r := range regions {
		if r.ModuleName == "" {
			continue
		}
		x, exists := moduleX[r.ModuleName]
		if !exists || r.X < x {
			moduleX[r.ModuleName] = r.X
		}
	}

	for _, mod := range b.modules {
		if mod == nil {
			continue
		}
		if x, ok := moduleX[mod.Name()]; ok {
			mod.SetPosition(x)
		}
	}
}

func (b *Bar) buildLayoutUnits(moduleNames []string, moduleFlexValues []int) []module.LayoutUnit {
	var units []module.LayoutUnit

	moduleNameToIndex := make(map[string]int)
	for i, name := range moduleNames {
		moduleNameToIndex[name] = i
	}

	barJustify := b.justifyContent
	if barJustify == "" {
		barJustify = "flex-start"
	}

	for _, item := range b.parsedOrder {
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
				Position:      item.position,
			})
		}
	}

	return units
}

func (b *Bar) buildLayoutUnitsWithSegment(moduleNames []string, moduleWidths []int) []module.LayoutUnit {
	var units []module.LayoutUnit

	moduleNameToIndex := make(map[string]int)
	for i, name := range moduleNames {
		moduleNameToIndex[name] = i
	}

	barJustify := b.justifyContent
	if barJustify == "" {
		barJustify = "flex-start"
	}

	for _, item := range b.parsedOrder {
		if item.isGroup && len(item.children) > 0 {
			var indices []int
			groupWidth := 0
			for _, child := range item.children {
				if child.name != "" && child.name != "text" && child.name != "button" {
					if idx, exists := moduleNameToIndex[child.name]; exists {
						indices = append(indices, idx)
						if idx < len(moduleWidths) {
							groupWidth += moduleWidths[idx]
						}
					}
				}
			}
			if len(indices) > 0 {
				units = append(units, module.LayoutUnit{
					Name:          "group",
					ModuleIndices: indices,
					Flex:          item.flex,
					Width:         groupWidth,
					Justify:       barJustify,
					Position:      "",
				})
			}
		} else if idx, exists := moduleNameToIndex[item.name]; exists {
			flexValue := item.flex
			units = append(units, module.LayoutUnit{
				Name:          item.name,
				ModuleIndices: []int{idx},
				Flex:          flexValue,
				Justify:       barJustify,
				Position:      item.position,
			})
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

func (b *Bar) positionUnits(units []module.LayoutUnit, barWidth, barHeight int, justify string) []module.LayoutUnit {
	totalWidth := 0
	for _, unit := range units {
		totalWidth += unit.Width
	}

	if len(units) == 0 {
		return units
	}

	for i := range units {
		marginTop := units[i].Margin[0]
		contentH := units[i].ContentHeight
		if contentH == 0 {
			contentH = barHeight
		}
		alignY := 0
		switch b.alignItems {
		case "flex-end", "end":
			alignY = barHeight - contentH
		case "center":
			alignY = (barHeight - contentH) / 2
		case "stretch":
			alignY = (barHeight - contentH) / 2
		case "flex-start", "start":
			alignY = 0
		}
		units[i].YOffset = marginTop + alignY
	}

	switch justify {
	case "space-between":
		if len(units) > 1 && barWidth > totalWidth {
			spacing := (barWidth - totalWidth) / (len(units) - 1)
			x := 0
			for i := range units {
				units[i].XOffset = x
				x += units[i].Width + spacing
			}
			return units
		}
	case "space-around":
		if barWidth > totalWidth && len(units) > 0 {
			spacing := (barWidth - totalWidth) / len(units)
			x := spacing / 2
			for i := range units {
				units[i].XOffset = x
				x += units[i].Width + spacing
			}
			return units
		}
	case "space-evenly":
		if barWidth > totalWidth && len(units) > 0 {
			spacing := (barWidth - totalWidth) / (len(units) + 1)
			x := spacing
			for i := range units {
				units[i].XOffset = x
				x += units[i].Width + spacing
			}
			return units
		}
	case "center":
		if barWidth > totalWidth {
			x := (barWidth - totalWidth) / 2
			for i := range units {
				units[i].XOffset = x
				x += units[i].Width
			}
			return units
		}
	case "flex-end", "right":
		if barWidth > totalWidth {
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

func (b *Bar) positionUnitsByPosition(units []module.LayoutUnit, barWidth int) []module.LayoutUnit {
	if len(units) == 0 {
		return units
	}
	if !hasExplicitPosition(units) {
		return units
	}

	const groupSpacing = 20

	leftWidth := 0
	rightWidth := 0

	for _, unit := range units {
		if unit.Position == "left" {
			leftWidth += unit.Width
		} else if unit.Position == "right" {
			rightWidth += unit.Width
		}
	}

	centerX := leftWidth + groupSpacing
	centerWidth := barWidth - leftWidth - rightWidth - groupSpacing

	currentLeftX := 0
	currentRightX := barWidth

	for i := range units {
		if units[i].Position == "left" {
			units[i].XOffset = currentLeftX
			currentLeftX += units[i].Width + groupSpacing
		} else if units[i].Position == "right" {
			currentRightX -= units[i].Width + groupSpacing
			units[i].XOffset = currentRightX + groupSpacing
		} else if units[i].Position == "center" {
			units[i].XOffset = centerX
			centerX += units[i].Width + groupSpacing
		} else {
			units[i].XOffset = currentLeftX
			currentLeftX += units[i].Width + groupSpacing
		}
	}

	_ = centerWidth
	return units
}

func hasExplicitPosition(units []module.LayoutUnit) bool {
	for _, unit := range units {
		switch unit.Position {
		case "left", "center", "right":
			return true
		}
	}
	return false
}

type modulePosition struct {
	Index int
	X     int
}

func calculateModulePositions(units []module.LayoutUnit, moduleWidths []int) []modulePosition {
	positions := make([]modulePosition, 0, len(units))
	for _, unit := range units {
		currentX := unit.XOffset
		for _, idx := range unit.ModuleIndices {
			positions = append(positions, modulePosition{Index: idx, X: currentX})
			if idx >= 0 && idx < len(moduleWidths) {
				currentX += moduleWidths[idx]
			}
		}
	}
	return positions
}

func (b *Bar) registerUIClickHandlers(ctx context.Context) error {
	uiTree, err := ui.RenderBarWithModules(ctx, nil)
	if err != nil {
		return err
	}
	b.walkAndRegisterClicks(uiTree.Root)
	return nil
}

func (b *Bar) walkAndRegisterClicks(node *module.Node) {
	if node == nil {
		return
	}
	if node.Action != nil && node.Action.Type == module.ActionClick {
		payload := node.Action.Payload
		log.Debug("bar: registering click handler", "payload", payload)
		existing := b.clickHdlr.GetHandler(payload)
		if existing != nil {
			oldHandler := existing
			b.clickHdlr.RegisterModule(payload, func(action *module.Action) error {
				if err := oldHandler(action); err != nil {
					return err
				}
				ui.InvokeClickHandler(action.Payload)
				return nil
			})
		} else {
			b.clickHdlr.RegisterModule(payload, func(action *module.Action) error {
				ui.InvokeClickHandler(action.Payload)
				return nil
			})
		}
	}
	for _, child := range node.Children {
		b.walkAndRegisterClicks(child)
	}
}

func (b *Bar) RunDebugRender(ctx context.Context) error {
	if len(b.modules) == 0 {
		if err := b.loadModules(ctx); err != nil {
			return fmt.Errorf("failed to load modules: %w", err)
		}
	}

	moduleOutputs := make(map[string]*module.RenderTree, len(b.modules))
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
		moduleOutputs[mod.Name()] = tree
		trees[i] = tree
	}

	mergedTree, err := ui.RenderBarWithModules(ctx, moduleOutputs)
	if err != nil {
		log.Error("bar: merged render failed", "error", err)
	}

	if err := b.registerUIClickHandlers(ctx); err != nil {
		log.Error("bar: failed to register UI click handlers", "error", err)
	}

	trees = ui.FlattenRenderTree(mergedTree)
	if len(trees) == 0 {
		return nil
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

	barWidth := 1920
	barHeight := b.config.Bar.Height
	if b.surface != nil {
		if s, ok := b.surface.(interface{ GetWidth() int }); ok {
			barWidth = s.GetWidth()
		}
	}
	if b.debugWidth > 0 {
		barWidth = b.debugWidth
	}

	if position == display.PositionLeft || position == display.PositionRight {
		barWidth, barHeight = barHeight, barWidth
	}

	separatorWidth := b.config.Theme.SeparatorWidth
	moduleWidths := b.getModuleWidthsWithSeparators(trees, separatorWidth)
	units := b.buildTreeLayoutUnits(trees)

	for i := range units {
		for _, idx := range units[i].ModuleIndices {
			if idx >= 0 && idx < len(trees) && trees[idx] != nil && trees[idx].Root != nil {
				style := trees[idx].Root.Style
				units[i].Segment = module.SegmentStyle{
					Background:   style.Background,
					Foreground:   style.Color,
					SeparatorBg:  style.SeparatorBg,
					BorderRadius: style.BorderRadius,
				}
				units[i].Margin = style.Margin
				units[i].Padding = style.Padding
				_, ch := b.canvasRenderer.MeasureNodeDimensions(trees[idx].Root)
				if ch > 0 {
					units[i].ContentHeight = ch
				}
				break
			}
		}
		if units[i].ContentHeight == 0 {
			units[i].ContentHeight = barHeight
		}
	}

	units = computeFlexLayout(units, moduleWidths, barWidth, barHeight, b.justifyContent, b.alignItems)
	if hasExplicitPosition(units) {
		units = b.positionUnitsByPosition(units, barWidth)
	}

	bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
	fg := &module.Color{R: 200, G: 200, B: 200, A: 255}
	if b.config.Theme.Background != nil {
		bg = &module.Color{R: b.config.Theme.Background.R, G: b.config.Theme.Background.G, B: b.config.Theme.Background.B, A: b.config.Theme.Background.A}
	}
	if b.config.Theme.Foreground != nil {
		fg = &module.Color{R: b.config.Theme.Foreground.R, G: b.config.Theme.Foreground.G, B: b.config.Theme.Foreground.B, A: b.config.Theme.Foreground.A}
	}

	img, regions, err := b.canvasRenderer.Image(trees, barWidth, barHeight, bg, fg, units)
	if err != nil {
		return fmt.Errorf("failed to render canvas: %w", err)
	}

	if b.debugImagePath != "" {
		f, err := os.Create(b.debugImagePath)
		if err != nil {
			return fmt.Errorf("failed to create debug image file: %w", err)
		}
		defer f.Close()

		if err := png.Encode(f, img); err != nil {
			return fmt.Errorf("failed to encode debug image: %w", err)
		}

		log.Info("bar: debug image written", "path", b.debugImagePath, "width", barWidth, "barHeight", barHeight)
	}

	fmt.Println("=== DEBUG RENDER ===")
	fmt.Println("layout (flex units):")
	for _, unit := range units {
		name := unit.Name
		if name == "" {
			name = "(group)"
		}
		fmt.Printf("  module=%s x=%d y=%d w=%d h=%d flex=%d\n", name, unit.XOffset, unit.YOffset, unit.Width, barHeight, unit.Flex)
	}

	fmt.Println("\nlayout (tree with click actions):")
	b.printLayoutTree(mergedTree.Root, units, regions, barHeight, 0, units, "")

	if len(regions) > 0 {
		fmt.Println("\nclick_regions (from render):")
		for _, r := range regions {
			modName := r.ModuleName
			if modName == "" {
				modName = "(unnamed)"
			}
			fmt.Printf("  module=%s x=%d y=%d w=%d h=%d\n", modName, r.X, r.Y, r.Width, r.Height)
		}
	}

	fmt.Println("\n=== END ===")
	return nil
}

func (b *Bar) calculateLayoutTreeNodeDimensions(node *module.Node, barHeight int) (width, h int) {
	if node == nil {
		return 0, barHeight
	}

	fontSize := node.Style.FontSize
	if fontSize <= 0 {
		fontSize = 12
	}

	paddingW := node.Style.Padding[1] + node.Style.Padding[3]
	paddingH := node.Style.Padding[0] + node.Style.Padding[2]
	marginW := node.Style.Margin[1] + node.Style.Margin[3]
	marginH := node.Style.Margin[0] + node.Style.Margin[2]
	borderW := node.Style.BorderWidth * 2

	switch node.Type {
	case module.NodeText:
		width = len(node.Text)*fontSize/2 + paddingW + marginW + borderW
		h = fontSize + paddingH + marginH
	case module.NodeIcon:
		width = fontSize
		if node.Style.Width > 0 {
			width = node.Style.Width
		}
		h = fontSize
		width += paddingW + marginW + borderW
		h += paddingH + marginH
	case module.NodeContainer:
		totalW := 0
		maxH := 0
		for _, child := range node.Children {
			cw, ch := b.calculateLayoutTreeNodeDimensions(child, barHeight)
			totalW += cw
			if ch > maxH {
				maxH = ch
			}
		}
		width = totalW + paddingW + marginW + borderW
		h = maxH + paddingH + marginH
	default:
		width = 50 + paddingW + marginW
		h = barHeight + paddingH + marginH
	}

	if h <= 0 {
		h = barHeight
	}

	return
}

func (b *Bar) printLayoutTree(node *module.Node, units []module.LayoutUnit, regions []render.ClickRegion, barHeight, depth int, allUnits []module.LayoutUnit, parentName string) {
	if node == nil {
		return
	}

	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}

	findClickRegion := func(action interface{}) (int, int, int, int) {
		for _, r := range regions {
			if r.Action == action {
				return r.X, r.Y, r.Width, r.Height
			}
		}
		return 0, 0, 0, 0
	}

	findClickRegionByModuleName := func(moduleName string) (int, int, int, int) {
		for _, r := range regions {
			if r.ModuleName == moduleName {
				return r.X, r.Y, r.Width, r.Height
			}
		}
		for _, r := range regions {
			if r.ModuleName != "" && strings.HasPrefix(moduleName, r.ModuleName) {
				return r.X, r.Y, r.Width, r.Height
			}
		}
		return 0, 0, 0, 0
	}

	actionPayload := func(a interface{}) string {
		if a == nil {
			return ""
		}
		m, ok := a.(*module.Action)
		if !ok {
			return ""
		}
		return m.Payload
	}

	switch node.Type {
	case module.NodeContainer:
		padding := node.Style.Padding
		margin := node.Style.Margin
		childName := parentName
		if node.ModuleName != "" {
			childName = node.ModuleName
		}
		if node.Style.Flex > 0 {
			childName = fmt.Sprintf("%s[f=%d]", parentName, node.Style.Flex)
		}
		fmt.Printf("%scontainer flex=%d pad=[%d,%d,%d,%d] mar=[%d,%d,%d,%d] children=%d\n",
			indent, node.Style.Flex,
			padding[0], padding[1], padding[2], padding[3],
			margin[0], margin[1], margin[2], margin[3],
			len(node.Children))
		for _, child := range node.Children {
			b.printLayoutTree(child, units, regions, barHeight, depth+1, allUnits, childName)
		}
	case module.NodeText:
		clickStr := "click=none"
		x, y, w, h := 0, 0, 0, 0
		effectiveModuleName := node.ModuleName
		if effectiveModuleName == "" && parentName != "" {
			effectiveModuleName = parentName
		}
		if node.Action != nil {
			if cx, cy, cw, ch := findClickRegion(node.Action); cw != 0 || ch != 0 {
				x, y, w, h = cx, cy, cw, ch
				clickStr = fmt.Sprintf("click=(%d,%d,%d,%d)", x, y, w, h)
			} else {
				w, h = b.calculateLayoutTreeNodeDimensions(node, barHeight)
				clickStr = fmt.Sprintf("click_action=%s", actionPayload(node.Action))
			}
		} else if effectiveModuleName != "" {
			if cx, cy, cw, ch := findClickRegionByModuleName(effectiveModuleName); cw != 0 || ch != 0 {
				x, y, w, h = cx, cy, cw, ch
				clickStr = fmt.Sprintf("click=(%d,%d,%d,%d)", x, y, w, h)
			} else {
				w, h = b.calculateLayoutTreeNodeDimensions(node, barHeight)
			}
		} else {
			w, h = b.calculateLayoutTreeNodeDimensions(node, barHeight)
		}
		padding := node.Style.Padding
		margin := node.Style.Margin
		modName := parentName
		if parentName != "" {
			modName = parentName + "." + node.Text
		} else {
			modName = node.Text
		}
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = 12
		}
		textW := len(node.Text) * fontSize / 2
		textH := fontSize
		paddingW := padding[1] + padding[3]
		paddingH := padding[0] + padding[2]
		marginW := margin[1] + margin[3]
		marginH := margin[0] + margin[2]
		fmt.Printf("%stext \"%s\" name=%s x=%d y=%d w=%d h=%d txt=[%d,%d]+pad(%d,%d)+mar(%d,%d)=(%d,%d) %s\n",
			indent, node.Text, modName, x, y, w, h,
			textW, textH, paddingW, paddingH, marginW, marginH, w, h,
			clickStr)
	case module.NodeIcon:
		clickStr := "click=none"
		x, y, w, h := 0, 0, 0, 0
		effectiveModuleName := node.ModuleName
		if effectiveModuleName == "" && parentName != "" {
			effectiveModuleName = parentName
		}
		if node.Action != nil {
			if cx, cy, cw, ch := findClickRegion(node.Action); cw != 0 || ch != 0 {
				x, y, w, h = cx, cy, cw, ch
				clickStr = fmt.Sprintf("click=(%d,%d,%d,%d)", x, y, w, h)
			} else {
				w, h = b.calculateLayoutTreeNodeDimensions(node, barHeight)
				clickStr = fmt.Sprintf("click_action=%s", actionPayload(node.Action))
			}
		} else if effectiveModuleName != "" {
			if cx, cy, cw, ch := findClickRegionByModuleName(effectiveModuleName); cw != 0 || ch != 0 {
				x, y, w, h = cx, cy, cw, ch
				clickStr = fmt.Sprintf("click=(%d,%d,%d,%d)", x, y, w, h)
			} else {
				w, h = b.calculateLayoutTreeNodeDimensions(node, barHeight)
			}
		} else {
			w, h = b.calculateLayoutTreeNodeDimensions(node, barHeight)
		}
		padding := node.Style.Padding
		margin := node.Style.Margin
		modName := parentName
		if parentName != "" {
			modName = parentName + ".icon"
		} else {
			modName = "icon"
		}
		fontSize := node.Style.FontSize
		if fontSize <= 0 {
			fontSize = 12
		}
		iconW := fontSize
		if node.Style.Width > 0 {
			iconW = node.Style.Width
		}
		iconH := fontSize
		paddingW := padding[1] + padding[3]
		paddingH := padding[0] + padding[2]
		marginW := margin[1] + margin[3]
		marginH := margin[0] + margin[2]
		fmt.Printf("%sicon name=%s x=%d y=%d w=%d h=%d ico=[%d,%d]+pad(%d,%d)+mar(%d,%d)=(%d,%d) %s\n",
			indent, modName, x, y, w, h,
			iconW, iconH, paddingW, paddingH, marginW, marginH, w, h,
			clickStr)
	default:
		if len(node.Children) > 0 {
			for _, child := range node.Children {
				b.printLayoutTree(child, units, regions, barHeight, depth, allUnits, parentName)
			}
		}
	}
}

func calculateBarPosition(pos display.Position, width, barHeight int) (int, int) {
	x, y := 0, 0
	switch pos {
	case display.PositionTop:
		y = 0
	case display.PositionBottom:
		y = 1080 - barHeight
	case display.PositionLeft:
		x = 0
	case display.PositionRight:
		x = 1920 - width
	}
	return x, y
}

func calculateBarPositionFromSurface(surface display.BarSurface, pos display.Position) (int, int) {
	screenWidth, screenHeight := 1920, 1080
	if withScreenSize, ok := surface.(interface{ GetScreenSize() (int, int) }); ok {
		if w, h := withScreenSize.GetScreenSize(); w > 0 && h > 0 {
			screenWidth = w
			screenHeight = h
		}
	}

	width := surface.GetWidth()
	barHeight := surface.GetHeight()

	x, y := 0, 0
	switch pos {
	case display.PositionTop:
		y = 0
	case display.PositionBottom:
		y = screenHeight - barHeight
	case display.PositionLeft:
		x = 0
	case display.PositionRight:
		x = screenWidth - width
	}
	return x, y
}
