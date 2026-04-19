package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"my_bar/internal/config"
	dsl "my_bar/internal/dsl"
	"my_bar/internal/log"
	uicomponent "my_bar/internal/ui/components"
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
		UI: config.UIConfig{
			Enabled: true,
			Height:  30,
		},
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

	log.SetDebugModule("")
	log.Init(os.Stderr, level)

	cfg := buildRuntimeConfig()
	theme := toComponentTheme(cfg.Theme)
	renderTree := uicomponent.RenderElementTree(context.Background(), toElementSpec(barDSL(theme)), nil, nil)
	if renderTree == nil || renderTree.Root == nil {
		log.Error("render failed", "error", "nil render tree")
		os.Exit(1)
	}

	log.Info("dsl render complete", "root_type", renderTree.Root.Type, "children", len(renderTree.Root.Children), "log_level", strings.ToLower(logLevel))
}

func barDSL(theme *uicomponent.Theme) dsl.Element {
	return dsl.Window(map[string]any{"title": "my_bar", "width": 1920, "height": 30},
		dsl.Flex(map[string]any{"direction": "row", "justify": "space-between", "gap": 0},
			dsl.Workspace(map[string]any{"interval": "1s", "theme": theme}),
			dsl.Button("Click Me", map[string]any{"onClick": func() {}}),
			dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 3},
				dsl.CPU(map[string]any{"interval": "60s", "theme": theme}),
				dsl.RAM(map[string]any{"interval": "2s", "theme": theme}),
				dsl.Disk(map[string]any{"interval": "30s", "theme": theme}),
				dsl.Battery(map[string]any{"interval": "30s", "theme": theme}),
				dsl.Volume(map[string]any{"interval": "2s", "theme": theme}),
				dsl.Microphone(map[string]any{"interval": "2s", "theme": theme}),
				dsl.Datetime(map[string]any{"interval": "1s", "theme": theme}),
				dsl.Traybar(map[string]any{"interval": "1s", "theme": theme}),
			),
		),
	)
}

func toElementSpec(el dsl.Element) uicomponent.ElementSpec {
	out := uicomponent.ElementSpec{
		Type:        el.Type,
		Props:       el.Props,
		Text:        el.Text,
		Constructor: el.Constructor,
	}
	if len(el.Children) > 0 {
		out.Children = make([]uicomponent.ElementSpec, 0, len(el.Children))
		for _, child := range el.Children {
			out.Children = append(out.Children, toElementSpec(child))
		}
	}
	return out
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
