package components

import (
	"fmt"
)

type ComponentRegistrar interface {
	Register(id string, comp StateComponent)
}

type ElementSpec struct {
	Type     string
	Props    map[string]any
	Children []ElementSpec
	Text     string
}

func BuildComponentTree(el ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) *Node {
	return buildComponentTree(el, "ui.root", moduleOutputs, getModule, nil)
}

func BuildComponentTreeWithRegistrar(el ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, registrar ComponentRegistrar) *Node {
	return buildComponentTree(el, "ui.root", moduleOutputs, getModule, registrar)
}

func buildComponentTree(el ElementSpec, id string, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, registrar ComponentRegistrar) *Node {
	comp := ElementToComponent(el, moduleOutputs, getModule)
	node := NewNode(id, el.Type, comp)

	if registrar != nil && comp != nil {
		if stateComp, ok := comp.(StateComponent); ok {
			if stateID := stateComp.ID(); stateID != "" {
				registrar.Register(stateID, stateComp)
			}
		}
	}

	for i, child := range el.Children {
		childID := fmt.Sprintf("%s.%d", id, i)
		node.AddChild(buildComponentTree(child, childID, moduleOutputs, getModule, registrar))
	}
	return node
}

func RegisterComponentsFromTree(node *Node, registrar ComponentRegistrar) {
	if node == nil || registrar == nil {
		return
	}
	if node.Component != nil {
		if stateComp, ok := node.Component.(StateComponent); ok {
			if id := stateComp.ID(); id != "" {
				registrar.Register(id, stateComp)
			}
		}
	}
	for _, child := range node.Children {
		RegisterComponentsFromTree(child, registrar)
	}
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
