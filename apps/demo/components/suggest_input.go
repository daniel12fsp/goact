// Package components provides reusable UI compositions for the demo application.
package components

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"search_tower/fuzzy"

	dsl "toolkit/dsl"
	"toolkit/flux"
	uicomponents "toolkit/ui/components"
)

// KeySym constants for arrow/enter keys used by suggest-input keyboard navigation.
const (
	keySymArrowUp   uint32 = 65362
	keySymArrowDown uint32 = 65364
	keySymEnter     uint32 = 65293
)

// CityListComponent renders a filtered, clickable list of cities with fuzzy highlight
// and keyboard navigation via arrow keys and enter.
type CityListComponent struct {
	id            string
	items         []string
	matcher       *fuzzy.Matcher
	store         *flux.Store
	onSelect      func(string)
	cooldown      *inputCooldown
	cachedResults []string
	resultsMu     sync.Mutex
}

// ID returns the component identifier.
func (c *CityListComponent) ID() string { return c.id }

// Start is a no-op: no resources to initialize.
func (c *CityListComponent) Start(_ context.Context, _ uicomponents.ModuleHost) error {
	return nil
}

// Stop is a no-op: no resources to release.
func (c *CityListComponent) Stop() error { return nil }

// HandleEvent ignores all UI events (clicks handled via global ClickHandler;
// keyboard handled via DSL onKeyPress bubbling).
func (c *CityListComponent) HandleEvent(_ context.Context, _ uicomponents.UIEvent) bool {
	return false
}

// GetState returns the component state, reading the query value from the flux store.
func (c *CityListComponent) GetState() uicomponents.ComponentState {
	state := c.store.GetState()
	compMap, ok := state.Data["components"].(map[string]uicomponents.ComponentState)
	if !ok {
		return uicomponents.ComponentState{ID: c.id, Visible: true}
	}
	cs := compMap[c.id]
	if cs.ID == "" {
		cs.ID = c.id
	}
	cs.Visible = true
	return cs
}

// SetState is a no-op: query is read directly from flux store in Render.
func (c *CityListComponent) SetState(_ context.Context, _ uicomponents.ComponentStatePatch) error {
	return nil
}

// Render reads the query from the flux store and returns a filtered, highlighted city list.
func (c *CityListComponent) Render(_ context.Context) (*uicomponents.RenderTree, error) {
	// Flush any pending debounced query before reading.
	if c.cooldown != nil {
		c.cooldown.flushIfReady()
	}

	results, matchSpans := c.getFilteredResultsWithSpans()
	selectedIndex := c.readSelectedIndex()

	// Clamp selectedIndex after filter change.
	if len(results) > 0 && selectedIndex >= len(results) {
		selectedIndex = len(results) - 1
		c.writeSelectedIndex(selectedIndex)
	}
	if len(results) == 0 {
		c.writeSelectedIndex(0)
	}

	children := make([]*uicomponents.RenderNode, 0, len(results))
	for i, city := range results {
		payload := fmt.Sprintf("demo-city:%d", i)
		cityName := city

		// Register a click handler for this list item.
		uicomponents.RegisterClickHandler(payload, func() {
			c.onSelect(cityName)
		})

		var node *uicomponents.RenderNode
		if len(matchSpans[i]) > 0 {
			node = buildMultiSpanHighlight(city, matchSpans[i])
		} else {
			node = &uicomponents.RenderNode{
				Type: uicomponents.RenderNodeText,
				Text: "  " + city,
				Style: uicomponents.RenderStyle{
					Color: &uicomponents.RenderColor{R: 255, G: 255, B: 255, A: 255},
				},
			}
		}
		node.Interactive = true
		node.EventPayload = payload

		// Apply selection highlight to the keyboard-selected item.
		if i == selectedIndex {
			applySelectionHighlight(node)
		}

		children = append(children, node)
	}

	// Cache results for keyboard navigation queries.
	c.resultsMu.Lock()
	c.cachedResults = results
	c.resultsMu.Unlock()

	root := &uicomponents.RenderNode{
		Type:     uicomponents.RenderNodeContainer,
		Children: children,
		Style: uicomponents.RenderStyle{
			Direction: "column",
			Justify:   "flex-start",
			Gap:       0,
		},
	}

	return &uicomponents.RenderTree{Root: root}, nil
}

