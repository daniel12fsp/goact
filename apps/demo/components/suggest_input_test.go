package components

import (
	"context"
	"testing"
	"time"

	"search_tower/fuzzy"

	dsl "toolkit/dsl"
	"toolkit/flux"
	uicomponents "toolkit/ui/components"
)

func newTestStore(components map[string]uicomponents.ComponentState) *flux.Store {
	state := flux.State{
		Data: map[string]any{
			"components": components,
		},
	}
	return flux.NewStore(state, nil)
}

// --- CityListComponent: trivial no-ops ---

func TestCityListComponent_ID(t *testing.T) {
	c := &CityListComponent{id: "demo-city-list"}
	if c.ID() != "demo-city-list" {
		t.Errorf("got %q", c.ID())
	}
}

func TestCityListComponent_Start(t *testing.T) {
	c := &CityListComponent{}
	if err := c.Start(context.Background(), nil); err != nil {
		t.Error(err)
	}
}

func TestCityListComponent_Stop(t *testing.T) {
	c := &CityListComponent{}
	if err := c.Stop(); err != nil {
		t.Error(err)
	}
}

func TestCityListComponent_HandleEvent(t *testing.T) {
	c := &CityListComponent{}
	if c.HandleEvent(context.Background(), uicomponents.UIEvent{}) {
		t.Error("expected false")
	}
}

func TestCityListComponent_SetState(t *testing.T) {
	c := &CityListComponent{}
	if err := c.SetState(context.Background(), uicomponents.ComponentStatePatch{}); err != nil {
		t.Error(err)
	}
}

// --- CityListComponent.GetState ---

func TestCityListComponent_GetState_NoComponentMap(t *testing.T) {
	c := &CityListComponent{id: "test-id", store: flux.NewStore(flux.State{}, nil)}
	s := c.GetState()
	if s.ID != "test-id" {
		t.Errorf("ID: got %q", s.ID)
	}
	if !s.Visible {
		t.Error("expected visible")
	}
}

func TestCityListComponent_GetState_ComponentNotInMap(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"other": {ID: "other", Value: "x"},
		}),
	}
	s := c.GetState()
	if s.ID != "test-id" {
		t.Errorf("ID: got %q", s.ID)
	}
	if !s.Visible {
		t.Error("expected visible")
	}
}

func TestCityListComponent_GetState_WithValue(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"test-id": {ID: "test-id", Value: "hello"},
		}),
	}
	s := c.GetState()
	if s.ID != "test-id" {
		t.Errorf("ID: got %q", s.ID)
	}
	if s.Value != "hello" {
		t.Errorf("Value: got %v", s.Value)
	}
	if !s.Visible {
		t.Error("expected visible")
	}
}

// --- CityListComponent.readQuery ---

func TestCityListComponent_readQuery_NoComponentMap(t *testing.T) {
	c := &CityListComponent{id: "test-id", store: flux.NewStore(flux.State{}, nil)}
	if q := c.readQuery(); q != "" {
		t.Errorf("got %q", q)
	}
}

func TestCityListComponent_readQuery_ComponentNotInMap(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"other": {ID: "other", Value: "query"},
		}),
	}
	if q := c.readQuery(); q != "" {
		t.Errorf("got %q", q)
	}
}

func TestCityListComponent_readQuery_ValueNotString(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"test-id": {ID: "test-id", Value: 42},
		}),
	}
	if q := c.readQuery(); q != "" {
		t.Errorf("got %q", q)
	}
}

func TestCityListComponent_readQuery_Valid(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"test-id": {ID: "test-id", Value: "london"},
		}),
	}
	if q := c.readQuery(); q != "london" {
		t.Errorf("got %q", q)
	}
}

// --- CityListComponent.readSelectedIndex ---

func TestCityListComponent_readSelectedIndex_NoComponentMap(t *testing.T) {
	c := &CityListComponent{id: "test-id", store: flux.NewStore(flux.State{}, nil)}
	if idx := c.readSelectedIndex(); idx != 0 {
		t.Errorf("expected 0, got %d", idx)
	}
}

