// Package dsl provides a domain-specific language for defining UI element trees.
package dsl

import (
	"sync"

	"toolkit/ui/components"
)

// KeySym constants for use with KeyEvent.KeySym in onKeyPress handlers.
const (
	KeySymEscape KeySym = 65307
	KeySymEnter  KeySym = 65293
	KeySymTab    KeySym = 65289
)

// KeySym is the uint32 type for keyboard symbols.
type KeySym = uint32

// KeyEvent describes a keyboard event dispatched to an onKeyPress handler.
// Handlers can call StopPropagation to prevent the event from bubbling to parent elements.
type KeyEvent struct {
	KeySym   uint32
	stopProp bool
}

// StopPropagation prevents the event from bubbling to parent elements.
func (e *KeyEvent) StopPropagation() {
	e.stopProp = true
}

// PropagationStopped reports whether StopPropagation was called.
func (e *KeyEvent) PropagationStopped() bool {
	return e.stopProp
}

// Element is a node in the DSL element tree, representing a UI component like a window, flex container, or module.
type Element struct {
	Type     string
	Props    map[string]any
	Children []Element
	Text     string
}

const (
	// PropComponentKind identifies the component kind for a DSL element.
	PropComponentKind = "componentKind"
	// PropModuleInstance holds the component instance reference.
	PropModuleInstance = "_instance"
)

var componentInstances sync.Map

// Component creates a module Element backed by a ComponentDef singleton.
func Component(def components.ComponentDef, props map[string]any) Element {
	name := def.ComponentName()
	props = Named(name, props)
	inst, _ := componentInstances.LoadOrStore(name, def.NewComponent())
	props[PropModuleInstance] = inst
	return Element{Type: "module", Props: props}
}

// Window creates a window Element that serves as the root of a UI tree.
func Window(props map[string]any, children ...Element) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "window", Props: props, Children: children}
}

// Flex creates a flex container Element with the given children.
func Flex(props map[string]any, children ...Element) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "flex", Props: props, Children: children}
}

// Button creates a clickable button Element with the given text.
func Button(text string, props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "button", Props: props, Text: text}
}

// Text creates a plain text Element.
func Text(content string) Element {
	return Element{Type: "text", Text: content}
}

// Named assigns a name to the props map and returns it.
func Named(name string, props map[string]any) map[string]any {
	if props == nil {
		props = make(map[string]any)
	}
	props["name"] = name
	return props
}

// Module creates a module Element with the given name and runtime component.
func Module(name string, props map[string]any, module components.RuntimeComponent) Element {
	props = Named(name, props)
	if module != nil {
		props[PropModuleInstance] = module
	}
	return Element{Type: "module", Props: props}
}

// Input creates a text input Element.
func Input(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "input", Props: props}
}

// Dropdown creates a dropdown selection Element with the given items.
func Dropdown(props map[string]any, items []Element) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "dropdown", Props: props, Children: items}
}

// SearchTower creates a search tower Element.
func SearchTower(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "searchtower", Props: props}
}

// Scrollable creates a scrollable container Element.
func Scrollable(props map[string]any, children ...Element) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "scrollable", Props: props, Children: children}
}

// Tab creates a tab Element with the given name.
func Tab(name string, props map[string]any) Element {
	props = Named(name, props)
	return Element{Type: "tab", Props: props}
}

// El creates a generic Element with the given type string.
func El(typ string, props map[string]any, children ...Element) Element {
	return Element{Type: typ, Props: props, Children: children}
}

// Workspace creates a module Element with name "workspace".
// When def is non-nil the ComponentDef singleton instance is stored in Props[PropModuleInstance].
func Workspace(props map[string]any, def components.ComponentDef) Element {
	props = Named("workspace", props)
	if def != nil {
		inst, _ := componentInstances.LoadOrStore("workspace", def.NewComponent())
		props[PropModuleInstance] = inst
	}
	return Element{Type: "module", Props: props}
}

// Datetime creates a module Element with name "datetime".
// When def is non-nil the ComponentDef singleton instance is stored in Props[PropModuleInstance].
func Datetime(props map[string]any, def components.ComponentDef) Element {
	props = Named("datetime", props)
	if def != nil {
		inst, _ := componentInstances.LoadOrStore("datetime", def.NewComponent())
		props[PropModuleInstance] = inst
	}
	return Element{Type: "module", Props: props}
}

// GetProp returns the value for the given key from the element's props, or nil.
func (e Element) GetProp(key string) any {
	if e.Props == nil {
		return nil
	}
	return e.Props[key]
}

// HasProp reports whether the element has a non-nil value for the given props key.
func (e Element) HasProp(key string) bool {
	if e.Props == nil {
		return false
	}
	_, ok := e.Props[key]
	return ok
}
