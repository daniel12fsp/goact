package ui

import (
	"context"

	module "my_bar/internal/bar/components"
	uicomponent "my_bar/internal/ui_toolkit/ui/components"

	dsl "my_bar/internal/ui_toolkit/dsl"
)

func BarUI() dsl.Element {
	return BarUIWithTheme(nil)
}

func BarUIWithTheme(theme *uicomponent.Theme) dsl.Element {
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

			dsl.Workspace(map[string]any{"interval": "1s", "theme": theme}),
			dsl.Button("Click Me", map[string]any{
				"onClick": func() {},
			}),

			dsl.Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-start",
				"gap":       3,
			},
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

func RenderBar(ctx context.Context) (*module.RenderTree, error) {
	return RenderBarWithModulesAndTheme(ctx, nil, nil)
}

func RenderBarWithModules(ctx context.Context, moduleOutputs map[string]*module.RenderTree) (*module.RenderTree, error) {
	return RenderBarWithModulesAndTheme(ctx, moduleOutputs, nil)
}

func RenderBarWithModulesAndTheme(ctx context.Context, moduleOutputs map[string]*module.RenderTree, theme *uicomponent.Theme) (*module.RenderTree, error) {
	tree := uicomponent.RenderElementTree(ctx, toComponentElement(BarUIWithTheme(theme)), moduleOutputs, nil)
	return tree, nil
}

func toComponentElement(el dsl.Element) uicomponent.ElementSpec {
	out := uicomponent.ElementSpec{
		Type:        el.Type,
		Props:       el.Props,
		Text:        el.Text,
		Constructor: el.Constructor,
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