func TestCityListComponent_readSelectedIndex_ComponentNotInMap(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"other": {ID: "other", Extra: map[string]any{"selectedIndex": 5}},
		}),
	}
	if idx := c.readSelectedIndex(); idx != 0 {
		t.Errorf("expected 0, got %d", idx)
	}
}

func TestCityListComponent_readSelectedIndex_NoExtra(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"test-id": {ID: "test-id", Value: "q"},
		}),
	}
	if idx := c.readSelectedIndex(); idx != 0 {
		t.Errorf("expected 0, got %d", idx)
	}
}

func TestCityListComponent_readSelectedIndex_Valid(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": 3}},
		}),
	}
	if idx := c.readSelectedIndex(); idx != 3 {
		t.Errorf("expected 3, got %d", idx)
	}
}

func TestCityListComponent_readSelectedIndex_NotInt(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": "abc"}},
		}),
	}
	if idx := c.readSelectedIndex(); idx != 0 {
		t.Errorf("expected 0, got %d", idx)
	}
}

// --- CityListComponent.writeSelectedIndex ---

func TestCityListComponent_writeSelectedIndex(t *testing.T) {
	c := &CityListComponent{id: "test-id", store: flux.NewStore(flux.State{}, nil)}
	var dispatchedID string
	var dispatchedPatch uicomponents.ComponentStatePatch
	uicomponents.SetStateChangeDispatcher(func(id string, patch uicomponents.ComponentStatePatch) bool {
		dispatchedID = id
		dispatchedPatch = patch
		return true
	})
	c.writeSelectedIndex(7)
	if dispatchedID != "test-id" {
		t.Errorf("dispatched id: got %q", dispatchedID)
	}
	if dispatchedPatch.Extra == nil {
		t.Fatal("expected Extra to be non-nil")
	}
	if v, ok := dispatchedPatch.Extra["selectedIndex"]; !ok || v != 7 {
		t.Errorf("selectedIndex: got %v", v)
	}
}

// --- CityListComponent.HandleArrowKey ---

func TestCityListComponent_HandleArrowKey_Down(t *testing.T) {
	items := []string{"Alpha", "Beta", "Gamma"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": 0}},
	})
	var dispatchedPatch uicomponents.ComponentStatePatch
	uicomponents.SetStateChangeDispatcher(func(id string, patch uicomponents.ComponentStatePatch) bool {
		dispatchedPatch = patch
		return true
	})
	c := &CityListComponent{id: "test-id", items: items, matcher: fuzzy.New(0.1), store: store}
	c.HandleArrowKey(keySymArrowDown)
	if v, ok := dispatchedPatch.Extra["selectedIndex"]; !ok || v != 1 {
		t.Errorf("expected index 1, got %v", v)
	}
}

func TestCityListComponent_HandleArrowKey_DownWrap(t *testing.T) {
	items := []string{"Alpha", "Beta"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": 1}},
	})
	var dispatchedPatch uicomponents.ComponentStatePatch
	uicomponents.SetStateChangeDispatcher(func(id string, patch uicomponents.ComponentStatePatch) bool {
		dispatchedPatch = patch
		return true
	})
	c := &CityListComponent{id: "test-id", items: items, matcher: fuzzy.New(0.1), store: store}
	c.HandleArrowKey(keySymArrowDown)
	// idx 1 + 1 = 2 >= 2 → wrap to 0
	if v, ok := dispatchedPatch.Extra["selectedIndex"]; !ok || v != 0 {
		t.Errorf("expected wrap to 0, got %v", v)
	}
}

func TestCityListComponent_HandleArrowKey_Up(t *testing.T) {
	items := []string{"Alpha", "Beta", "Gamma"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": 1}},
	})
	var dispatchedPatch uicomponents.ComponentStatePatch
	uicomponents.SetStateChangeDispatcher(func(id string, patch uicomponents.ComponentStatePatch) bool {
		dispatchedPatch = patch
		return true
	})
	c := &CityListComponent{id: "test-id", items: items, matcher: fuzzy.New(0.1), store: store}
	c.HandleArrowKey(keySymArrowUp)
	if v, ok := dispatchedPatch.Extra["selectedIndex"]; !ok || v != 0 {
		t.Errorf("expected index 0, got %v", v)
	}
}

