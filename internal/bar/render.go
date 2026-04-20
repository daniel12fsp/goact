package bar

import (
	"my_bar/internal/config"
	dsl "my_bar/internal/ui_toolkit/dsl"
	uicomponent "my_bar/internal/ui_toolkit/ui/components"
)

func RenderRoot(theme config.ThemeConfig) dsl.Element {
	return render(toComponentTheme(theme))
}

func render(theme *uicomponent.Theme) dsl.Element {
	return dsl.Window(map[string]any{
		"title":  "my_bar",
		"width":  1920,
		"height": 30,
		"style": map[string]any{
			"position":    "bottom",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
		},
	},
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
