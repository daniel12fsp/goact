package components

import (
	"context"
	"unicode/utf8"

	flex "ui_toolkit/flex"
)

const (
	KeySymEnter           uint32 = 65293
	KeySymEscape          uint32 = 65307
	KeySymBackSpace       uint32 = 65288
	KeySymArrowLeft       uint32 = 65361
	KeySymArrowRight      uint32 = 65363
	KeySymArrowUp         uint32 = 65362
	KeySymArrowDown       uint32 = 65364
	KeySymCtrlA           uint32 = 1
	KeySymCtrlC           uint32 = 3
	KeySymCtrlV           uint32 = 22
	KeySymShiftArrowLeft  uint32 = 0x11000001
	KeySymShiftArrowRight uint32 = 0x11000002
	KeySymTab             uint32 = 65289
	KeySymISOLeftTab      uint32 = 65056
	searchDefaultRows            = 6
)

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
	Overflow   string
}

type SearchTowerComponent struct {
	id           string
	props        SearchTowerProps
	query        string
	highlighted  int
	scrollOffset int
	items        []SearchTowerItem
	focused      bool
	suppressEmit bool
}

func NewSearchTowerComponent(props map[string]any) *SearchTowerComponent {
	sp := searchTowerPropsFromMap(props)
	id := ""
	if n, ok := props["name"].(string); ok {
		id = n
	}
	c := &SearchTowerComponent{id: id, props: sp}
	c.refreshItems()
	return c
}

func (c *SearchTowerComponent) Trigger(_ context.Context, _ func()) {}

func (c *SearchTowerComponent) ID() string {
	return c.id
}

func (c *SearchTowerComponent) GetState() ComponentState {
	return ComponentState{
		ID:      c.ID(),
		Type:    "searchtower",
		Value:   c.query,
		Focused: c.focused,
		Visible: true,
		Extra: map[string]any{
			"highlighted": c.highlighted,
			"itemCount":   len(c.items),
		},
	}
}

func (c *SearchTowerComponent) SetState(ctx context.Context, patch ComponentStatePatch) error {
	c.suppressEmit = true
	defer func() { c.suppressEmit = false }()

	if patch.Value != nil {
		if v, ok := patch.Value.(string); ok {
			c.query = v
			c.highlighted = 0
			c.refreshItems()
		}
	}
	if patch.Focused != nil {
		c.focused = *patch.Focused
	}
	if patch.Extra != nil {
		if highlighted, ok := patch.Extra["highlighted"].(int); ok {
			c.highlighted = highlighted
		}
	}
	return nil
}

func (c *SearchTowerComponent) Render(_ context.Context) (*RenderTree, error) {
	root := &RenderNode{Type: RenderNodeContainer}
	tab := ""
	if c.props.Controller != nil {
		tab = c.props.Controller.ActiveTabID()
	}
	root.Children = append(root.Children, &RenderNode{Type: RenderNodeText, Text: "input[" + tab + "]: " + c.query})
	root.Children = append(root.Children, &RenderNode{Type: RenderNodeText, Text: "dropdown:"})

	start := 0
	end := len(c.items)
	if c.props.Overflow == "auto" {
		maxVisible := c.props.MaxVisible
		if maxVisible <= 0 {
			maxVisible = searchDefaultRows
		}
		start = c.scrollOffset
		if start < 0 {
			start = 0
		}
		if start > len(c.items) {
			start = len(c.items)
		}
		if start+maxVisible < end {
			end = start + maxVisible
		}
	}

	for i := start; i < end; i++ {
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
		c.emitStateChange()
		return true
	case EventKeyPress:
		if !c.focused {
			c.focused = true
			c.refreshItems()
			c.emitStateChange()
		}
		switch ev.KeySym {
		case KeySymTab:
			c.props.Controller.SwitchNextTab()
			c.highlighted = 0
			c.refreshItems()
			c.emitStateChange()
			return true
		case KeySymISOLeftTab:
			c.props.Controller.SwitchPreviousTab()
			c.highlighted = 0
			c.refreshItems()
			c.emitStateChange()
			return true
		case KeySymEscape:
			c.query = ""
			c.highlighted = 0
			c.refreshItems()
			c.emitStateChange()
			return true
		case KeySymArrowDown:
			if len(c.items) == 0 {
				return true
			}
			if c.highlighted < len(c.items)-1 {
				c.highlighted++
			}
			c.ensureHighlightVisible()
			c.emitStateChange()
			return true
		case KeySymArrowUp:
			if len(c.items) == 0 {
				return true
			}
			if c.highlighted > 0 {
				c.highlighted--
			}
			c.ensureHighlightVisible()
			c.emitStateChange()
			return true
		case KeySymEnter:
			if len(c.items) == 0 {
				return true
			}
			c.props.Controller.UISelect(c.items[c.highlighted])
			c.emitStateChange()
			return true
		case KeySymBackSpace:
			if c.query == "" {
				return true
			}
			_, size := utf8.DecodeLastRuneInString(c.query)
			c.query = c.query[:len(c.query)-size]
			c.highlighted = 0
			c.refreshItems()
			c.emitStateChange()
			return true
		default:
			if ev.KeySym < 32 || ev.KeySym > 126 {
				return false
			}
			c.query += string(rune(ev.KeySym))
			c.highlighted = 0
			c.refreshItems()
			c.emitStateChange()
			return true
		}
	}

	return false
}

func (c *SearchTowerComponent) emitStateChange() {
	if c.suppressEmit {
		return
	}
	focused := c.focused
	DispatchStateChange(c.id, ComponentStatePatch{
		Value:   c.query,
		Focused: &focused,
		Extra: map[string]any{
			"highlighted": c.highlighted,
		},
	})
}

func (c *SearchTowerComponent) refreshItems() {
	if c.props.Controller == nil {
		c.items = nil
		c.scrollOffset = 0
		return
	}
	c.items = c.props.Controller.UIItems(c.query)
	if c.highlighted >= len(c.items) {
		c.highlighted = len(c.items) - 1
	}
	if c.highlighted < 0 {
		c.highlighted = 0
	}
	c.ensureHighlightVisible()
}

func (c *SearchTowerComponent) ensureHighlightVisible() {
	if c.props.Overflow != "auto" {
		c.scrollOffset = 0
		return
	}
	maxVisible := c.props.MaxVisible
	if maxVisible <= 0 {
		maxVisible = searchDefaultRows
	}
	if c.highlighted < c.scrollOffset {
		c.scrollOffset = c.highlighted
	}
	if c.highlighted >= c.scrollOffset+maxVisible {
		c.scrollOffset = c.highlighted - maxVisible + 1
	}
	maxScroll := len(c.items) - maxVisible
	if maxScroll < 0 {
		maxScroll = 0
	}
	if c.scrollOffset > maxScroll {
		c.scrollOffset = maxScroll
	}
	if c.scrollOffset < 0 {
		c.scrollOffset = 0
	}
}

func searchTowerPropsFromMap(props map[string]any) SearchTowerProps {
	if props == nil {
		return SearchTowerProps{MaxVisible: searchDefaultRows, Overflow: "auto"}
	}

	sp := SearchTowerProps{MaxVisible: searchDefaultRows, Overflow: "auto"}
	if v, ok := props["maxVisible"].(int); ok && v > 0 {
		sp.MaxVisible = v
	}
	if overflow, ok := props["overflow"].(string); ok && overflow != "" {
		sp.Overflow = overflow
	}
	if controller, ok := props["controller"].(SearchTowerController); ok {
		sp.Controller = controller
	}
	return sp
}