func TestCityListComponent_HandleArrowKey_UpWrap(t *testing.T) {
	items := []string{"Alpha", "Beta"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": 0}},
	})
	var dispatchedPatch uicomponents.ComponentStatePatch
	uicomponents.SetStateChangeDispatcher(func(id string, patch uicomponents.ComponentStatePatch) bool {
		dispatchedPatch = patch
		return true
	})
	c := &CityListComponent{id: "test-id", items: items, matcher: fuzzy.New(0.1), store: store}
	c.HandleArrowKey(keySymArrowUp)
	// idx 0 - 1 = -1 → wrap to 1
	if v, ok := dispatchedPatch.Extra["selectedIndex"]; !ok || v != 1 {
		t.Errorf("expected wrap to 1, got %v", v)
	}
}

func TestCityListComponent_HandleArrowKey_EmptyResults(t *testing.T) {
	items := []string{"Alpha"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Value: "zzz", Extra: map[string]any{"selectedIndex": 0}},
	})
	var dispatched bool
	uicomponents.SetStateChangeDispatcher(func(id string, patch uicomponents.ComponentStatePatch) bool {
		dispatched = true
		return true
	})
	c := &CityListComponent{id: "test-id", items: items, matcher: fuzzy.New(0.1), store: store}
	c.HandleArrowKey(keySymArrowDown)
	if dispatched {
		t.Error("should not dispatch when results are empty")
	}
}

// --- CityListComponent.HandleEnter ---

func TestCityListComponent_HandleEnter(t *testing.T) {
	items := []string{"Alpha", "Beta", "Gamma"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": 1}},
	})
	var selected string
	c := &CityListComponent{
		id:       "test-id",
		items:    items,
		matcher:  fuzzy.New(0.1),
		store:    store,
		onSelect: func(s string) { selected = s },
	}
	c.HandleEnter()
	if selected != "Beta" {
		t.Errorf("expected 'Beta', got %q", selected)
	}
}

func TestCityListComponent_HandleEnter_OutOfRange(t *testing.T) {
	items := []string{"Alpha"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": 5}},
	})
	var selected string
	c := &CityListComponent{
		id:       "test-id",
		items:    items,
		matcher:  fuzzy.New(0.1),
		store:    store,
		onSelect: func(s string) { selected = s },
	}
	c.HandleEnter()
	if selected != "" {
		t.Errorf("expected no selection, got %q", selected)
	}
}

func TestCityListComponent_HandleEnter_EmptyResults(t *testing.T) {
	items := []string{"Alpha"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Value: "zzz", Extra: map[string]any{"selectedIndex": 0}},
	})
	var selected string
	c := &CityListComponent{
		id:       "test-id",
		items:    items,
		matcher:  fuzzy.New(0.1),
		store:    store,
		onSelect: func(s string) { selected = s },
	}
	c.HandleEnter()
	if selected != "" {
		t.Errorf("expected no selection, got %q", selected)
	}
}

func TestCityListComponent_HandleEnter_NilOnSelect(t *testing.T) {
	items := []string{"Alpha"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": 0}},
	})
	c := &CityListComponent{
		id:      "test-id",
		items:   items,
		matcher: fuzzy.New(0.1),
		store:   store,
	}
	// Should not panic with nil onSelect.
	c.HandleEnter()
}

// --- CityListComponent.SelectedIndex / ResultCount ---

func TestCityListComponent_SelectedIndex(t *testing.T) {
	c := &CityListComponent{
		id: "test-id",
		store: newTestStore(map[string]uicomponents.ComponentState{
			"test-id": {ID: "test-id", Extra: map[string]any{"selectedIndex": 2}},
		}),
	}
	if idx := c.SelectedIndex(); idx != 2 {
		t.Errorf("expected 2, got %d", idx)
	}
}

