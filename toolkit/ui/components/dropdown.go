package components

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	flex "toolkit/flex"
)

// DropdownProps holds configuration and callbacks for a dropdown component.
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

// DropdownComponent is a dropdown/select UI component.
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

// NewDropdownComponent creates a dropdown from the given property map.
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

// Trigger implements the Component interface; no-op.
func (c *DropdownComponent) Trigger(_ context.Context, _ func()) {}

// Render produces a render tree for the dropdown.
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
		c.renderDropdownItems(root)
	}

	return &RenderTree{Root: root}, nil
}

func (c *DropdownComponent) renderDropdownItems(root *RenderNode) {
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

// GetLayout returns a zero flex.Item.
func (c *DropdownComponent) GetLayout() flex.Item { return flex.Item{} }

// Handle implements event handling for the dropdown.
func (c *DropdownComponent) Handle(_ context.Context, ev Event) bool {
	if c.props.Disabled {
		return false
	}

	switch ev.Type {
	case EventButtonPress:
		return c.handleButtonPress()
	case EventKeyPress:
		return c.handleKeyPress(ev)
	}

	return false
}

// Start is a no-op for old-style components; satisfies RuntimeComponent.
func (c *DropdownComponent) Start(_ context.Context, _ ModuleHost) error { return nil }

// Stop is a no-op for old-style components; satisfies RuntimeComponent.
func (c *DropdownComponent) Stop() error { return nil }

// HandleEvent is a no-op for old-style components; event handling goes through Handle.
func (c *DropdownComponent) HandleEvent(_ context.Context, _ UIEvent) bool { return false }

func (c *DropdownComponent) handleButtonPress() bool {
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
}

func (c *DropdownComponent) handleKeyPress(ev Event) bool {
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
	return c.handleOpenKeyPress(ev)
}

func (c *DropdownComponent) handleOpenKeyPress(ev Event) bool {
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
	case KeySymArrowDown, KeySymArrowUp:
		c.handleArrowKeyPress(ev.KeySym)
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
		return c.handleFilterBackspace()
	default:
		return c.handleFilterChar(ev.KeySym)
	}
}

func (c *DropdownComponent) handleArrowKeyPress(keySym uint32) {
	if len(c.filtered) == 0 {
		return
	}
	if keySym == KeySymArrowDown && c.highlighted < len(c.filtered)-1 {
		c.highlighted++
	} else if keySym == KeySymArrowUp && c.highlighted > 0 {
		c.highlighted--
	}
	c.ensureHighlightVisible()
}

func (c *DropdownComponent) handleFilterBackspace() bool {
	if !c.props.AllowFilter || c.filterText == "" {
		return true
	}
	_, size := utf8.DecodeLastRuneInString(c.filterText)
	c.filterText = c.filterText[:len(c.filterText)-size]
	c.recomputeFiltered()
	c.emitStateChange()
	return true
}

func (c *DropdownComponent) handleFilterChar(keySym uint32) bool {
	if !c.props.AllowFilter || keySym < 32 || keySym > 126 {
		return false
	}
	c.filterText += string(rune(keySym))
	c.recomputeFiltered()
	c.emitStateChange()
	return true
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

// ID returns the component identifier.
func (c *DropdownComponent) ID() string {
	return c.id
}

// GetState returns the component's current state.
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

// SetState applies a partial state update.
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
	q := normalizeForFuzzyMatch(query)
	if len(q) == 0 {
		return true
	}
	v := []rune(value)
	if len(v) == 0 {
		return false
	}

	qi := 0
	for i := 0; i < len(v) && qi < len(q); i++ {
		if normalizeRuneForFuzzyMatch(v[i]) == q[qi] {
			qi++
		}
	}
	return qi == len(q)
}

// normalizeRuneForFuzzyMatch converts a rune to its base form for fuzzy matching.
// Strips diacritics (é→e, ç→c), lowercases, returns -1 sentinel for symbols.
func normalizeRuneForFuzzyMatch(r rune) rune {
	if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
		return r
	}
	if r >= 'A' && r <= 'Z' {
		return r + 32
	}
	if unicode.IsPunct(r) || unicode.IsSymbol(r) {
		return -1
	}
	return stripDiacriticForFuzzyMatch(r)
}

func stripDiacriticForFuzzyMatch(r rune) rune {
	for _, dr := range norm.NFD.String(string(r)) {
		if !unicode.Is(unicode.Mn, dr) {
			return unicode.ToLower(dr)
		}
	}
	return unicode.ToLower(r)
}

// normalizeForFuzzyMatch normalizes a query string: trims space, normalizes runes,
// strips symbol sentinels.
func normalizeForFuzzyMatch(query string) []rune {
	trimmed := strings.TrimSpace(query)
	result := make([]rune, 0, len(trimmed))
	for _, r := range trimmed {
		nr := normalizeRuneForFuzzyMatch(r)
		if nr == -1 {
			continue
		}
		result = append(result, nr)
	}
	return result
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
	loadDropdownCallbacks(props, &dp)
	if items, ok := props["items"].([]string); ok {
		dp.Items = append([]string(nil), items...)
	}
	return dp
}

// loadDropdownCallbacks extracts optional callback functions from the props map.
func loadDropdownCallbacks(props map[string]any, dp *DropdownProps) {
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
}
