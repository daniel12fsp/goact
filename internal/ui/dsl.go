package ui

type Element struct {
	Type     string
	Props    map[string]any
	Children []Element
	Text     string
}

const (
	propComponentKind   = "componentKind"
	componentWorkspace  = "workspace"
	componentCPU        = "cpu"
	componentRAM        = "ram"
	componentDisk       = "disk"
	componentBattery    = "battery"
	componentVolume     = "volume"
	componentMicrophone = "microphone"
	componentDatetime   = "datetime"
	componentTraybar    = "traybar"
	componentSpace      = "space"
)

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
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "workspace"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentWorkspace
	}
	return Element{Type: "module", Props: props}
}

func CPU(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "cpu"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentCPU
	}
	return Element{Type: "module", Props: props}
}

func RAM(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "ram"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentRAM
	}
	return Element{Type: "module", Props: props}
}

func Disk(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "disk"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentDisk
	}
	return Element{Type: "module", Props: props}
}

func Battery(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "battery"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentBattery
	}
	return Element{Type: "module", Props: props}
}

func Volume(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "volume"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentVolume
	}
	return Element{Type: "module", Props: props}
}

func Microphone(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "microphone"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentMicrophone
	}
	return Element{Type: "module", Props: props}
}

func Datetime(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "datetime"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentDatetime
	}
	return Element{Type: "module", Props: props}
}

func Traybar(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "traybar"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentTraybar
	}
	return Element{Type: "module", Props: props}
}

func Space(props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	if _, ok := props["name"]; !ok {
		props["name"] = "space"
	}
	if _, ok := props[propComponentKind]; !ok {
		props[propComponentKind] = componentSpace
	}
	return Element{Type: "module", Props: props}
}

func El(typ string, props map[string]any, children ...Element) Element {
	if props == nil {
		props = make(map[string]any)
	}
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