// applySelectionHighlight sets the background, border, and color on a render node
// to visually indicate it is the currently keyboard-selected list item.
func applySelectionHighlight(node *uicomponents.RenderNode) {
	if node.Type == uicomponents.RenderNodeContainer {
		node.Style.Background = &uicomponents.RenderColor{R: 50, G: 50, B: 140, A: 255}
		node.Style.BorderWidth = 1
		node.Style.BorderColor = &uicomponents.RenderColor{R: 120, G: 160, B: 255, A: 255}
		for _, child := range node.Children {
			if child.Type == uicomponents.RenderNodeText {
				child.Style.Color = &uicomponents.RenderColor{R: 255, G: 255, B: 255, A: 255}
			}
		}
		return
	}
	node.Style.Background = &uicomponents.RenderColor{R: 50, G: 50, B: 140, A: 255}
	node.Style.BorderWidth = 1
	node.Style.BorderColor = &uicomponents.RenderColor{R: 120, G: 160, B: 255, A: 255}
	node.Style.Color = &uicomponents.RenderColor{R: 255, G: 255, B: 255, A: 255}
}

// HandleArrowKey updates the selected index in response to arrow-up or arrow-down.
// Cycles: arrow-up wraps to last item, arrow-down wraps to first item.
func (c *CityListComponent) HandleArrowKey(keySym uint32) {
	results := c.getFilteredResults()
	n := len(results)
	if n == 0 {
		return
	}
	idx := c.readSelectedIndex()
	switch keySym {
	case keySymArrowDown:
		idx++
		if idx >= n {
			idx = 0
		}
	case keySymArrowUp:
		idx--
		if idx < 0 {
			idx = n - 1
		}
	default:
		return
	}
	c.writeSelectedIndex(idx)
}

// HandleEnter selects the currently highlighted list item via the onSelect callback.
func (c *CityListComponent) HandleEnter() {
	results := c.getFilteredResults()
	idx := c.readSelectedIndex()
	if idx < 0 || idx >= len(results) {
		return
	}
	if c.onSelect != nil {
		c.onSelect(results[idx])
	}
}

// SelectedIndex returns the current keyboard-selected index (0-based).
func (c *CityListComponent) SelectedIndex() int {
	return c.readSelectedIndex()
}

// ResultCount returns the number of filtered results for the current query.
func (c *CityListComponent) ResultCount() int {
	return len(c.getFilteredResults())
}

// getFilteredResults returns the filtered city list for the current query.
func (c *CityListComponent) getFilteredResults() []string {
	results, _ := c.getFilteredResultsWithSpans()
	return results
}

// getFilteredResultsWithSpans returns the filtered city list and fuzzy match spans.
func (c *CityListComponent) getFilteredResultsWithSpans() ([]string, [][]fuzzy.MatchSpan) {
	query := c.readQuery()
	if query == "" {
		sorted := make([]string, len(c.items))
		copy(sorted, c.items)
		sort.Strings(sorted)
		return sorted, make([][]fuzzy.MatchSpan, len(sorted))
	}
	searchResults := c.matcher.Search(query, c.items)
	results := make([]string, 0, len(searchResults))
	matchSpans := make([][]fuzzy.MatchSpan, 0, len(searchResults))
	for _, r := range searchResults {
		results = append(results, c.items[r.Index])
		matchSpans = append(matchSpans, r.Matches)
	}
	return results, matchSpans
}

// readQuery extracts the query string from the flux store's component state.
func (c *CityListComponent) readQuery() string {
	state := c.store.GetState()
	compMap, ok := state.Data["components"].(map[string]uicomponents.ComponentState)
	if !ok {
		return ""
	}
	cs, present := compMap[c.id]
	if !present {
		return ""
	}
	val, ok := cs.Value.(string)
	if !ok {
		return ""
	}
	return val
}

// readSelectedIndex reads the keyboard-selected index from the flux store's Extra.
func (c *CityListComponent) readSelectedIndex() int {
	state := c.store.GetState()
	compMap, ok := state.Data["components"].(map[string]uicomponents.ComponentState)
	if !ok {
		return 0
	}
	cs, present := compMap[c.id]
	if !present || cs.Extra == nil {
		return 0
	}
	idx, ok := cs.Extra["selectedIndex"].(int)
	if !ok {
		return 0
	}
	return idx
}

// writeSelectedIndex dispatches a state change to update the selected index in the flux store.
func (c *CityListComponent) writeSelectedIndex(idx int) {
	uicomponents.DispatchStateChange(c.id, uicomponents.ComponentStatePatch{
		Extra: map[string]any{"selectedIndex": idx},
	})
}

