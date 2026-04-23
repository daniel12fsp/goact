package dsl

import (
	"ui_toolkit/ui/components"
)

type Element struct {
	Type     string
	Props    map[string]any
	Children []Element
	Text     string
}

const (
	PropComponentKind   = "componentKind"
	PropModuleInstance  = "moduleInstance"
	ComponentWorkspace  = "workspace"
	ComponentCPU        = "cpu"
	ComponentRAM        = "ram"
	ComponentDisk       = "disk"
	ComponentBattery    = "battery"
	ComponentVolume     = "volume"
	ComponentMicrophone = "microphone"
	ComponentDatetime   = "datetime"
	ComponentTraybar    = "traybar"
	componentSpace      = "space"
)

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
	props[PropModuleInstance] = module
	return Element{Type: "module", Props: props}
}

func Workspace(props map[string]any, module components.RuntimeComponent) Element {
	return Module("workspace", props, module)
}

func CPU(props map[string]any, module components.RuntimeComponent) Element {
	return Module("cpu", props, module)
}

func RAM(props map[string]any, module components.RuntimeComponent) Element {
	return Module("ram", props, module)
}

func Disk(props map[string]any, module components.RuntimeComponent) Element {
	return Module("disk", props, module)
}

func Battery(props map[string]any, module components.RuntimeComponent) Element {
	return Module("battery", props, module)
}

func Volume(props map[string]any, module components.RuntimeComponent) Element {
	return Module("volume", props, module)
}

func Microphone(props map[string]any, module components.RuntimeComponent) Element {
	return Module("microphone", props, module)
}

func Datetime(props map[string]any, module components.RuntimeComponent) Element {
	return Module("datetime", props, module)
}

func Traybar(props map[string]any, module components.RuntimeComponent) Element {
	return Module("traybar", props, module)
}

func Space(props map[string]any, module components.RuntimeComponent) Element {
	return Module("space", props, module)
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
