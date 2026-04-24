package components

import (
	"context"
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

type SearchTowerComponent struct {
	props       SearchTowerProps
	query       string
	highlighted int
	items       []SearchTowerItem
	focused     bool
}

func NewSearchTowerComponent(props map[string]any) *SearchTowerComponent {
	sp := searchTowerPropsFromMap(props)
	c := &SearchTowerComponent{props: sp}
	c.refreshItems()
	return c
}

func (c *SearchTowerComponent) Trigger(_ context.Context, _ func()) {}

func (c *SearchTowerComponent) Render(_ context.Context) (*RenderTree, error) {
	root := &RenderNode{Type: RenderNodeContainer}
	tab := ""
	if c.props.Controller != nil {
		tab = c.props.Controller.ActiveTabID()
	}
	root.Children = append(root.Children, &RenderNode{Type: RenderNodeText, Text: "input[" + tab + "]: " + c.query})
	root.Children = append(root.Children, &RenderNode{Type: RenderNodeText, Text: "dropdown:"})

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
