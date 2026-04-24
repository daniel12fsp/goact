package demo

import (
	"my_bar_root/apps/demo/components"
	dsl "ui_toolkit/dsl"
)

func RenderRoot(onClose func()) dsl.Element {
	return dsl.Window(map[string]any{
		"title":  "demo",
		"width":  1920,
		"height": 1080,
		"style": map[string]any{
			"position":    "top",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
		},
	},
		dsl.Scrollable(map[string]any{},
			dsl.Flex(map[string]any{"direction": "column", "justify": "flex-start", "gap": 1},
				dsl.Button("Close", map[string]any{"onClick": func() {
					if onClose != nil {
						onClose()
					}
				}}),
				dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 1},
					section("input", components.InputDemo()),
					section("dropdown", components.DropdownDemo()),
				),
			),
		),
	)
}

func section(name string, component dsl.Element) dsl.Element {
	return dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 2},
		dsl.Text("["+name+"]"),
		component,
	)
}
