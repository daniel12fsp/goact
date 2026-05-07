package components

import (
	"context"
	"fmt"
)

// ElementSpec describes a UI element with its type, properties, children, and text.
type ElementSpec struct {
	Type     string
	Props    map[string]any
	Children []ElementSpec
	Text     string
}

// BuildComponentTree constructs a component tree from an element spec.
func BuildComponentTree(el ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) *Node {
	return buildComponentTree(el, "ui.root", moduleOutputs, getModule, nil)
}

// BuildComponentTreeWithRegistrar constructs a tree and registers state components.
func BuildComponentTreeWithRegistrar(el ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, registrar ComponentRegistrar) *Node {
	return buildComponentTree(el, "ui.root", moduleOutputs, getModule, registrar)
}

func buildComponentTree(el ElementSpec, id string, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent, registrar ComponentRegistrar) *Node {
	comp := ElementToComponent(el, moduleOutputs, getModule)
	node := NewNode(id, el.Type, comp)

	if registrar != nil && comp != nil {
		if stateComp, ok := toStateComponent(comp); ok {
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

// RegisterComponentsFromTree walks the tree and registers state-enabled components.
func RegisterComponentsFromTree(node *Node, registrar ComponentRegistrar) {
	if node == nil || registrar == nil {
		return
	}
	if node.Component != nil {
		if stateComp, ok := toStateComponent(node.Component); ok {
			if id := stateComp.ID(); id != "" {
				registrar.Register(id, stateComp)
			}
		}
	}
	for _, child := range node.Children {
		RegisterComponentsFromTree(child, registrar)
	}
}

type componentStateAccessor interface {
	ID() string
	GetState() ComponentState
	SetState(context.Context, ComponentStatePatch) error
}

type componentFocusedKeyAccessor interface {
	componentStateAccessor
	HandleFocusedKey(keySym uint32) bool
}

type componentStateAdapter struct {
	componentStateAccessor
}

type focusedKeyStateAdapter struct {
	componentFocusedKeyAccessor
}

func (a *componentStateAdapter) Render(context.Context) (*RenderTree, error) { return nil, nil }
func (a *componentStateAdapter) Start(context.Context, ModuleHost) error     { return nil }
func (a *componentStateAdapter) Stop() error                                 { return nil }
func (a *componentStateAdapter) HandleEvent(context.Context, UIEvent) bool   { return false }

func (a *focusedKeyStateAdapter) Render(context.Context) (*RenderTree, error) { return nil, nil }
func (a *focusedKeyStateAdapter) Start(context.Context, ModuleHost) error     { return nil }
func (a *focusedKeyStateAdapter) Stop() error                                 { return nil }
func (a *focusedKeyStateAdapter) HandleEvent(context.Context, UIEvent) bool   { return false }

func toStateComponent(comp Component) (StateComponent, bool) {
	if comp == nil {
		return nil, false
	}
	if stateComp, ok := comp.(StateComponent); ok {
		return stateComp, true
	}
	if focused, ok := comp.(componentFocusedKeyAccessor); ok {
		return &focusedKeyStateAdapter{componentFocusedKeyAccessor: focused}, true
	}
	if accessor, ok := comp.(componentStateAccessor); ok {
		return &componentStateAdapter{componentStateAccessor: accessor}, true
	}
	return nil, false
}

// ElementToComponent maps an element spec to a concrete Component instance.
func ElementToComponent(el ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) Component {
	switch el.Type {
	case "window", "flex", "scrollable", "tab":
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
	case "module":
		return elementModuleComponent(el, moduleOutputs, getModule)
	default:
		return nil
	}
}

// elementModuleComponent resolves and creates a module component from an element spec.
func elementModuleComponent(el ElementSpec, moduleOutputs map[string]*RenderTree, getModule func(string) RuntimeComponent) Component {
	var runtimeModule RuntimeComponent
	if inst, ok := el.Props["_instance"].(RuntimeComponent); ok {
		runtimeModule = inst
	} else if inst, ok := el.Props["moduleInstance"].(RuntimeComponent); ok {
		runtimeModule = inst
	}
	return NewModuleComponent(el.Props, moduleOutputs, getModule, runtimeModule, el.Text)
}
