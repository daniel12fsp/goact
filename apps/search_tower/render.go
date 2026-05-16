package searchtower

import (
	dsl "toolkit/dsl"
)

// RenderRoot builds the DSL element tree for the search tower window.
func RenderRoot(config Config, controller *SearchTower) dsl.Element {
	props := map[string]any{
		"defaultTab": config.DefaultTab,
		"maxVisible": 40,
		"overflow":   "auto",
	}
	if controller != nil {
		props["controller"] = controller
	}

	return dsl.Window(map[string]any{
		"title":  "search_tower",
		"width":  100,
		"height": 800,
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
