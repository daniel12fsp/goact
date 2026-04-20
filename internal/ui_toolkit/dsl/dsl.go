package dsl

import (
	"my_bar/internal/ui_toolkit/ui/components"
)

type Element struct {
	Type        string
	Props       map[string]any
	Children    []Element
	Text        string
	Constructor any
}

const (
	PropComponentKind   = "componentKind"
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

func Workspace(props map[string]any) Element {
	return Element{Type: "module", Props: Named("workspace", props), Constructor: components.NewWorkspaceComponent}
}

func CPU(props map[string]any) Element {
	return Element{Type: "module", Props: Named("cpu", props), Constructor: components.NewCPUComponent}
}

func RAM(props map[string]any) Element {
	return Element{Type: "module", Props: Named("ram", props), Constructor: components.NewRAMComponent}
}

func Disk(props map[string]any) Element {
	return Element{Type: "module", Props: Named("disk", props), Constructor: components.NewDiskComponent}
}

func Battery(props map[string]any) Element {
	return Element{Type: "module", Props: Named("battery", props), Constructor: components.NewBatteryComponent}
}

func Volume(props map[string]any) Element {
	return Element{Type: "module", Props: Named("volume", props), Constructor: components.NewVolumeComponent}
}

func Microphone(props map[string]any) Element {
	return Element{Type: "module", Props: Named("microphone", props), Constructor: components.NewMicrophoneComponent}
}

func Datetime(props map[string]any) Element {
	return Element{Type: "module", Props: Named("datetime", props), Constructor: components.NewDatetimeComponent}
}

func Traybar(props map[string]any) Element {
	return Element{Type: "module", Props: Named("traybar", props), Constructor: components.NewTraybarComponent}
}

func Space(props map[string]any) Element {
	return Element{Type: "module", Props: Named("space", props), Constructor: components.NewSpaceComponent}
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
