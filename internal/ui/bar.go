package ui

import (
	"context"
	"time"

	module "my_bar/internal/bar_components"
	uicomponent "my_bar/internal/ui/components"
)

func BarUI() Element {
	return BarUIWithTheme(nil)
}

func BarUIWithTheme(theme *uicomponent.Theme) Element {
	return Window(map[string]any{
		"title":  "my_bar",
		"width":  1920,
		"height": 30,
	},
		Flex(map[string]any{
			"direction": "row",
			"justify":   "space-between",
			"gap":       0,
		},

			Workspace(map[string]any{"interval": "1s", "theme": theme}),
			Button("Click Me", map[string]any{
				"onClick": func() {},
			}),

			Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-start",
				"gap":       3,
			},
				CPU(map[string]any{"interval": "60s", "theme": theme}),
				RAM(map[string]any{"interval": "2s", "theme": theme}),
				Disk(map[string]any{"interval": "30s", "theme": theme}),
				Battery(map[string]any{"interval": "30s", "theme": theme}),
				Volume(map[string]any{"interval": "2s", "theme": theme}),
				Microphone(map[string]any{"interval": "2s", "theme": theme}),
				Datetime(map[string]any{"interval": "1s", "theme": theme}),
				Traybar(map[string]any{"interval": "1s", "theme": theme}),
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
	tree := renderBarWithLifecycle(ctx, BarUIWithTheme(theme), moduleOutputs)
	return tree, nil
}

func renderBarWithLifecycle(ctx context.Context, root Element, moduleOutputs map[string]*module.RenderTree) *module.RenderTree {
	app := uicomponent.NewApplication()
	defer app.Close()

	rootNode := uicomponent.BuildComponentTree(toComponentElement(root), moduleOutputs, nil)
	if rootNode == nil {
		return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}
	}

	updatedTrees := make(chan *module.RenderTree, 1)
	app.OnUpdate = func() {
		tree := uicomponent.RenderNodeTree(app.Context(), rootNode)
		select {
		case updatedTrees <- tree:
		default:
			select {
			case <-updatedTrees:
			default:
			}
			updatedTrees <- tree
		}
	}

	loopCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go app.RunUpdateLoop(loopCtx)

	uicomponent.TriggerSubtree(app.Context(), rootNode, app.RequestUpdate)

	select {
	case tree := <-updatedTrees:
		if tree != nil {
			return tree
		}
	case <-ctx.Done():
	case <-time.After(100 * time.Millisecond):
	}

	if tree := uicomponent.RenderNodeTree(ctx, rootNode); tree != nil {
		return tree
	}

	return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}
}

func toComponentElement(el Element) uicomponent.ElementSpec {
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
