package ui

import (
	"context"

	uicomponent "my_bar/internal/ui_toolkit/ui/components"

	dsl "my_bar/internal/ui_toolkit/dsl"
)

func BarUI() dsl.Element {
	return BarUIWithTheme(nil)
}

func BarUIWithTheme(theme *uicomponent.Theme) dsl.Element {
	modules := uiModules()

	return dsl.Window(map[string]any{
		"title":  "my_bar",
		"width":  1920,
		"height": 30,
	},
		dsl.Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},

			dsl.Module("workspace", map[string]any{"interval": "1s", "theme": theme}, modules["workspace"]),
			dsl.Button("Click Me", map[string]any{
				"onClick": func() {},
			}),

			dsl.Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-start",
				"gap":       3,
			},
				dsl.Module("cpu", map[string]any{"interval": "60s", "theme": theme}, modules["cpu"]),
				dsl.Module("ram", map[string]any{"interval": "2s", "theme": theme}, modules["ram"]),
				dsl.Module("disk", map[string]any{"interval": "30s", "theme": theme}, modules["disk"]),
				dsl.Module("battery", map[string]any{"interval": "30s", "theme": theme}, modules["battery"]),
				dsl.Module("volume", map[string]any{"interval": "2s", "theme": theme}, modules["volume"]),
				dsl.Module("microphone", map[string]any{"interval": "2s", "theme": theme}, modules["microphone"]),
				dsl.Module("datetime", map[string]any{"interval": "1s", "theme": theme}, modules["datetime"]),
				dsl.Module("traybar", map[string]any{"interval": "1s", "theme": theme}, modules["traybar"]),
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

func RenderBar(ctx context.Context) (*uicomponent.RenderTree, error) {
	return RenderBarWithModulesAndTheme(ctx, nil, nil)
}

func RenderBarWithModules(ctx context.Context, moduleOutputs map[string]*uicomponent.RenderTree) (*uicomponent.RenderTree, error) {
	return RenderBarWithModulesAndTheme(ctx, moduleOutputs, nil)
}

func RenderBarWithModulesAndTheme(ctx context.Context, moduleOutputs map[string]*uicomponent.RenderTree, theme *uicomponent.Theme) (*uicomponent.RenderTree, error) {
	tree := uicomponent.RenderElementTree(ctx, toComponentElement(BarUIWithTheme(theme)), moduleOutputs, nil)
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

func RegisterClickHandler(payload string, fn func()) {
	uicomponent.RegisterClickHandler(payload, fn)
}

func InvokeClickHandler(payload string) {
	uicomponent.InvokeClickHandler(payload)
}

func HasClickHandler(payload string) bool {
	return uicomponent.HasClickHandler(payload)
}

func ResetClickHandlers() {
	uicomponent.ResetClickHandlers()
}
