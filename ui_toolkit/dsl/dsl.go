package dsl

import (
	"sync"

	"ui_toolkit/ui/components"
)

type Element struct {
	Type     string
	Props    map[string]any
	Children []Element
	Text     string
}

const (
	PropComponentKind = "componentKind"
)

var componentInstances sync.Map

func Component(def components.ComponentDef, props map[string]any) Element {
	name := def.ComponentName()
	props = Named(name, props)
	inst, _ := componentInstances.LoadOrStore(name, def.NewComponent())
	props["_instance"] = inst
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