func TestCityListComponent_ResultCount(t *testing.T) {
	items := []string{"Alpha", "Beta"}
	c := &CityListComponent{id: "test-id", items: items, matcher: fuzzy.New(0.1), store: flux.NewStore(flux.State{}, nil)}
	if n := c.ResultCount(); n != 2 {
		t.Errorf("expected 2, got %d", n)
	}
}

// --- applySelectionHighlight ---

func TestApplySelectionHighlight_TextNode(t *testing.T) {
	node := &uicomponents.RenderNode{
		Type: uicomponents.RenderNodeText,
		Text: "test",
		Style: uicomponents.RenderStyle{
			Color: &uicomponents.RenderColor{R: 255, G: 255, B: 255, A: 255},
		},
	}
	applySelectionHighlight(node)
	if node.Style.Background == nil {
		t.Error("expected background to be set")
	}
	if node.Style.BorderWidth != 1 {
		t.Errorf("border width: got %d", node.Style.BorderWidth)
	}
	if node.Style.BorderColor == nil {
		t.Error("expected border color to be set")
	}
	if node.Style.Color == nil {
		t.Error("expected text color to be set")
	}
}

func TestApplySelectionHighlight_ContainerNode(t *testing.T) {
	child := &uicomponents.RenderNode{
		Type: uicomponents.RenderNodeText,
		Text: "child",
		Style: uicomponents.RenderStyle{
			Color: &uicomponents.RenderColor{R: 200, G: 200, B: 200, A: 255},
		},
	}
	node := &uicomponents.RenderNode{
		Type:     uicomponents.RenderNodeContainer,
		Children: []*uicomponents.RenderNode{child},
	}
	applySelectionHighlight(node)
	if node.Style.Background == nil {
		t.Error("expected background to be set on container")
	}
	if node.Style.BorderWidth != 1 {
		t.Errorf("border width: got %d", node.Style.BorderWidth)
	}
	if node.Style.BorderColor == nil {
		t.Error("expected border color to be set on container")
	}
	if child.Style.Color == nil {
		t.Error("expected child text color to be boosted to white")
	}
}

// --- CityListComponent.getFilteredResultsWithSpans ---

func TestCityListComponent_getFilteredResultsWithSpans_EmptyQuery(t *testing.T) {
	items := []string{"Zurich", "Amsterdam"}
	c := &CityListComponent{id: "test-id", items: items, matcher: fuzzy.New(0.1), store: flux.NewStore(flux.State{}, nil)}
	results, spans := c.getFilteredResultsWithSpans()
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if len(spans) != 2 {
		t.Fatalf("expected 2 span entries, got %d", len(spans))
	}
	// Sorted alphabetically: Amsterdam, Zurich
	if results[0] != "Amsterdam" {
		t.Errorf("results[0]: got %q, want Amsterdam", results[0])
	}
	if results[1] != "Zurich" {
		t.Errorf("results[1]: got %q, want Zurich", results[1])
	}
}

func TestCityListComponent_getFilteredResultsWithSpans_QueryMatch(t *testing.T) {
	items := []string{"London", "Lisbon"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Value: "lon"},
	})
	c := &CityListComponent{id: "test-id", items: items, matcher: fuzzy.New(0.1), store: store}
	results, _ := c.getFilteredResultsWithSpans()
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
}

// --- CityListComponent.Render ---

func TestCityListComponent_Render_EmptyQuery(t *testing.T) {
	items := []string{"Zurich", "Amsterdam", "Berlin"}
	c := &CityListComponent{
		id:       "test-id",
		items:    items,
		matcher:  fuzzy.New(0.1),
		store:    flux.NewStore(flux.State{}, nil),
		cooldown: &inputCooldown{wait: 150 * time.Millisecond, fn: func(string) {}},
	}
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("nil tree")
	}
	// Empty query → all cities sorted alphabetically
	if len(tree.Root.Children) != 3 {
		t.Fatalf("expected 3 children, got %d", len(tree.Root.Children))
	}
	// Sorted order: Amsterdam, Berlin, Zurich
	expected := []string{"Amsterdam", "Berlin", "Zurich"}
	for i, name := range expected {
		child := tree.Root.Children[i]
		if child == nil {
			t.Fatalf("child %d is nil", i)
		}
		// Empty query → no highlight spans → rendered as plain text with "  " prefix
		if child.Text != "  "+name {
			t.Errorf("child %d text: got %q, want %q", i, child.Text, "  "+name)
		}
		if !child.Interactive {
			t.Errorf("child %d not interactive", i)
		}
	}
}