// buildMultiSpanHighlight creates a RenderNode with multiple highlighted (matched) spans.
func buildMultiSpanHighlight(text string, spans []fuzzy.MatchSpan) *uicomponents.RenderNode {
	runes := []rune(text)

	normalStyle := uicomponents.RenderStyle{
		Color: &uicomponents.RenderColor{R: 200, G: 200, B: 200, A: 255},
	}
	highlightStyle := uicomponents.RenderStyle{
		Color:      &uicomponents.RenderColor{R: 255, G: 255, B: 255, A: 255},
		Background: &uicomponents.RenderColor{R: 50, G: 50, B: 150, A: 255},
	}

	normalTextStyle := uicomponents.RenderStyle{
		Color:      normalStyle.Color,
		FontSize:   normalStyle.FontSize,
		FontWeight: normalStyle.FontWeight,
	}
	highlightTextStyle := uicomponents.RenderStyle{
		Color:      highlightStyle.Color,
		Background: highlightStyle.Background,
		FontSize:   highlightStyle.FontSize,
		FontWeight: highlightStyle.FontWeight,
	}

	children := make([]*uicomponents.RenderNode, 0)
	children = append(children, &uicomponents.RenderNode{
		Type:  uicomponents.RenderNodeText,
		Text:  "  ",
		Style: normalTextStyle,
	})

	pos := 0
	for _, span := range spans {
		if pos < span.Start {
			children = append(children, &uicomponents.RenderNode{
				Type:  uicomponents.RenderNodeText,
				Text:  string(runes[pos:span.Start]),
				Style: normalTextStyle,
			})
		}
		if span.Start < span.End {
			children = append(children, &uicomponents.RenderNode{
				Type:  uicomponents.RenderNodeText,
				Text:  string(runes[span.Start:span.End]),
				Style: highlightTextStyle,
			})
		}
		pos = span.End
	}

	if pos < len(runes) {
		children = append(children, &uicomponents.RenderNode{
			Type:  uicomponents.RenderNodeText,
			Text:  string(runes[pos:]),
			Style: normalTextStyle,
		})
	}

	return &uicomponents.RenderNode{
		Type:     uicomponents.RenderNodeContainer,
		Children: children,
		Style: uicomponents.RenderStyle{
			Direction: "row",
			Justify:   "flex-start",
			Align:     "stretch",
		},
	}
}

// SuggestInputDemo returns a DSL element with an input field and filtered city list.
// Arrow keys navigate the list; enter selects the highlighted item.
func SuggestInputDemo(items []string, store *flux.Store, onSelect func(string)) dsl.Element {
	cooldown := &inputCooldown{
		wait: 150 * time.Millisecond,
		fn: func(value string) {
			uicomponents.DispatchStateChange("demo-city-list",
				uicomponents.ComponentStatePatch{Value: value})
		},
	}
	comp := &CityListComponent{
		id:       "demo-city-list",
		items:    items,
		matcher:  fuzzy.New(0.1),
		store:    store,
		onSelect: onSelect,
		cooldown: cooldown,
	}
	onKeyPress := func(ev *dsl.KeyEvent) {
		switch ev.KeySym {
		case keySymArrowUp, keySymArrowDown:
			ev.StopPropagation()
			comp.HandleArrowKey(ev.KeySym)
		case keySymEnter:
			ev.StopPropagation()
			comp.HandleEnter()
		}
	}
	return dsl.Flex(map[string]any{
		"direction":  "column",
		"align":      "flex-start",
		"gap":        0,
		"onKeyPress": onKeyPress,
	},
		dsl.Input(map[string]any{
			"name":        "demo-city-input",
			"placeholder": "Search cities...",
			"onInput":     cooldown.handle,
		}),
		dsl.Module("demo-city-list", nil, comp),
	)
}

// inputCooldown debounces input changes by only invoking the callback when
// the cooldown interval has elapsed since the last handle() call.
// flushIfReady() is called from the render cycle to apply pending updates.
type inputCooldown struct {
	mu        sync.Mutex
	lastValue string
	lastTime  time.Time
	wait      time.Duration
	fn        func(string)
}

func (c *inputCooldown) handle(value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastValue = value
	c.lastTime = time.Now()
}

// flushIfReady calls fn with the last value if the cooldown interval has elapsed.
func (c *inputCooldown) flushIfReady() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lastTime.IsZero() {
		return
	}
	if time.Since(c.lastTime) < c.wait {
		return
	}
	c.lastTime = time.Time{}
	c.fn(c.lastValue)
}
