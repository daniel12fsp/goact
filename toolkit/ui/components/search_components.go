package components

import (
	"context"
	"unicode/utf8"

	flex "toolkit/flex"
)

const (
	// KeySymEnter represents the Enter key.
	KeySymEnter uint32 = 65293
	// KeySymEscape represents the Escape key.
	KeySymEscape uint32 = 65307
	// KeySymBackSpace represents the Backspace key.
	KeySymBackSpace uint32 = 65288
	// KeySymDelete represents the Delete key.
	KeySymDelete uint32 = 65535
	// KeySymHome represents the Home key.
	KeySymHome uint32 = 65360
	// KeySymEnd represents the End key.
	KeySymEnd uint32 = 65367
	// KeySymArrowLeft represents the left arrow key.
	KeySymArrowLeft uint32 = 65361
	// KeySymArrowRight represents the right arrow key.
	KeySymArrowRight uint32 = 65363
	// KeySymArrowUp represents the up arrow key.
	KeySymArrowUp uint32 = 65362
	// KeySymArrowDown represents the down arrow key.
	KeySymArrowDown uint32 = 65364
	// KeySymCtrlA represents the Ctrl+A combination.
	KeySymCtrlA uint32 = 1
	// KeySymCtrlC represents the Ctrl+C combination.
	KeySymCtrlC uint32 = 3
	// KeySymCtrlV represents the Ctrl+V combination.
	KeySymCtrlV uint32 = 22
	// KeySymShiftArrowLeft represents Shift+Left arrow.
	KeySymShiftArrowLeft uint32 = 0x11000001
	// KeySymShiftArrowRight represents Shift+Right arrow.
	KeySymShiftArrowRight uint32 = 0x11000002
	// KeySymTab represents the Tab key.
	KeySymTab uint32 = 65289
	// KeySymISOLeftTab represents the ISO left tab key.
	KeySymISOLeftTab  uint32 = 65056
	searchDefaultRows int    = 6
)

// MatchSpan represents a contiguous matched region in a label.
type MatchSpan struct {
	Start int
	End   int
}

// SearchTowerItem represents an item in a search tower results list.
type SearchTowerItem struct {
	ID      string
	Label   string
	Icon    string
	Exec    string
	Matches []MatchSpan
}

// SearchTowerProps holds configuration for a search tower component.
type SearchTowerProps struct {
	Controller SearchTowerController
	MaxVisible int
	Overflow   string
	Style      RenderStyle
}

// SearchTowerComponent is a search/filter UI component.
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

// NewSearchTowerComponent creates a search tower from the given property map.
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

// Trigger implements the Component interface; no-op.
func (c *SearchTowerComponent) Trigger(_ context.Context, _ func()) {}

// ID returns the component identifier.
func (c *SearchTowerComponent) ID() string {
	return c.id
}

// GetState returns the component's current state.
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

// SetState applies a partial state update.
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

// Render produces a render tree for the search tower.
func (c *SearchTowerComponent) Render(_ context.Context) (*RenderTree, error) {
	root := &RenderNode{Type: RenderNodeContainer, Style: c.props.Style}
	root.Style.Direction = "column"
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
		root.Children = append(root.Children, buildItemNode(prefix, c.items[i]))
	}

	return &RenderTree{Root: root}, nil
}

// GetLayout returns a zero flex.Item.
func (c *SearchTowerComponent) GetLayout() flex.Item { return flex.Item{} }

// Handle implements event handling for the search tower.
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
		return c.handleKeyPress(ev)
	}

	return false
}

// HandleFocusedKey adapts native backend input to the shared launcher key logic.
func (c *SearchTowerComponent) HandleFocusedKey(keySym uint32) bool {
	return c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySym})
}

// Start is a no-op for old-style components; satisfies RuntimeComponent.
func (c *SearchTowerComponent) Start(_ context.Context, _ ModuleHost) error { return nil }

// Stop is a no-op for old-style components; satisfies RuntimeComponent.
func (c *SearchTowerComponent) Stop() error { return nil }

// HandleEvent is a no-op for old-style components; event handling goes through Handle.
func (c *SearchTowerComponent) HandleEvent(_ context.Context, _ UIEvent) bool { return false }

