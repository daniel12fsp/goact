package ui

import (
	"context"

	"my_bar/internal/module"
	"my_bar/internal/registry"
)

func GetModule(name string) func(string) module.Module {
	return func(n string) module.Module {
		mod, ok := registry.Get(n)
		if !ok {
			return nil
		}
		return mod
	}
}

func BarUI() Element {
	return Window(map[string]any{
		"title":  "my_bar",
		"width":  1920,
		"height": 30,
	},
		Flex(map[string]any{
			"direction": "row",
			"justify":   "flex-start",
			"gap":       10,
		},
			Module("workspace", nil),
			Module("cpu", nil),
			Module("memory", nil),
			Module("disk", nil),
			Module("battery", nil),
			Module("datetime", nil),
			Flex(map[string]any{
				"direction": "row",
				"gap":       5,
			},
				Text("Hello"),
				Button("Click Me", map[string]any{
					"onClick": func() {
						println("button clicked!")
					},
				}),
			),
			Module("traybar", nil),
		),
	)
}

func RenderBar(ctx context.Context) (*module.RenderTree, error) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{Type: module.NodeText, Text: "bar ui"},
			},
		},
	}
	return tree, nil
}
