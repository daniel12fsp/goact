package ui

import (
	"context"
	"sync"

	"my_bar/internal/log"
	"my_bar/internal/module"
	"my_bar/internal/registry"
)

var (
	clickHandlers     = make(map[string]func())
	clickHandlersLock sync.RWMutex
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
			"justify":   "space-between",
			"gap":       0,
		},

			Module("workspace", nil),

			Flex(map[string]any{
				"direction": "row",
				"justify":   "flex-start",
				"gap":       3,
			},
				Module("cpu", nil),
				Module("disk", nil),
				Module("battery", nil),
				Module("datetime", nil),
				Button("Click Me", map[string]any{
					"onClick": func() {
						log.Info("button clicked")
					},
				}),
				Module("traybar", nil),
			),
		),
	)
}

func RenderBar(ctx context.Context) (*module.RenderTree, error) {
	return RenderBarWithModules(ctx, nil)
}

func RenderBarWithModules(ctx context.Context, moduleOutputs map[string]*module.RenderTree) (*module.RenderTree, error) {
	ui := BarUI()
	tree := convertElementToRenderTreeWithModules(ctx, ui, moduleOutputs)
	return tree, nil
}

func convertElementToRenderTree(ctx context.Context, el Element) *module.RenderTree {
	return convertElementToRenderTreeWithModules(ctx, el, nil)
}

func convertElementToRenderTreeWithModules(ctx context.Context, el Element, moduleOutputs map[string]*module.RenderTree) *module.RenderTree {
	if el.Type == "" {
		return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}
	}
	switch el.Type {
	case "window":
		root := &module.Node{Type: module.NodeContainer}
		for _, child := range el.Children {
			childTree := convertElementToRenderTreeWithModules(ctx, child, moduleOutputs)
			if childTree != nil && childTree.Root != nil {
				root.Children = append(root.Children, childTree.Root)
			}
		}
		return &module.RenderTree{Root: root}
	case "flex":
		root := &module.Node{Type: module.NodeContainer}
		for _, child := range el.Children {
			childTree := convertElementToRenderTreeWithModules(ctx, child, moduleOutputs)
			if childTree != nil && childTree.Root != nil {
				root.Children = append(root.Children, childTree.Root)
			}
		}
		return &module.RenderTree{Root: root}
	case "text":
		return &module.RenderTree{
			Root: &module.Node{Type: module.NodeText, Text: el.Text},
		}
	case "button":
		onClickProp := el.Props["onClick"]
		var action *module.Action
		if onClickProp != nil {
			handlerKey := el.Text
			if fn, ok := onClickProp.(func()); ok {
				clickHandlersLock.Lock()
				clickHandlers[handlerKey] = fn
				clickHandlersLock.Unlock()
			}
			action = &module.Action{
				Type:    module.ActionClick,
				Payload: handlerKey,
			}
		}
		return &module.RenderTree{
			Root: &module.Node{
				Type:   module.NodeText,
				Text:   el.Text,
				Action: action,
			},
		}
	case "module":
		name, _ := el.Props["name"].(string)
		var tree *module.RenderTree
		if t, ok := moduleOutputs[name]; ok && t != nil {
			tree = composeModuleWithStaticElement(ctx, t, name, el)
		} else {
			mod := getModuleFromRegistry(name)
			if mod == nil {
				tree = &module.RenderTree{
					Root: &module.Node{
						Type: module.NodeText,
						Text: name,
					},
				}
			} else {
				var err error
				tree, err = mod.Output(ctx)
				if err != nil {
					tree = &module.RenderTree{
						Root: &module.Node{
							Type: module.NodeText,
							Text: name,
						},
					}
				}
			}
		}
		if tree != nil && tree.Root != nil {
			tree.Root.ModuleName = name
		}
		return tree
	default:
		return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}
	}
}

func composeModuleWithStaticElement(ctx context.Context, tree *module.RenderTree, name string, el Element) *module.RenderTree {
	if tree == nil || tree.Root == nil {
		return tree
	}
	onClickProp := el.Props["onClick"]
	if onClickProp == nil {
		return tree
	}
	composeClickHandler(tree.Root, el.Text, onClickProp)
	return tree
}

func composeClickHandler(node *module.Node, payload string, onClick interface{}) {
	if node == nil {
		return
	}
	if node.Action != nil {
		existingPayload := node.Action.Payload
		node.Action.Payload = existingPayload + "|" + payload
	} else {
		node.Action = &module.Action{
			Type:    module.ActionClick,
			Payload: payload,
		}
	}
	for _, child := range node.Children {
		composeClickHandler(child, payload, onClick)
	}
}

func getModuleFromRegistry(name string) module.Module {
	mod, ok := registry.Get(name)
	if !ok {
		return nil
	}
	return mod
}

func InvokeClickHandler(payload string) {
	clickHandlersLock.RLock()
	defer clickHandlersLock.RUnlock()
	if fn, ok := clickHandlers[payload]; ok {
		log.Info("ui: invoking click handler", "payload", payload)
		fn()
	} else {
		log.Warn("ui: no handler found", "payload", payload, "available", len(clickHandlers))
	}
}
