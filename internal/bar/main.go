//go:build ignore

package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	barpkg "my_bar/internal/bar"
	module "my_bar/internal/bar/components"
	"my_bar/internal/config"
	"my_bar/internal/display"
	"my_bar/internal/log"
	"my_bar/internal/render"
	"my_bar/internal/ui"
)

func buildRuntimeConfig() *config.Config {
	return &config.Config{
		Bar: config.BarConfig{
			Display:        "x11",
			Position:       "bottom",
			Height:         30,
			Font:           "FiraCode Nerd Font",
			JustifyContent: "space-between",
			AlignItems:     "center",
			MaxUpdateHz:    30,
			TrayEnabled:    false,
			TrayWidth:      100,
			TrayPosition:   "right",
		},
		Theme: config.DefaultThemeConfig(),
		UI:    config.UIConfig{Enabled: true, Height: 30},
	}
}

func parseLogLevel(level string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info", "":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("invalid log level %q (valid: debug, info, warn, error)", level)
	}
}

func main() {
	var logLevel string
	flag.StringVar(&logLevel, "log-level", "info", "Log level: debug, info, warn, error")
	flag.Parse()

	level, err := parseLogLevel(logLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid startup options: %v\n", err)
		os.Exit(1)
	}
	log.Init(os.Stderr, level)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		cancel()
	}()

	cfg := buildRuntimeConfig()
	b := barpkg.New(cfg, false, false)
	if err := b.Start(ctx); err != nil {
		log.Error("failed to start modules", "error", err)
		os.Exit(1)
	}
	defer b.Stop()

	fonts, err := render.NewFontManager(cfg.Bar.Font)
	if err != nil {
		log.Error("failed to initialize font manager", "error", err)
		os.Exit(1)
	}
	defer fonts.Close()

	canvasRenderer, err := render.NewCanvasRendererWithIcons(fonts, render.NewIconProvider())
	if err != nil {
		log.Error("failed to initialize canvas renderer", "error", err)
		os.Exit(1)
	}
	canvasRenderer.SetTheme(cfg.Theme)

	backendType := cfg.Bar.Display
	if backendType == display.DisplayAuto {
		backendType, err = display.DetectDisplay()
		if err != nil {
			log.Error("failed to detect display", "error", err)
			os.Exit(1)
		}
	}

	backend, err := display.NewDisplayBackend(backendType)
	if err != nil {
		log.Error("failed to create display backend", "error", err)
		os.Exit(1)
	}
	defer backend.Close()

	position := display.PositionTop
	switch cfg.Bar.Position {
	case "bottom":
		position = display.PositionBottom
	case "left":
		position = display.PositionLeft
	case "right":
		position = display.PositionRight
	}

	if err := backend.Init(&display.DisplayConfig{Type: backendType, Position: position, Height: cfg.Bar.Height}); err != nil {
		log.Error("failed to initialize display backend", "error", err)
		os.Exit(1)
	}

	surface, err := backend.CreateBar(display.BarOptions{Position: position, Height: cfg.Bar.Height})
	if err != nil {
		log.Error("failed to create bar surface", "error", err)
		os.Exit(1)
	}
	defer surface.Close()

	var mu sync.RWMutex
	var regions []render.ClickRegion

	click := func(x, y int) error {
		mu.RLock()
		defer mu.RUnlock()
		point := image.Pt(x, y)
		for i := len(regions) - 1; i >= 0; i-- {
			r := regions[i]
			if point.In(r.Bounds) && r.EventPayload != "" {
				ui.InvokeClickHandler(r.EventPayload)
				return nil
			}
		}
		return nil
	}

	backend.SetClickHandler(func(action interface{}) error {
		switch a := action.(type) {
		case display.ClickPoint:
			return click(a.X, a.Y)
		case *display.ClickPoint:
			if a == nil {
				return nil
			}
			return click(a.X, a.Y)
		default:
			return nil
		}
	})

	renderFrame := func() error {
		tree, err := b.Render(ctx)
		if err != nil {
			return err
		}
		trees := ui.FlattenRenderTree(tree)
		width := surface.GetWidth()
		if width <= 0 {
			width = 1920
		}

		bg := &module.Color{R: 30, G: 30, B: 30, A: 255}
		fg := &module.Color{R: 200, G: 200, B: 200, A: 255}
		if cfg.Theme.Background != nil {
			bg = &module.Color{R: cfg.Theme.Background.R, G: cfg.Theme.Background.G, B: cfg.Theme.Background.B, A: cfg.Theme.Background.A}
		}
		if cfg.Theme.Foreground != nil {
			fg = &module.Color{R: cfg.Theme.Foreground.R, G: cfg.Theme.Foreground.G, B: cfg.Theme.Foreground.B, A: cfg.Theme.Foreground.A}
		}

		layoutUnits := ui.ComputeTopLevelLayoutUnits(barpkg.RenderRoot(cfg.Theme), trees, width, cfg.Bar.Height, canvasRenderer.MeasureNode)
		img, newRegions, err := canvasRenderer.Image(trees, width, cfg.Bar.Height, bg, fg, layoutUnits)
		if err != nil {
			return err
		}

		mu.Lock()
		regions = newRegions
		mu.Unlock()

		return surface.Update(img, newRegions, click, func(x, y int, tooltip string) {})
	}

	if err := renderFrame(); err != nil {
		log.Error("initial render failed", "error", err)
		os.Exit(1)
	}

	if err := surface.Show(); err != nil {
		log.Error("failed to show bar", "error", err)
		os.Exit(1)
	}

	tick := time.Second / time.Duration(cfg.Bar.MaxUpdateHz)
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := renderFrame(); err != nil {
					log.Error("render failed", "error", err)
				}
			}
		}
	}()

	if err := backend.ProcessEvents(ctx); err != nil && err != context.Canceled {
		log.Error("event loop failed", "error", err)
		os.Exit(1)
	}
}
