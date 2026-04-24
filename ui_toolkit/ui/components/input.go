package components

import (
	"context"
	"unicode/utf8"

	flex "ui_toolkit/flex"
)

type InputProps struct {
	Value       string
	Placeholder string
	OnChange    func(string)
	OnFocus     func()
	OnBlur      func()
	OnHover     func(bool)
	OnSubmit    func(string)
	Disabled    bool
	Error       string
}

type InputComponent struct {
	props        InputProps
	focused      bool
	hovered      bool
	selectionAll bool
}

func NewInputComponent(props map[string]any) *InputComponent {
	return &InputComponent{props: inputPropsFromMap(props)}
}

func (c *InputComponent) Trigger(_ context.Context, _ func()) {}

func (c *InputComponent) Render(_ context.Context) (*RenderTree, error) {
	text := c.props.Value
	if text == "" {
		text = c.props.Placeholder
	}
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: text}}, nil
}

func (c *InputComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *InputComponent) Handle(_ context.Context, ev Event) bool {
	if c.props.Disabled {
		return false
	}

	switch ev.Type {
	case EventButtonPress:
		if !c.focused {
			c.focused = true
			if c.props.OnFocus != nil {
				c.props.OnFocus()
			}
		}
		return true
	case EventMotion:
		if !c.hovered {
			c.hovered = true
			if c.props.OnHover != nil {
				c.props.OnHover(true)
			}
		}
		return true
	case EventKeyPress:
		if !c.focused {
			return false
		}
		switch ev.KeySym {
		case KeySymEnter:
			if c.props.OnSubmit != nil {
				c.props.OnSubmit(c.props.Value)
			}
			return true
		case KeySymEscape:
			c.focused = false
			if c.props.OnBlur != nil {
				c.props.OnBlur()
			}
			return true
		case KeySymBackSpace:
			if c.props.Value == "" {
				return true
			}
			_, size := utf8.DecodeLastRuneInString(c.props.Value)
			c.props.Value = c.props.Value[:len(c.props.Value)-size]
			if c.props.OnChange != nil {
				c.props.OnChange(c.props.Value)
			}
			return true
		case KeySymCtrlA:
			c.selectionAll = true
			return true
		default:
			if ev.KeySym < 32 || ev.KeySym > 126 {
				return false
			}
			ch := string(rune(ev.KeySym))
			if c.selectionAll {
				c.props.Value = ch
				c.selectionAll = false
			} else {
				c.props.Value += ch
			}
			if c.props.OnChange != nil {
				c.props.OnChange(c.props.Value)
			}
			return true
		}
	}

	return false
}

func inputPropsFromMap(props map[string]any) InputProps {
	if props == nil {
		return InputProps{}
	}

	ip := InputProps{}
	if v, ok := props["value"].(string); ok {
		ip.Value = v
	}
	if v, ok := props["placeholder"].(string); ok {
		ip.Placeholder = v
	}
	if v, ok := props["error"].(string); ok {
		ip.Error = v
	}
	if v, ok := props["disabled"].(bool); ok {
		ip.Disabled = v
	}
	if fn, ok := props["onChange"].(func(string)); ok {
		ip.OnChange = fn
	}
	if fn, ok := props["onFocus"].(func()); ok {
		ip.OnFocus = fn
	}
	if fn, ok := props["onBlur"].(func()); ok {
		ip.OnBlur = fn
	}
	if fn, ok := props["onHover"].(func(bool)); ok {
		ip.OnHover = fn
	}
	if fn, ok := props["onSubmit"].(func(string)); ok {
		ip.OnSubmit = fn
	}
	return ip
}