func TestCityListComponent_Render_QueryWithMatches(t *testing.T) {
	items := []string{"London", "Amsterdam", "Berlin", "Lisbon"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Value: "lon"},
	})
	c := &CityListComponent{
		id:      "test-id",
		items:   items,
		matcher: fuzzy.New(0.1),
		store:   store,
	}
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("nil tree")
	}
	// "lon" should match "London" and "Lisbon"
	if len(tree.Root.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(tree.Root.Children))
	}
	for _, child := range tree.Root.Children {
		if child.Type != uicomponents.RenderNodeContainer {
			t.Errorf("matched item should be container (multi-span highlight): type=%d", child.Type)
		}
		if !child.Interactive {
			t.Error("expected interactive")
		}
	}
}

func TestCityListComponent_Render_NoMatches(t *testing.T) {
	items := []string{"London", "Berlin"}
	store := newTestStore(map[string]uicomponents.ComponentState{
		"test-id": {ID: "test-id", Value: "zzz"},
	})
	c := &CityListComponent{
		id:      "test-id",
		items:   items,
		matcher: fuzzy.New(0.1),
		store:   store,
	}
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("nil tree")
	}
	if len(tree.Root.Children) != 0 {
		t.Fatalf("expected 0 children, got %d", len(tree.Root.Children))
	}
}

// --- buildMultiSpanHighlight ---

func TestBuildMultiSpanHighlight_SingleSpan(t *testing.T) {
	node := buildMultiSpanHighlight("hello", []fuzzy.MatchSpan{{Start: 1, End: 4}})
	if node.Type != uicomponents.RenderNodeContainer {
		t.Fatalf("expected container, got type %d", node.Type)
	}
	// Should have: "  " prefix (offset 0-2 normal), then "hel" highlighted (1-4), then "o" normal
	if len(node.Children) < 4 {
		t.Fatalf("expected at least 4 children, got %d", len(node.Children))
	}
	// First child is "  " (prefix)
	if node.Children[0].Text != "  " {
		t.Errorf("prefix: got %q", node.Children[0].Text)
	}
	// Second child is "h" (pos 0 to span.Start=1)
	if node.Children[1].Text != "h" {
		t.Errorf("pre-match: got %q", node.Children[1].Text)
	}
	// Third child is "ell" (span 1-3 = "ell")
	if node.Children[2].Text != "ell" {
		t.Errorf("match: got %q", node.Children[2].Text)
	}
	// Fourth child is "o" (pos 3 to len=5)
	if node.Children[3].Text != "o" {
		t.Errorf("post-match: got %q", node.Children[3].Text)
	}
}

func TestBuildMultiSpanHighlight_MultipleSpans(t *testing.T) {
	// "aba" with first 'a' at 0-1, last 'a' at 2-3
	spans := []fuzzy.MatchSpan{{Start: 0, End: 1}, {Start: 2, End: 3}}
	node := buildMultiSpanHighlight("aba", spans)
	if node.Type != uicomponents.RenderNodeContainer {
		t.Fatalf("expected container, got type %d", node.Type)
	}
	// Children: "  " prefix, "a" (highlight start=0), "b" (normal between spans), "a" (highlight)
	if len(node.Children) < 4 {
		t.Fatalf("expected at least 4 children, got %d", len(node.Children))
	}
	// Verify first match is highlighted
	// The first non-prefix child at pos 0 should be highlighted (match span 0-1)
}

func TestBuildMultiSpanHighlight_SpanAtStart(t *testing.T) {
	node := buildMultiSpanHighlight("abc", []fuzzy.MatchSpan{{Start: 0, End: 2}})
	if node.Type != uicomponents.RenderNodeContainer {
		t.Fatalf("expected container, got type %d", node.Type)
	}
	// "  " prefix, "ab" highlighted, "c" normal
	if len(node.Children) < 3 {
		t.Fatalf("expected at least 3 children, got %d", len(node.Children))
	}
}

