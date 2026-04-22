package llmctx

import "sort"

type RouteDefinition struct {
	Name     string
	Keywords []string
	Files    []string
}

type Catalog struct {
	Tier1  []string
	Routes map[string]RouteDefinition
}

func DefaultCatalog() Catalog {
	tier1 := defaultTier1Files()
	routes := defaultRoutes()
	addComponentRoutes(routes)

	return Catalog{
		Tier1:  tier1,
		Routes: routes,
	}
}

func defaultTier1Files() []string {
	return []string{
		"ARCHITECTURE.md",
		"internal/ui_toolkit/ui/components/runtime_types.go",
		"internal/bar/components/types.go",
		"internal/ui_toolkit/dsl/dsl.go",
	}
}

func defaultRoutes() map[string]RouteDefinition {
	return map[string]RouteDefinition{
		"startup": {
			Name:     "startup",
			Keywords: []string{"startup", "bootstrap", "init", "main", "runtime", "wiring"},
			Files:    []string{"internal/bar/main.go", "internal/bar/runtime.go", "internal/bar/render.go", "internal/ui_toolkit/dsl/dsl.go"},
		},
		"render": {
			Name:     "render",
			Keywords: []string{"render", "draw", "canvas", "output", "paint"},
			Files: []string{
				"internal/ui_toolkit/ui/bar.go",
				"internal/ui_toolkit/ui/components/lifecycle_render.go",
				"internal/ui_toolkit/ui/components/render_tree.go",
				"internal/ui_toolkit/render/canvas_renderer.go",
				"internal/ui_toolkit/render/canvas.go",
				"internal/ui_toolkit/render/image_provider.go",
			},
		},
		"layout": {
			Name:     "layout",
			Keywords: []string{"layout", "flex", "width", "height", "intrinsic", "align"},
			Files:    []string{"internal/ui_toolkit/ui/layout.go", "internal/ui_toolkit/flex/types.go", "internal/ui_toolkit/ui/components/layout_bridge.go"},
		},
		"module-lifecycle": {
			Name:     "module-lifecycle",
			Keywords: []string{"module", "lifecycle", "poller", "update", "trigger"},
			Files: []string{
				"internal/ui_toolkit/ui/components/runtime_types.go",
				"internal/bar/components/types.go",
				"internal/bar/runtime.go",
				"internal/bar/components/shared/poller.go",
			},
		},
		"runtime-rebuild": {
			Name:     "runtime-rebuild",
			Keywords: []string{"rebuild", "reload", "refresh", "runtime"},
			Files:    []string{"internal/bar/runtime.go", "internal/bar/render.go", "internal/ui_toolkit/dsl/dsl.go", "internal/ui_toolkit/ui/components/lifecycle_render.go"},
		},
		"component-materialization": {
			Name:     "component-materialization",
			Keywords: []string{"materialization", "tree", "builder", "component tree", "container"},
			Files: []string{
				"internal/ui_toolkit/ui/components/tree_builder.go",
				"internal/ui_toolkit/ui/components/container.go",
				"internal/ui_toolkit/ui/components/module_base.go",
				"internal/ui_toolkit/dsl/dsl.go",
			},
		},
		"event-pipeline": {
			Name:     "event-pipeline",
			Keywords: []string{"event", "input", "focus", "handler", "click"},
			Files: []string{
				"internal/ui_toolkit/ui/components/events.go",
				"internal/ui_toolkit/ui/components/handlers.go",
				"internal/ui_toolkit/ui/components/focus.go",
				"internal/ui_toolkit/ui/components/runtime_types.go",
			},
		},
		"traybar-integration": {
			Name:     "traybar-integration",
			Keywords: []string{"tray", "traybar", "icon", "systray"},
			Files: []string{
				"internal/bar/components/traybar/traybar.go",
				"internal/bar/components/traybar/tray_process.go",
				"internal/ui_toolkit/ui/components/runtime_types.go",
				"docs/modules/traybar.md",
			},
		},
		"workspace-wm": {
			Name:     "workspace-wm",
			Keywords: []string{"workspace", "window manager", "wm", "desktop"},
			Files: []string{
				"internal/bar/components/workspace/workspace.go",
				"internal/bar/components/wm/wm_manager.go",
				"internal/bar/components/wm/wm_detect.go",
				"internal/ui_toolkit/ui/components/runtime_types.go",
			},
		},
	}
}

func addComponentRoutes(routes map[string]RouteDefinition) {
	for _, component := range []string{"cpu", "ram", "disk", "traybar", "workspace", "wm"} {
		name := "component-" + component
		routes[name] = RouteDefinition{
			Name:     name,
			Keywords: []string{"component", component, "module " + component},
			Files: []string{
				"internal/bar/components/" + component + "/config.go",
				"internal/bar/components/" + component + "/metrics.go",
				"internal/bar/components/" + component + "/" + component + ".go",
			},
		}
	}
}

func (c Catalog) RouteNames() []string {
	names := make([]string, 0, len(c.Routes))
	for name := range c.Routes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
