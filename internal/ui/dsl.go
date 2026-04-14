package ui

type Element struct {
	Type     string
	Props    map[string]any
	Children []Element
	Text     string
}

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

func Module(name string, props map[string]any) Element {
	if props == nil {
		props = make(map[string]any)
	}
	props["name"] = name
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