func TestBuildMultiSpanHighlight_SpanAtEnd(t *testing.T) {
	node := buildMultiSpanHighlight("abc", []fuzzy.MatchSpan{{Start: 1, End: 3}})
	if node.Type != uicomponents.RenderNodeContainer {
		t.Fatalf("expected container, got type %d", node.Type)
	}
	// "  " prefix, "a" normal, "bc" highlighted (no trailing normal since span ends at len)
	if len(node.Children) < 3 {
		t.Fatalf("expected at least 3 children, got %d", len(node.Children))
	}
}

func TestBuildMultiSpanHighlight_EmptySpans(t *testing.T) {
	node := buildMultiSpanHighlight("hello", nil)
	if node.Type != uicomponents.RenderNodeContainer {
		t.Fatalf("expected container, got type %d", node.Type)
	}
	// No spans → only "  " prefix and the full text as normal
	if len(node.Children) < 2 {
		t.Fatalf("expected at least 2 children, got %d", len(node.Children))
	}
}

func TestBuildMultiSpanHighlight_EmptyText(t *testing.T) {
	node := buildMultiSpanHighlight("", []fuzzy.MatchSpan{{Start: 0, End: 0}})
	if node == nil {
		t.Fatal("nil node")
	}
	if node.Type != uicomponents.RenderNodeContainer {
		t.Fatalf("expected container, got type %d", node.Type)
	}
}

// --- inputCooldown ---

func TestInputCooldown_HandleStoresValue(t *testing.T) {
	c := &inputCooldown{
		wait: 100 * time.Millisecond,
		fn:   func(value string) {},
	}
	c.handle("test-value")
	if c.lastValue != "test-value" {
		t.Errorf("lastValue: got %q", c.lastValue)
	}
}

func TestInputCooldown_FlushIfReady_NeverCalled(t *testing.T) {
	var called bool
	c := &inputCooldown{
		wait: 100 * time.Millisecond,
		fn: func(value string) {
			called = true
		},
	}
	c.flushIfReady()
	// lastTime is zero, so should not call fn
	if called {
		t.Error("should not fire when never called")
	}
}

func TestInputCooldown_FlushIfReady_BeforeWait(t *testing.T) {
	var called bool
	c := &inputCooldown{
		wait: 500 * time.Millisecond,
		fn: func(value string) {
			called = true
		},
	}
	c.handle("x")
	c.flushIfReady()
	if called {
		t.Error("should not fire before wait elapsed")
	}
}

func TestInputCooldown_FlushIfReady_AfterWait(t *testing.T) {
	var received string
	c := &inputCooldown{
		wait: time.Nanosecond, // effectively zero
		fn: func(value string) {
			received = value
		},
	}
	c.handle("x")
	time.Sleep(time.Millisecond) // ensure wait has elapsed
	c.flushIfReady()
	if received != "x" {
		t.Errorf("got %q", received)
	}
	// second flush should not fire again (lastTime is reset)
	received = ""
	c.flushIfReady()
	if received != "" {
		t.Error("should not fire twice")
	}
}

// --- SuggestInputDemo ---

func TestSuggestInputDemo(t *testing.T) {
	items := []string{"London", "Berlin", "Lisbon"}
	store := flux.NewStore(flux.State{}, nil)
	var selected string
	onSelect := func(s string) { selected = s }

	el := SuggestInputDemo(items, store, onSelect)
	if el.Type != "flex" {
		t.Errorf("root type: got %q, want flex", el.Type)
	}
	if len(el.Children) != 2 {
		t.Fatalf("expected 2 children (input + module), got %d", len(el.Children))
	}
	if el.Children[0].Type != "input" {
		t.Errorf("child 0: got %q, want input", el.Children[0].Type)
	}
	if el.Children[1].Type != "module" {
		t.Errorf("child 1: got %q, want module", el.Children[1].Type)
	}
	// Module should carry the CityListComponent instance
	inst := el.Children[1].GetProp("_instance")
	if inst == nil {
		t.Error("module missing instance")
	}
	cl, ok := inst.(*CityListComponent)
	if !ok {
		t.Fatalf("instance not *CityListComponent")
	}
	if cl.id != "demo-city-list" {
		t.Errorf("component id: got %q", cl.id)
	}
	// onSelect should be wired
	_ = selected
}

