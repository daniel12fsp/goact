package components

import (
	"context"
	"strings"
	"unicode/utf8"

	flex "ui_toolkit/flex"
)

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

type DropdownComponent struct {
	id           string
	props        DropdownProps
	open         bool
	highlighted  int
	scrollOffset int
	filterText   string
	filtered     []string
	suppressEmit bool
}

func NewDropdownComponent(props map[string]any) *DropdownComponent {
	dp := dropdownPropsFromMap(props)
	id := ""
	if n, ok := props["name"].(string); ok {
		id = n
	}
	c := &DropdownComponent{id: id, props: dp}
	c.recomputeFiltered()
	return c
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
		start := c.scrollOffset
		if start < 0 {
			start = 0
		}
		if start > len(c.filtered) {
			start = len(c.filtered)
		}
		end := len(c.filtered)
		if c.props.MaxVisible > 0 && start+c.props.MaxVisible < end {
			end = start + c.props.MaxVisible
		}
		for i := start; i < end; i++ {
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
		c.emitStateChange()
		return true
	case EventKeyPress:
		if !c.open {
			if ev.KeySym == KeySymEnter {
				c.open = true
				if c.props.OnFocus != nil {
					c.props.OnFocus()
				}
				c.emitStateChange()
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
			c.emitStateChange()
			return true
		case KeySymArrowDown:
			if len(c.filtered) == 0 {
				return true
			}
			if c.highlighted < len(c.filtered)-1 {
				c.highlighted++
			}
			c.ensureHighlightVisible()
			c.emitStateChange()
			return true
		case KeySymArrowUp:
			if len(c.filtered) == 0 {
				return true
			}
			if c.highlighted > 0 {
				c.highlighted--
			}
			c.ensureHighlightVisible()
			c.emitStateChange()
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
			c.emitStateChange()
			return true
		case KeySymBackSpace:
			if !c.props.AllowFilter || c.filterText == "" {
				return true
			}
			_, size := utf8.DecodeLastRuneInString(c.filterText)
			c.filterText = c.filterText[:len(c.filterText)-size]
			c.recomputeFiltered()
			c.emitStateChange()
			return true
		default:
			if !c.props.AllowFilter || ev.KeySym < 32 || ev.KeySym > 126 {
				return false
			}
			c.filterText += string(rune(ev.KeySym))
			c.recomputeFiltered()
			c.emitStateChange()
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
		query := strings.TrimSpace(c.filterText)
		if query == "" {
			c.filtered = append([]string(nil), c.props.Items...)
		} else {
			out := make([]string, 0, len(c.props.Items))
			for _, item := range c.props.Items {
				if fuzzyMatch(query, item) {
					out = append(out, item)
				}
			}
			c.filtered = out
		}
	}

	if len(c.filtered) == 0 {
		c.highlighted = 0
		c.scrollOffset = 0
		return
	}
	if c.highlighted >= len(c.filtered) {
		c.highlighted = len(c.filtered) - 1
	}
	if c.highlighted < 0 {
		c.highlighted = 0
	}
	c.ensureHighlightVisible()
}

func (c *DropdownComponent) ID() string {
	return c.id
}

func (c *DropdownComponent) GetState() ComponentState {
	return ComponentState{
		ID:       c.ID(),
		Type:     "dropdown",
		Value:    c.props.Value,
		Focused:  c.open,
		Disabled: c.props.Disabled,
		Visible:  true,
		Extra: map[string]any{
			"filterText":  c.filterText,
			"highlighted": c.highlighted,
			"filteredLen": len(c.filtered),
		},
	}
}

func (c *DropdownComponent) SetState(ctx context.Context, patch ComponentStatePatch) error {
	c.suppressEmit = true
	defer func() { c.suppressEmit = false }()

	if patch.Value != nil {
		if v, ok := patch.Value.(string); ok {
			c.props.Value = v
		}
	}
	if patch.Focused != nil {
		c.open = *patch.Focused
	}
	if patch.Disabled != nil {
		c.props.Disabled = *patch.Disabled
	}
	if patch.Extra != nil {
		if filterText, ok := patch.Extra["filterText"].(string); ok {
			c.filterText = filterText
		}
		if highlighted, ok := patch.Extra["highlighted"].(int); ok {
			c.highlighted = highlighted
		}
	}
	c.recomputeFiltered()
	return nil
}

func (c *DropdownComponent) emitStateChange() {
	if c.suppressEmit {
		return
	}
	focused := c.open
	disabled := c.props.Disabled
	DispatchStateChange(c.id, ComponentStatePatch{
		Value:    c.props.Value,
		Focused:  &focused,
		Disabled: &disabled,
		Extra: map[string]any{
			"filterText":  c.filterText,
			"highlighted": c.highlighted,
		},
	})
}

func (c *DropdownComponent) ensureHighlightVisible() {
	if c.props.MaxVisible <= 0 {
		c.scrollOffset = 0
		return
	}
	if c.highlighted < c.scrollOffset {
		c.scrollOffset = c.highlighted
	}
	maxOffset := c.highlighted - c.props.MaxVisible + 1
	if maxOffset < 0 {
		maxOffset = 0
	}
	if c.highlighted >= c.scrollOffset+c.props.MaxVisible {
		c.scrollOffset = maxOffset
	}
	maxScroll := len(c.filtered) - c.props.MaxVisible
	if maxScroll < 0 {
		maxScroll = 0
	}
	if c.scrollOffset > maxScroll {
		c.scrollOffset = maxScroll
	}
}

func fuzzyMatch(query, value string) bool {
	q := []rune(strings.ToLower(strings.TrimSpace(query)))
	v := []rune(strings.ToLower(value))
	if len(q) == 0 {
		return true
	}
	if len(v) == 0 {
		return false
	}

	qi := 0
	for i := 0; i < len(v) && qi < len(q); i++ {
		if v[i] == q[qi] {
			qi++
		}
	}
	return qi == len(q)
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
