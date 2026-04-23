package components

import (
	"context"
	"unicode/utf8"

	flex "ui_toolkit/flex"
)

const (
	KeySymEnter     uint32 = 65293
	KeySymEscape    uint32 = 65307
	KeySymBackSpace uint32 = 65288
	KeySymArrowUp   uint32 = 65362
	KeySymArrowDown uint32 = 65364
	KeySymCtrlA     uint32 = 1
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

type DropdownProps struct {
	Value             string
	OnChange          func(string)
	OnFocus           func()
	OnBlur            func()
	AllowFilter       bool
	FilterPlaceholder string
	MaxVisible        int
	Disabled          bool
	Children          func(context.Context, any) Component
	Items             []string
}

type InputComponent struct {
	props        InputProps
	focused      bool
	hovered      bool
	selectionAll bool
}

type DropdownComponent struct {
	props       DropdownProps
	open        bool
	highlighted int
}

type SearchTowerComponent struct {
	props map[string]any
}

func NewInputComponent(props map[string]any) *InputComponent {
	return &InputComponent{props: inputPropsFromMap(props)}
}

func NewDropdownComponent(props map[string]any) *DropdownComponent {
	dp := dropdownPropsFromMap(props)
	return &DropdownComponent{props: dp}
}

func NewSearchTowerComponent(props map[string]any) *SearchTowerComponent {
	if props == nil {
		props = map[string]any{}
	}
	return &SearchTowerComponent{props: props}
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

func (c *DropdownComponent) Trigger(_ context.Context, _ func()) {}

func (c *DropdownComponent) Render(_ context.Context) (*RenderTree, error) {
	text := c.props.Value
	if text == "" && c.props.AllowFilter {
		text = c.props.FilterPlaceholder
	}
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: text}}, nil
}

func (c *DropdownComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *DropdownComponent) Handle(_ context.Context, ev Event) bool {
	if c.props.Disabled {
		return false
	}

	switch ev.Type {
	case EventButtonPress:
		c.open = !c.open
		if c.open {
			if c.props.OnFocus != nil {
				c.props.OnFocus()
			}
		} else if c.props.OnBlur != nil {
			c.props.OnBlur()
		}
		return true
	case EventKeyPress:
		if !c.open {
			if ev.KeySym == KeySymEnter {
				c.open = true
				if c.props.OnFocus != nil {
					c.props.OnFocus()
				}
				return true
			}
			return false
		}

		switch ev.KeySym {
		case KeySymEscape:
			c.open = false
			if c.props.OnBlur != nil {
				c.props.OnBlur()
			}
			return true
		case KeySymArrowDown:
			if len(c.props.Items) == 0 {
				return true
			}
			if c.highlighted < len(c.props.Items)-1 {
				c.highlighted++
			}
			return true
		case KeySymArrowUp:
			if len(c.props.Items) == 0 {
				return true
			}
			if c.highlighted > 0 {
				c.highlighted--
			}
			return true
		case KeySymEnter:
			if len(c.props.Items) == 0 {
				return true
			}
			selected := c.props.Items[c.highlighted]
			c.props.Value = selected
			c.open = false
			if c.props.OnChange != nil {
				c.props.OnChange(selected)
			}
			if c.props.OnBlur != nil {
				c.props.OnBlur()
			}
			return true
		}
	}

	return false
}

func (c *SearchTowerComponent) Trigger(_ context.Context, _ func()) {}

func (c *SearchTowerComponent) Render(_ context.Context) (*RenderTree, error) {
	return &RenderTree{Root: &RenderNode{Type: RenderNodeContainer}}, nil
}

func (c *SearchTowerComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *SearchTowerComponent) Handle(_ context.Context, _ Event) bool { return false }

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

func dropdownPropsFromMap(props map[string]any) DropdownProps {
	if props == nil {
		return DropdownProps{}
	}

	dp := DropdownProps{}
	if v, ok := props["value"].(string); ok {
		dp.Value = v
	}
	if v, ok := props["allowFilter"].(bool); ok {
		dp.AllowFilter = v
	}
	if v, ok := props["filterPlaceholder"].(string); ok {
		dp.FilterPlaceholder = v
	}
	if v, ok := props["maxVisible"].(int); ok {
		dp.MaxVisible = v
	}
	if v, ok := props["disabled"].(bool); ok {
		dp.Disabled = v
	}
	if fn, ok := props["onChange"].(func(string)); ok {
		dp.OnChange = fn
	}
	if fn, ok := props["onFocus"].(func()); ok {
		dp.OnFocus = fn
	}
	if fn, ok := props["onBlur"].(func()); ok {
		dp.OnBlur = fn
	}
	if fn, ok := props["children"].(func(context.Context, any) Component); ok {
		dp.Children = fn
	}
	if items, ok := props["items"].([]string); ok {
		dp.Items = append([]string(nil), items...)
	}
	return dp
}
