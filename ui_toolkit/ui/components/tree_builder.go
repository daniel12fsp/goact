package components

import (
	"fmt"
)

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

// TODO do i need this
func ElementToComponent(el ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) Component {
	switch el.Type {
	case "window", "flex":
		return NewContainerComponent(el.Type, el.Props)
	case "text":
		return NewTextComponent(el.Text)
	case "button":
		return NewButtonComponent(el.Text, el.Props)
	case "input":
		return NewInputComponent(el.Props)
	case "dropdown":
		return NewDropdownComponent(el.Props)
	case "searchtower":
		return NewSearchTowerComponent(el.Props)
	case "scrollable", "tab":
		return NewContainerComponent(el.Type, el.Props)
	case "module":
		var runtimeModule RuntimeComponent
		if moduleInstance, ok := el.Props["moduleInstance"]; ok {
			runtimeModule, _ = moduleInstance.(RuntimeComponent)
		}
		return NewModuleComponent(el.Props, moduleOutputs, getModule, runtimeModule, el.Text)
	default:
		return nil
	}
}
