package demo

import (
	"demo/components"
	dsl "toolkit/dsl"
)

// RenderRoot builds the DSL element tree for the demo window.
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
		"onKeyPress": func(ev *dsl.KeyEvent) {
			if ev.KeySym == dsl.KeySymEscape && onClose != nil {
				onClose()
				ev.StopPropagation()
			}
		},
	},
		dsl.Scrollable(map[string]any{},
			dsl.Flex(map[string]any{"direction": "column", "justify": "flex-start", "gap": 1},
				dsl.Button("Close", map[string]any{"name": "demo-close", "onClick": func() {
					if onClose != nil {
						onClose()
					}
				}}),
				dsl.Flex(map[string]any{"direction": "row", "justify": "flex-start", "gap": 1},
					components.InputDemo(),
					components.DropdownDemo(),
				),
			),
		),
	)
}
