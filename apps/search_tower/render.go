package searchtower

import (
	dsl "toolkit/dsl"
	uicomponent "toolkit/ui/components"
)

// RenderRoot builds the DSL element tree for the search tower window.
func RenderRoot(config Config, controller uicomponent.SearchTowerController) dsl.Element {
	props := map[string]any{
		"name":       "search-query",
		"defaultTab": config.DefaultTab,
		"maxVisible": 11,
		"overflow":   "auto",
		"gap":        8,
		"style": map[string]any{
			// Content width plus 8px padding and 1px border on each side
			// must exactly fill the 455px window.
			"width": 437,
			// Content height plus 8px top/5px bottom padding and two
			// border pixels must exactly fill the 422px window.
			"height":     407,
			"color":      "#d5d9e2",
			"background": "#1f232b",
		},
	}
	if controller != nil {
		props["controller"] = controller
	}

	return dsl.Window(map[string]any{
		"title":        "search_tower",
		"windowRole":   "normal",
		"windowRadius": 12,
		"width":        455,
		"height":       422,
		"style": map[string]any{
			"position":    "top",
			"font":        "DejaVu Sans",
			"maxUpdateHz": 30,
			"color":       "#d5d9e2",
			"background":  "#1f232b",
		},
	},
		dsl.Flex(map[string]any{"direction": "column", "align": "stretch", "justify": "start"},
			dsl.SearchTower(props),
		),
	)
}