func (c *SearchTowerComponent) handleKeyPress(ev Event) bool {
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
	case KeySymArrowDown, KeySymArrowUp:
		c.handleArrowKey(ev.KeySym)
		c.emitStateChange()
		return true
	case KeySymEnter:
		if len(c.items) > 0 {
			c.props.Controller.UISelect(c.items[c.highlighted])
		}
		c.emitStateChange()
		return true
	case KeySymBackSpace:
		return c.handleBackspace()
	default:
		return c.handleChar(ev.KeySym)
	}
}

func (c *SearchTowerComponent) handleArrowKey(keySym uint32) {
	if len(c.items) == 0 {
		return
	}
	if keySym == KeySymArrowDown && c.highlighted < len(c.items)-1 {
		c.highlighted++
	} else if keySym == KeySymArrowUp && c.highlighted > 0 {
		c.highlighted--
	}
	c.ensureHighlightVisible()
}

func (c *SearchTowerComponent) handleBackspace() bool {
	if c.query == "" {
		return true
	}
	_, size := utf8.DecodeLastRuneInString(c.query)
	c.query = c.query[:len(c.query)-size]
	c.highlighted = 0
	c.refreshItems()
	c.emitStateChange()
	return true
}

func (c *SearchTowerComponent) handleChar(keySym uint32) bool {
	if !isTextKeySym(keySym) {
		return false
	}
	c.query += string(rune(keySym))
	c.highlighted = 0
	c.refreshItems()
	c.emitStateChange()
	return true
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
	styled := &RenderNode{}
	applyContainerStyle(styled, "flex", props)
	sp.Style = styled.Style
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

// buildItemNode creates a render node for a search result item, with match highlighting.
func buildItemNode(prefix string, item SearchTowerItem) *RenderNode {
	labelRunes := []rune(item.Label)
	if len(item.Matches) == 0 {
		return &RenderNode{Type: RenderNodeText, Text: prefix + item.Label}
	}

	// Merge overlapping/adjacent spans for clean segmentation.
	merged := mergeSpans(item.Matches)

	highlightColor := &RenderColor{R: 100, G: 180, B: 255, A: 255}
	dimColor := &RenderColor{R: 160, G: 160, B: 160, A: 255}

	container := &RenderNode{Type: RenderNodeContainer}
	if prefix != "" {
		container.Children = append(container.Children, &RenderNode{Type: RenderNodeText, Text: prefix})
	}

	pos := 0
	for _, span := range merged {
		span.Start = max(span.Start, 0)
		span.End = min(span.End, len(labelRunes))
		if span.Start > pos && pos < len(labelRunes) {
			end := min(span.Start, len(labelRunes))
			container.Children = append(container.Children, &RenderNode{
				Type:  RenderNodeText,
				Text:  string(labelRunes[pos:end]),
				Style: RenderStyle{Color: dimColor},
			})
		}
		if span.Start < len(labelRunes) {
			end := span.End
			container.Children = append(container.Children, &RenderNode{
				Type:  RenderNodeText,
				Text:  string(labelRunes[span.Start:end]),
				Style: RenderStyle{Color: highlightColor},
			})
		}
		pos = span.End
	}
	if pos < len(labelRunes) {
		container.Children = append(container.Children, &RenderNode{
			Type:  RenderNodeText,
			Text:  string(labelRunes[pos:]),
			Style: RenderStyle{Color: dimColor},
		})
	}

	return container
}

// mergeSpans merges overlapping or adjacent match spans.
func mergeSpans(spans []MatchSpan) []MatchSpan {
	if len(spans) <= 1 {
		return spans
	}

	sorted := make([]MatchSpan, len(spans))
	copy(sorted, spans)
	// Sort by Start ascending (spans from fuzzy matcher are already sorted).
	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j].Start < sorted[i].Start {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	merged := make([]MatchSpan, 0, len(sorted))
	merged = append(merged, sorted[0])
	for i := 1; i < len(sorted); i++ {
		last := &merged[len(merged)-1]
		if sorted[i].Start <= last.End {
			if sorted[i].End > last.End {
				last.End = sorted[i].End
			}
		} else {
			merged = append(merged, sorted[i])
		}
	}

	return merged
}
