package components

import (
	"context"
	"strings"
	"unicode/utf8"

	flex "ui_toolkit/flex"
)

const (
	KeySymEnter       uint32 = 65293
	KeySymEscape      uint32 = 65307
	KeySymBackSpace   uint32 = 65288
	KeySymArrowUp     uint32 = 65362
	KeySymArrowDown   uint32 = 65364
	KeySymCtrlA       uint32 = 1
	KeySymTab         uint32 = 65289
	KeySymISOLeftTab  uint32 = 65056
	searchDefaultRows        = 6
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
	FilterItems       func(string, []string) []string
}

type SearchTowerItem struct {
	ID    string
	Label string
	Icon  string
	Exec  string
}

type SearchTowerController interface {
	ActiveTabID() string
	SwitchNextTab() string
	SwitchPreviousTab() string
	UIItems(query string) []SearchTowerItem
	UISelect(item SearchTowerItem)
}

type SearchTowerProps struct {
	Controller SearchTowerController
	MaxVisible int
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
	filterText  string
	filtered    []string
}

type SearchTowerComponent struct {
	props       SearchTowerProps
	query       string
	highlighted int
	items       []SearchTowerItem
	focused     bool
}

func NewInputComponent(props map[string]any) *InputComponent {
	return &InputComponent{props: inputPropsFromMap(props)}
}

func NewDropdownComponent(props map[string]any) *DropdownComponent {
	dp := dropdownPropsFromMap(props)
	c := &DropdownComponent{props: dp}
	c.recomputeFiltered()
	return c
}

func NewSearchTowerComponent(props map[string]any) *SearchTowerComponent {
	sp := searchTowerPropsFromMap(props)
	c := &SearchTowerComponent{props: sp}
	c.refreshItems()
	return c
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
	root := &RenderNode{Type: RenderNodeContainer}

	text := c.props.Value
	if c.open && c.props.AllowFilter && c.filterText != "" {
		text = c.filterText
	}
	if text == "" && c.props.AllowFilter {
		text = c.props.FilterPlaceholder
	}
	root.Children = append(root.Children, &RenderNode{Type: RenderNodeText, Text: text})

	if c.open {
		limit := len(c.filtered)
		if c.props.MaxVisible > 0 && limit > c.props.MaxVisible {
			limit = c.props.MaxVisible
		}
		for i := 0; i < limit; i++ {
			prefix := "  "
			if i == c.highlighted {
				prefix = "> "
			}
			root.Children = append(root.Children, &RenderNode{Type: RenderNodeText, Text: prefix + c.filtered[i]})
		}
	}

	return &RenderTree{Root: root}, nil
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
			c.filterText = ""
			c.recomputeFiltered()
			if c.props.OnBlur != nil {
				c.props.OnBlur()
			}
			return true
		case KeySymArrowDown:
			if len(c.filtered) == 0 {
				return true
			}
			if c.highlighted < len(c.filtered)-1 {
				c.highlighted++
			}
			return true
		case KeySymArrowUp:
			if len(c.filtered) == 0 {
				return true
			}
			if c.highlighted > 0 {
				c.highlighted--
			}
			return true
		case KeySymEnter:
			if len(c.filtered) == 0 {
				return true
			}
			selected := c.filtered[c.highlighted]
			c.props.Value = selected
			c.open = false
			c.filterText = ""
			c.recomputeFiltered()
			if c.props.OnChange != nil {
				c.props.OnChange(selected)
			}
			if c.props.OnBlur != nil {
				c.props.OnBlur()
			}
			return true
		case KeySymBackSpace:
			if !c.props.AllowFilter || c.filterText == "" {
				return true
			}
			_, size := utf8.DecodeLastRuneInString(c.filterText)
			c.filterText = c.filterText[:len(c.filterText)-size]
			c.recomputeFiltered()
			return true
		default:
			if !c.props.AllowFilter || ev.KeySym < 32 || ev.KeySym > 126 {
				return false
			}
			c.filterText += string(rune(ev.KeySym))
			c.recomputeFiltered()
			return true
		}
	}

	return false
}

func (c *SearchTowerComponent) Trigger(_ context.Context, _ func()) {}