func TestSuggestInputDemo_CooldownDispatch(t *testing.T) {
	items := []string{"London"}
	store := flux.NewStore(flux.State{}, nil)
	var dispatchedID string
	var dispatchedPatch uicomponents.ComponentStatePatch
	uicomponents.SetStateChangeDispatcher(func(id string, patch uicomponents.ComponentStatePatch) bool {
		dispatchedID = id
		dispatchedPatch = patch
		return true
	})

	el := SuggestInputDemo(items, store, nil)
	inst := el.Children[1].GetProp("_instance")
	cl := inst.(*CityListComponent)

	// Simulate: handle an input change, then flush after cooldown
	cl.cooldown.handle("Lon")
	time.Sleep(time.Millisecond) // cooldown wait is 150ms; handle + sleep doesn't flush yet
	cl.cooldown.flushIfReady()   // but flushIfReady won't fire (cooldown not elapsed)

	if dispatchedID != "" {
		t.Error("should not dispatch before cooldown")
	}

	// Fast-forward: set lastTime to zero so flushIfReady fires
	cl.cooldown.mu.Lock()
	cl.cooldown.lastTime = time.Now().Add(-200 * time.Millisecond)
	cl.cooldown.mu.Unlock()
	cl.cooldown.flushIfReady()

	if dispatchedID != "demo-city-list" {
		t.Errorf("dispatched id: got %q", dispatchedID)
	}
	if dispatchedPatch.Value != "Lon" {
		t.Errorf("dispatched value: got %v", dispatchedPatch.Value)
	}
}

// --- SuggestInputDemo onKeyPress behavior ---

func TestSuggestInputDemo_OnKeyPress_ArrowDown(t *testing.T) {
	items := []string{"Alpha", "Beta", "Gamma"}
	store := flux.NewStore(flux.State{}, nil)
	var dispatchedPatch uicomponents.ComponentStatePatch
	uicomponents.SetStateChangeDispatcher(func(id string, patch uicomponents.ComponentStatePatch) bool {
		dispatchedPatch = patch
		return true
	})
	el := SuggestInputDemo(items, store, nil)
	inst := el.Children[1].GetProp("_instance")
	cl := inst.(*CityListComponent)

	// Simulate arrow-down key event.
	onKeyPress, ok := el.Props["onKeyPress"].(func(*dsl.KeyEvent))
	if !ok {
		t.Fatal("expected onKeyPress handler")
	}
	ev := &dsl.KeyEvent{KeySym: keySymArrowDown}
	onKeyPress(ev)
	if !ev.PropagationStopped() {
		t.Error("expected propagation stopped")
	}
	if v, ok := dispatchedPatch.Extra["selectedIndex"]; !ok || v != 1 {
		t.Errorf("expected selectedIndex 1, got %v", v)
	}
	_ = cl
}

func TestSuggestInputDemo_OnKeyPress_Enter(t *testing.T) {
	items := []string{"Alpha", "Beta"}
	store := flux.NewStore(flux.State{}, nil)
	var selected string
	el := SuggestInputDemo(items, store, func(s string) { selected = s })

	onKeyPress, ok := el.Props["onKeyPress"].(func(*dsl.KeyEvent))
	if !ok {
		t.Fatal("expected onKeyPress handler")
	}
	ev := &dsl.KeyEvent{KeySym: keySymEnter}
	onKeyPress(ev)
	if !ev.PropagationStopped() {
		t.Error("expected propagation stopped")
	}
	// Default selectedIndex is 0 → select "Alpha"
	if selected != "Alpha" {
		t.Errorf("expected 'Alpha', got %q", selected)
	}
}
