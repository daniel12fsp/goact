package dsl

import (
	"sync"

	"toolkit/ui/components"
)

type Element struct {
	Type     string
	Props    map[string]any
	Children []Element
	Text     string
}

const (
	PropComponentKind  = "componentKind"
	PropModuleInstance = "_instance"
)

var componentInstances sync.Map

func Component(def components.ComponentDef, props map[string]any) Element {
	name := def.ComponentName()
	props = Named(name, props)
	inst, _ := componentInstances.LoadOrStore(name, def.NewComponent())
	props[PropModuleInstance] = inst
	return Element{Type: "module", Props: props}
}

// TODO here can be more simple, Do i need to pass type, maybe it's something that can be dynamic link to specific implementation
func Window(props map[string]any, children ...Element) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "window", Props: props, Children: children}
}

func Flex(props map[string]any, children ...Element) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "flex", Props: props, Children: children}
}

func Button(text string, props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "button", Props: props, Text: text}
}

func Text(content string) Element {
	return Element{Type: "text", Text: content}
}

func Named(name string, props map[string]any) map[string]any {
	if props == nil {
		props = make(map[string]any)
	}
	props["name"] = name
	return props
}

func Module(name string, props map[string]any, module components.RuntimeComponent) Element {
	props = Named(name, props)
	if module != nil {
		props[PropModuleInstance] = module
	}
	return Element{Type: "module", Props: props}
}

func Input(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "input", Props: props}
}

func Dropdown(props map[string]any, items []Element) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "dropdown", Props: props, Children: items}
}

func SearchTower(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "searchtower", Props: props}
}

func Scrollable(props map[string]any, children ...Element) Element {
	if props == nil {
		props = make(map[string]any)
	}
	return Element{Type: "scrollable", Props: props, Children: children}
}

func Tab(name string, props map[string]any) Element {
	props = Named(name, props)
	return Element{Type: "tab", Props: props}
}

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

func (e Element) GetProp(key string) any {
	if e.Props == nil {
		return nil
	}
	return e.Props[key]
}

func (e Element) HasProp(key string) bool {
	if e.Props == nil {
		return false
	}
	_, ok := e.Props[key]
	return ok
}
