package components

import (
	"fmt"
	"reflect"
)

type ElementSpec struct {
	Type        string
	Props       map[string]any
	Children    []ElementSpec
	Text        string
	Constructor any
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
		return NewContainerComponent()
	case "text":
		return NewTextComponent(el.Text)
	case "button":
		return NewButtonComponent(el.Text, el.Props)
	case "module":
		if el.Constructor == nil {
			panic("ui: module element missing constructor")
		}
		moduleValue := reflect.Zero(reflect.TypeOf((*RuntimeComponent)(nil)).Elem())
		if moduleInstance, ok := el.Props["moduleInstance"]; ok && moduleInstance != nil {
			moduleValue = reflect.ValueOf(moduleInstance)
		}
		result := reflect.ValueOf(el.Constructor).Call([]reflect.Value{
			reflect.ValueOf(el.Props),
			reflect.ValueOf(moduleOutputs),
			reflect.ValueOf(getModule),
			moduleValue,
			reflect.ValueOf(el.Text),
		})[0].Interface()
		return result.(Component)
	default:
		return nil
	}
}
