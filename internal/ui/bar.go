package ui

import (
	"context"
	"fmt"
	"sync"
	"time"

	"my_bar/internal/bar_components"
	"my_bar/internal/log"
	uicomponent "my_bar/internal/ui/components"
)

var (
	clickHandlers     = make(map[string]func())
	clickHandlersLock sync.RWMutex
	moduleProvider    func(string) module.Module
)

func SetModuleProvider(provider func(string) module.Module) {
	moduleProvider = provider
}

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
	rootNode := buildComponentTree(root, "ui.root", moduleOutputs)

	if rootNode == nil {
		return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}
	}

	updatedTrees := make(chan *module.RenderTree, 1)
	app.OnUpdate = func() {
		tree := renderComponentTree(app.Context(), rootNode)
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

	if tree := renderComponentTree(ctx, rootNode); tree != nil {
		return tree
	}

	return &module.RenderTree{Root: &module.Node{Type: module.NodeContainer}}
}

func buildComponentTree(el Element, id string, moduleOutputs map[string]*module.RenderTree) *uicomponent.Node {
	node := uicomponent.NewNode(id, el.Type, componentForElement(el, moduleOutputs))
	for i, child := range el.Children {
		childID := fmt.Sprintf("%s.%d", id, i)
		node.AddChild(buildComponentTree(child, childID, moduleOutputs))
	}
	return node
}

func componentForElement(el Element, moduleOutputs map[string]*module.RenderTree) uicomponent.Component {
	switch el.Type {
	case "text":
		return uicomponent.NewTextComponent(el.Text)
	case "button":
		return uicomponent.NewButtonComponent(el.Text, el.Props, registerClickHandler)
	case "module":
		kind, ok := el.Props[propComponentKind].(string)
		if !ok || kind == "" {
			panic("ui: module element missing componentKind")
		}
		return moduleComponentByKind(kind, el.Props, moduleOutputs, moduleProvider, el.Text)
	default:
		return nil
	}
}

func moduleComponentByKind(kind string, props map[string]any, moduleOutputs map[string]*module.RenderTree, getModule func(string) module.Module, text string) uicomponent.Component {
	switch kind {
	case componentWorkspace:
		return uicomponent.NewWorkspaceComponent(props, moduleOutputs, getModule, text)
	case componentCPU:
		return uicomponent.NewCPUComponent(props, moduleOutputs, getModule, text)
	case componentRAM:
		return uicomponent.NewRAMComponent(props, moduleOutputs, getModule, text)
	case componentDisk:
		return uicomponent.NewDiskComponent(props, moduleOutputs, getModule, text)
	case componentBattery:
		return uicomponent.NewBatteryComponent(props, moduleOutputs, getModule, text)
	case componentVolume:
		return uicomponent.NewVolumeComponent(props, moduleOutputs, getModule, text)
	case componentMicrophone:
		return uicomponent.NewMicrophoneComponent(props, moduleOutputs, getModule, text)
	case componentDatetime:
		return uicomponent.NewDatetimeComponent(props, moduleOutputs, getModule, text)
	case componentTraybar:
		return uicomponent.NewTraybarComponent(props, moduleOutputs, getModule, text)
	case componentSpace:
		return uicomponent.NewSpaceComponent(props, moduleOutputs, getModule, text)
	default:
		panic("ui: unknown componentKind: " + kind)
	}
}

func renderComponentTree(ctx context.Context, root *uicomponent.Node) *module.RenderTree {
	n := renderComponentNode(ctx, root)
	if n == nil {
		n = &module.Node{Type: module.NodeContainer}
	}
	return &module.RenderTree{Root: n}
}

func renderComponentNode(ctx context.Context, node *uicomponent.Node) *module.Node {
	if node == nil {
		return nil
	}
	if node.Component != nil {
		tree, err := node.Component.Render(ctx)
		if err != nil {
			return &module.Node{Type: module.NodeText, Text: "component render error"}
		}
		if tree != nil && tree.Root != nil {
			return tree.Root
		}
	}
	root := &module.Node{Type: module.NodeContainer}
	for _, child := range node.Children {
		if childNode := renderComponentNode(ctx, child); childNode != nil {
			root.Children = append(root.Children, childNode)
		}
	}
	return root
}

func registerClickHandler(payload string, fn func()) {
	clickHandlersLock.Lock()
	defer clickHandlersLock.Unlock()
	clickHandlers[payload] = fn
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
		payload := ""
		interactive := false
		if onClickProp != nil {
			handlerKey := el.Text
			if fn, ok := onClickProp.(func()); ok {
				clickHandlersLock.Lock()
				clickHandlers[handlerKey] = fn
				clickHandlersLock.Unlock()
			}
			payload = handlerKey
			interactive = true
		}
		return &module.RenderTree{
			Root: &module.Node{
				Type:         module.NodeText,
				Text:         el.Text,
				EventPayload: payload,
				Interactive:  interactive,
			},
		}
	case "module":
		name, _ := el.Props["name"].(string)
		var tree *module.RenderTree
		if t, ok := moduleOutputs[name]; ok && t != nil {
			tree = composeModuleWithStaticElement(ctx, t, name, el)
		} else {
			var mod module.Module
			if moduleProvider != nil {
				mod = moduleProvider(name)
			}
			if mod == nil {
				tree = &module.RenderTree{
					Root: &module.Node{
						Type: module.NodeText,
						Text: name,
					},
				}
			} else {
				var err error
				tree, err = mod.Render(ctx)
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
	if node.EventPayload != "" {
		node.EventPayload = node.EventPayload + "|" + payload
		node.Interactive = true
	} else {
		node.EventPayload = payload
		node.Interactive = true
	}
	for _, child := range node.Children {
		composeClickHandler(child, payload, onClick)
	}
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
