package searchtower

import (
	dsl "toolkit/dsl"
)

// RenderRoot builds the DSL element tree for the search tower window.
func RenderRoot(config Config, controller *SearchTower) dsl.Element {
	props := map[string]any{
		"name":       "search-query",
		"defaultTab": config.DefaultTab,
		"maxVisible": 40,
		"overflow":   "auto",
	}
	if controller != nil {
		props["controller"] = controller
	}

	return dsl.Window(map[string]any{
		"title":      "search_tower",
		"windowRole": "normal",
		"width":      640,
		"height":     480,
		"style": map[string]any{
			"position":    "top",
			"font":        "FiraCode Nerd Font",
			"maxUpdateHz": 30,
		},
	},
		dsl.Flex(map[string]any{"direction": "row", "justify": "center"},
			dsl.SearchTower(props),
		),
	)
}
