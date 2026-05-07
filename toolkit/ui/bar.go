// Package ui provides the UI toolkit framework for rendering X11 bars and overlay windows.
package ui

import (
	"context"

	uicomponent "toolkit/ui/components"

	dsl "toolkit/dsl"
)

// BarUI returns the default bar DSL element tree with all standard modules.
func BarUI() dsl.Element {
	return BarUIWithTheme(nil)
}

// BarUIWithTheme returns the bar DSL element tree with an optional theme.
func BarUIWithTheme(_ *uicomponent.Theme) dsl.Element {
	modules := uiModules()

	return dsl.Window(map[string]any{
		"title":  "ui_toolkit",
		"width":  1920,
		"height": 30,
	},
		dsl.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},

			dsl.Module("workspace", map[string]any{"interval": "1s"}, modules["workspace"]),
			dsl.Button("Click Me", map[string]any{
				"onClick": func() {},
			}),

			dsl.Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-start",
				"gap":       3,
			},
				dsl.Module("cpu", map[string]any{"interval": "60s"}, modules["cpu"]),
				dsl.Module("ram", map[string]any{"interval": "2s"}, modules["ram"]),
				dsl.Module("disk", map[string]any{"interval": "30s"}, modules["disk"]),
				dsl.Module("battery", map[string]any{"interval": "30s"}, modules["battery"]),
				dsl.Module("volume", map[string]any{"interval": "2s"}, modules["volume"]),
				dsl.Module("microphone", map[string]any{"interval": "2s"}, modules["microphone"]),
				dsl.Module("datetime", map[string]any{"interval": "1s"}, modules["datetime"]),
				dsl.Module("traybar", map[string]any{"interval": "1s"}, modules["traybar"]),
			),
		),
	)
}

func uiModules() map[string]uicomponent.RuntimeComponent {
	return map[string]uicomponent.RuntimeComponent{
		"workspace":  nil,
		"cpu":        nil,
		"ram":        nil,
		"disk":       nil,
		"battery":    nil,
		"volume":     nil,
		"microphone": nil,
		"datetime":   nil,
		"traybar":    nil,
	}
}

// RenderBar renders the default bar UI into a render tree.
func RenderBar(ctx context.Context) (*uicomponent.RenderTree, error) {
	return RenderBarWithModulesAndTheme(ctx, nil, nil)
}

// RenderBarWithModules renders the bar UI with pre-rendered module outputs.
func RenderBarWithModules(ctx context.Context, moduleOutputs map[string]*uicomponent.RenderTree) (*uicomponent.RenderTree, error) {
	return RenderBarWithModulesAndTheme(ctx, moduleOutputs, nil)
}

// RenderBarWithModulesAndTheme renders the bar UI with modules and an optional theme.
func RenderBarWithModulesAndTheme(ctx context.Context, moduleOutputs map[string]*uicomponent.RenderTree, theme *uicomponent.Theme) (*uicomponent.RenderTree, error) {
	tree := uicomponent.RenderElementTree(ctx, toComponentElement(BarUIWithTheme(theme)), moduleOutputs, nil, nil)
	return tree, nil
}

func toComponentElement(el dsl.Element) uicomponent.ElementSpec {
	out := uicomponent.ElementSpec{
		Type:  el.Type,
		Props: el.Props,
		Text:  el.Text,
	}
	if len(el.Children) > 0 {
		out.Children = make([]uicomponent.ElementSpec, 0, len(el.Children))
		for _, child := range el.Children {
			out.Children = append(out.Children, toComponentElement(child))
		}
	}
	return out
}

// RegisterClickHandler registers a click handler for the given payload string.
func RegisterClickHandler(payload string, fn func()) {
	uicomponent.RegisterClickHandler(payload, fn)
}

// InvokeClickHandler invokes the click handler registered for the given payload.
func InvokeClickHandler(payload string) {
	uicomponent.InvokeClickHandler(payload)
}

// HasClickHandler reports whether a click handler is registered for the payload.
func HasClickHandler(payload string) bool {
	return uicomponent.HasClickHandler(payload)
}

// ResetClickHandlers clears all registered click handlers.
func ResetClickHandlers() {
	uicomponent.ResetClickHandlers()
}
