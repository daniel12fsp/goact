package components

import "fmt"

const componentKindProp = "componentKind"

type ElementSpec struct {
	Type     string
	Props    map[string]any
	Children []ElementSpec
	Text     string
}

func BuildComponentTree(el ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) *Node {
	return buildComponentTree(el, "ui.root", moduleOutputs, getModule)
}

func buildComponentTree(el ElementSpec, id string, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) *Node {
	node := NewNode(id, el.Type, ElementToComponent(el, moduleOutputs, getModule))
	for i, child := range el.Children {
		childID := fmt.Sprintf("%s.%d", id, i)
		node.AddChild(buildComponentTree(child, childID, moduleOutputs, getModule))
	}
	return node
}

func ElementToComponent(el ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) Component {
	switch el.Type {
	case "window", "flex":
		return NewContainerComponent()
	case "text":
		return NewTextComponent(el.Text)
	case "button":
		return NewButtonComponent(el.Text, el.Props)
	case "module":
		kind, ok := el.Props[componentKindProp].(string)
		if !ok || kind == "" {
			panic("ui: module element missing componentKind")
		}
		return GetModuleComponent(kind, el.Props, moduleOutputs, getModule, el.Text)
	default:
		return nil
	}
}
