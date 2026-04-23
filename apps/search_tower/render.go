package searchtower

import (
	"my_bar_root/apps/search_tower/tabs"
	dsl "ui_toolkit/dsl"
	uicomponent "ui_toolkit/ui/components"
)

func RenderRoot(config SearchTowerConfig, history []HistoryEntry, sources map[string]tabs.TabSource) dsl.Element {
	st, _ := New(config, history, sources)

	props := map[string]any{
		"defaultTab": config.DefaultTab,
	}
	if st != nil {
		props["controller"] = st
	}

	return dsl.Window(map[string]any{
		"title":  "search_tower",
		"width":  900,
		"height": 44,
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

func toElementSpec(el dsl.Element) uicomponent.ElementSpec {
	out := uicomponent.ElementSpec{Type: el.Type, Props: el.Props, Text: el.Text}
	if len(el.Children) == 0 {
		return out
	}
	out.Children = make([]uicomponent.ElementSpec, 0, len(el.Children))
	for _, child := range el.Children {
		out.Children = append(out.Children, toElementSpec(child))
	}
	return out
}