func (c *SearchTowerComponent) Render(_ context.Context) (*RenderTree, error) {
	root := &RenderNode{Type: RenderNodeContainer}
	tab := ""
	if c.props.Controller != nil {
		tab = c.props.Controller.ActiveTabID()
	}
	root.Children = append(root.Children, &RenderNode{Type: RenderNodeText, Text: "tab:" + tab + " query:" + c.query})

	limit := len(c.items)
	maxVisible := c.props.MaxVisible
	if maxVisible <= 0 {
		maxVisible = searchDefaultRows
	}
	if limit > maxVisible {
		limit = maxVisible
	}

	for i := 0; i < limit; i++ {
		prefix := "  "
		if i == c.highlighted {
			prefix = "> "
		}
		root.Children = append(root.Children, &RenderNode{Type: RenderNodeText, Text: prefix + c.items[i].Label})
	}

	return &RenderTree{Root: root}, nil
}

func (c *SearchTowerComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *SearchTowerComponent) Handle(_ context.Context, ev Event) bool {
	if c.props.Controller == nil {
		return false
	}

	switch ev.Type {
	case EventButtonPress:
		c.focused = true
		c.refreshItems()
		return true
	case EventKeyPress:
		if !c.focused {
			return false
		}
		switch ev.KeySym {
		case KeySymTab:
			c.props.Controller.SwitchNextTab()
			c.highlighted = 0
			c.refreshItems()
			return true
		case KeySymISOLeftTab:
			c.props.Controller.SwitchPreviousTab()
			c.highlighted = 0
			c.refreshItems()
			return true
		case KeySymEscape:
			c.query = ""
			c.highlighted = 0
			c.refreshItems()
			return true
		case KeySymArrowDown:
			if len(c.items) == 0 {
				return true
			}
			if c.highlighted < len(c.items)-1 {
				c.highlighted++
			}
			return true
		case KeySymArrowUp:
			if len(c.items) == 0 {
				return true
			}
			if c.highlighted > 0 {
				c.highlighted--
			}
			return true
		case KeySymEnter:
			if len(c.items) == 0 {
				return true
			}
			c.props.Controller.UISelect(c.items[c.highlighted])
			return true
		case KeySymBackSpace:
			if c.query == "" {
				return true
			}
			_, size := utf8.DecodeLastRuneInString(c.query)
			c.query = c.query[:len(c.query)-size]
			c.highlighted = 0
			c.refreshItems()
			return true
		default:
			if ev.KeySym < 32 || ev.KeySym > 126 {
				return false
			}
			c.query += string(rune(ev.KeySym))
			c.highlighted = 0
			c.refreshItems()
			return true
		}
	}

	return false
}

func (c *DropdownComponent) recomputeFiltered() {
	if !c.props.AllowFilter || c.filterText == "" {
		c.filtered = append([]string(nil), c.props.Items...)
	} else if c.props.FilterItems != nil {
		c.filtered = c.props.FilterItems(c.filterText, c.props.Items)
	} else {
		query := strings.ToLower(strings.TrimSpace(c.filterText))
		if query == "" {
			c.filtered = append([]string(nil), c.props.Items...)
		} else {
			out := make([]string, 0, len(c.props.Items))
			for _, item := range c.props.Items {
				if strings.Contains(strings.ToLower(item), query) {
					out = append(out, item)
				}
			}
			c.filtered = out
		}
	}

	if len(c.filtered) == 0 {
		c.highlighted = 0
		return
	}
	if c.highlighted >= len(c.filtered) {
		c.highlighted = len(c.filtered) - 1
	}
	if c.highlighted < 0 {
		c.highlighted = 0
	}
}

func (c *SearchTowerComponent) refreshItems() {
	if c.props.Controller == nil {
		c.items = nil
		return
	}
	c.items = c.props.Controller.UIItems(c.query)
	if c.highlighted >= len(c.items) {
		c.highlighted = len(c.items) - 1
	}
	if c.highlighted < 0 {
		c.highlighted = 0
	}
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
	if fn, ok := props["filterItems"].(func(string, []string) []string); ok {
		dp.FilterItems = fn
	}
	if items, ok := props["items"].([]string); ok {
		dp.Items = append([]string(nil), items...)
	}
	return dp
}

func searchTowerPropsFromMap(props map[string]any) SearchTowerProps {
	if props == nil {
		return SearchTowerProps{MaxVisible: searchDefaultRows}
	}

	sp := SearchTowerProps{MaxVisible: searchDefaultRows}
	if v, ok := props["maxVisible"].(int); ok && v > 0 {
		sp.MaxVisible = v
	}
	if controller, ok := props["controller"].(SearchTowerController); ok {
		sp.Controller = controller
	}
	return sp
}
