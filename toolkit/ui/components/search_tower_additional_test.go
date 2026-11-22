package components

import (
	"context"
	"testing"
)

// fakeSearchTowerController is a minimal controller for coverage tests
type fakeSearchTowerController struct {
	activeTab string
	items     []SearchTowerItem
	selected  SearchTowerItem
}

func (f *fakeSearchTowerController) ActiveTabID() string   { return f.activeTab }
func (f *fakeSearchTowerController) SwitchNextTab() string { f.activeTab = "next"; return f.activeTab }
func (f *fakeSearchTowerController) SwitchPreviousTab() string {
	f.activeTab = "prev"
	return f.activeTab
}
func (f *fakeSearchTowerController) UIItems(query string) []SearchTowerItem {
	if query == "" {
		return append([]SearchTowerItem(nil), f.items...)
	}
	filtered := make([]SearchTowerItem, 0)
	for _, item := range f.items {
		if len(query) > 0 && len(item.Label) >= len(query) && item.Label[:len(query)] == query {
			filtered = append(filtered, item)
		}
	}
	if len(filtered) == 0 {
		return nil
	}
	return filtered
}
func (f *fakeSearchTowerController) UISelect(item SearchTowerItem) { f.selected = item }

func TestSearchTowerComponent_Trigger(t *testing.T) {
	c := NewSearchTowerComponent(nil)
	c.Trigger(context.Background(), nil)
}

func TestSearchTowerComponent_ID(t *testing.T) {
	c := NewSearchTowerComponent(nil)
	if c.ID() != "" {
		t.Fatalf("ID = %q, want empty", c.ID())
	}
	cn := NewSearchTowerComponent(map[string]any{"name": "search1"})
	if cn.ID() != "search1" {
		t.Fatalf("ID = %q, want search1", cn.ID())
	}
}

func TestSearchTowerComponent_GetState(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"name": "search1"})
	state := c.GetState()
	if state.Type != "searchtower" {
		t.Fatalf("type = %q, want searchtower", state.Type)
	}
	if state.Extra["highlighted"] != 0 {
		t.Fatalf("highlighted = %v, want 0", state.Extra["highlighted"])
	}
}

func TestSearchTowerComponent_SetState(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"name": "search1"})
	err := c.SetState(context.Background(), ComponentStatePatch{
		Value:   "newquery",
		Focused: boolPtr(true),
		Extra:   map[string]any{"highlighted": 2},
	})
	if err != nil {
		t.Fatalf("SetState error: %v", err)
	}
	if c.query != "newquery" {
		t.Fatalf("query = %q, want newquery", c.query)
	}
	if !c.focused {
		t.Fatal("expected focused true")
	}
}

func TestSearchTowerComponent_Render(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"name": "search1"})
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	if tree.Root.Type != RenderNodeContainer {
		t.Fatalf("type = %v, want container", tree.Root.Type)
	}
}

func TestSearchTowerComponent_RenderWithController(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller, "maxVisible": 5})
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	// The header, result viewport and footer remain independent of result count.
	if len(tree.Root.Children) < 3 {
		t.Fatalf("children = %d, want >= 3", len(tree.Root.Children))
	}
}

func TestSearchTowerComponent_GetLayout(t *testing.T) {
	c := NewSearchTowerComponent(nil)
	_ = c.GetLayout()
}

func TestSearchTowerComponent_HandleNilController(t *testing.T) {
	c := NewSearchTowerComponent(nil)
	if c.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected false when no controller")
	}
}

func TestSearchTowerComponent_HandleNonKeyNonButton(t *testing.T) {
	controller := &fakeSearchTowerController{activeTab: "desktop"}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress}) // focus first
	handled := c.Handle(context.Background(), Event{Type: EventMotion})
	if handled {
		t.Fatal("expected false for motion event")
	}
}

func TestSearchTowerComponent_HandleEscape(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'f'})
	if c.query != "f" {
		t.Fatalf("query = %q, want f", c.query)
	}
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape}) {
		t.Fatal("expected escape handled")
	}
	if c.query != "" {
		t.Fatalf("query = %q, want empty after escape", c.query)
	}
}

func TestSearchTowerComponent_HandleArrowUpOnEmpty(t *testing.T) {
	controller := &fakeSearchTowerController{activeTab: "desktop", items: nil}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowUp}) {
		t.Fatal("expected arrow up handled even on empty")
	}
}

func TestSearchTowerComponent_HandleArrowDownOnEmpty(t *testing.T) {
	controller := &fakeSearchTowerController{activeTab: "desktop", items: nil}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown}) {
		t.Fatal("expected arrow down handled even on empty")
	}
}

func TestSearchTowerComponent_HandleEnterOnEmpty(t *testing.T) {
	controller := &fakeSearchTowerController{activeTab: "desktop", items: nil}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter}) {
		t.Fatal("expected enter handled even on empty")
	}
}

func TestSearchTowerComponent_HandleBackspaceOnEmpty(t *testing.T) {
	controller := &fakeSearchTowerController{activeTab: "desktop"}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace}) {
		t.Fatal("expected backspace handled on empty query")
	}
}

func TestSearchTowerComponent_HandleBackspaceDelete(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'f'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'i'})
	if c.query != "fi" {
		t.Fatalf("query = %q, want fi", c.query)
	}
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace}) {
		t.Fatal("expected backspace handled")
	}
	if c.query != "f" {
		t.Fatalf("query = %q, want f after backspace", c.query)
	}
}

func TestSearchTowerComponent_HandleNonPrintable(t *testing.T) {
	controller := &fakeSearchTowerController{activeTab: "desktop"}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	// KeySym 0 is non-printable
	if c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 0}) {
		t.Fatal("expected false for non-printable key")
	}
}

func TestSearchTowerComponent_HandleKeyPressFocusIfNotFocused(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	// Key press without prior focus - should auto-focus
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'f'}) {
		t.Fatal("expected key press handled (auto-focus)")
	}
	if !c.focused {
		t.Fatal("expected focused after key press")
	}
}

func TestSearchTowerComponent_HandleTabSwitch(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "firefox", Label: "Firefox", Exec: "firefox"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymISOLeftTab}) {
		t.Fatal("expected tab switch handled")
	}
	if controller.activeTab != "prev" {
		t.Fatalf("activeTab = %q, want prev", controller.activeTab)
	}
}

func TestSearchTowerComponent_EmitStateChange(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"name": "search1"})
	c.emitStateChange()
	// Should not panic even without dispatcher
}

func TestSearchTowerComponent_EmitStateChangeSuppressed(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"name": "search1"})
	c.suppressEmit = true
	c.emitStateChange()
	// Should not dispatch
}

func TestSearchTowerComponent_RefreshItemsNilController(t *testing.T) {
	c := NewSearchTowerComponent(nil)
	c.refreshItems()
	if c.items != nil {
		t.Fatal("expected nil items without controller")
	}
}

func TestSearchTowerComponent_RefreshItemsClampsHighlight(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "a", Label: "A", Exec: "a"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.highlighted = 10 // beyond range
	c.refreshItems()
	if c.highlighted != 0 {
		t.Fatalf("highlighted = %d, want 0", c.highlighted)
	}
}

func TestSearchTowerComponent_RefreshItemsNegativeHighlight(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "a", Label: "A", Exec: "a"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.highlighted = -1
	c.refreshItems()
	if c.highlighted != 0 {
		t.Fatalf("highlighted = %d, want 0", c.highlighted)
	}
}

func TestSearchTowerComponent_EnsureHighlightVisibleNoOverflow(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"overflow": "none", "maxVisible": 5})
	c.scrollOffset = 5
	c.ensureHighlightVisible()
	if c.scrollOffset != 0 {
		t.Fatalf("scrollOffset = %d, want 0 (reset when no overflow auto)", c.scrollOffset)
	}
}

func TestSearchTowerComponent_EnsureHighlightVisibleBehind(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"overflow": "auto", "maxVisible": 3})
	c.highlighted = 2
	c.scrollOffset = 5
	c.items = make([]SearchTowerItem, 10)
	c.ensureHighlightVisible()
	if c.scrollOffset != 2 {
		t.Fatalf("scrollOffset = %d, want 2", c.scrollOffset)
	}
}

func TestSearchTowerComponent_EnsureHighlightVisibleAhead(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"overflow": "auto", "maxVisible": 3})
	c.highlighted = 8
	c.scrollOffset = 3
	c.items = make([]SearchTowerItem, 10)
	c.ensureHighlightVisible()
	if c.scrollOffset != 6 {
		t.Fatalf("scrollOffset = %d, want 6", c.scrollOffset)
	}
}

func TestSearchTowerComponent_EnsureHighlightVisibleMaxScroll(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"overflow": "auto", "maxVisible": 3})
	c.highlighted = 8
	c.scrollOffset = 7
	c.items = make([]SearchTowerItem, 10)
	c.ensureHighlightVisible()
	// maxScroll = 10-3 = 7, so scrollOffset clamped to 7
	if c.scrollOffset != 7 {
		t.Fatalf("scrollOffset = %d, want 7", c.scrollOffset)
	}
}

func TestSearchTowerComponent_EnsureHighlightVisibleNegativeScroll(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"overflow": "auto", "maxVisible": 3})
	c.highlighted = 0
	c.scrollOffset = -5
	c.items = make([]SearchTowerItem, 5)
	c.ensureHighlightVisible()
	if c.scrollOffset != 0 {
		t.Fatalf("scrollOffset = %d, want 0", c.scrollOffset)
	}
}

func TestSearchTowerComponent_EnsureHighlightVisibleMaxVisibleZero(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"overflow": "auto", "maxVisible": 0})
	c.highlighted = 5
	c.scrollOffset = 0
	c.items = make([]SearchTowerItem, 10)
	c.ensureHighlightVisible()
	// maxVisible defaults to searchDefaultRows (6)
	// highlighted 5 < scrollOffset 0? No. highlighted 5 >= 0+6? No. scrollOffset 0 > 10-6=4? No.
	// So scrollOffset stays 0
	_ = c.scrollOffset
}

func TestSearchTowerComponent_SearchTowerPropsFromMapNil(t *testing.T) {
	sp := searchTowerPropsFromMap(nil)
	if sp.MaxVisible != searchDefaultRows {
		t.Fatalf("MaxVisible = %d, want %d", sp.MaxVisible, searchDefaultRows)
	}
	if sp.Overflow != "auto" {
		t.Fatalf("Overflow = %q, want auto", sp.Overflow)
	}
}

func TestSearchTowerComponent_SearchTowerPropsFromMapWithValues(t *testing.T) {
	controller := &fakeSearchTowerController{}
	sp := searchTowerPropsFromMap(map[string]any{
		"maxVisible": 8,
		"overflow":   "none",
		"controller": controller,
	})
	if sp.MaxVisible != 8 {
		t.Fatalf("MaxVisible = %d, want 8", sp.MaxVisible)
	}
	if sp.Overflow != "none" {
		t.Fatalf("Overflow = %q, want none", sp.Overflow)
	}
	if sp.Controller == nil {
		t.Fatal("expected controller set")
	}
}

func TestSearchTowerComponent_SearchTowerPropsMaxVisibleNegative(t *testing.T) {
	sp := searchTowerPropsFromMap(map[string]any{"maxVisible": -1})
	if sp.MaxVisible != searchDefaultRows {
		t.Fatalf("MaxVisible = %d, want %d", sp.MaxVisible, searchDefaultRows)
	}
}

func TestSearchTowerComponent_SearchTowerPropsOverflowEmpty(t *testing.T) {
	sp := searchTowerPropsFromMap(map[string]any{"overflow": ""})
	if sp.Overflow != "auto" {
		t.Fatalf("Overflow = %q, want auto", sp.Overflow)
	}
}

func TestSearchTowerComponent_RenderOverflowAuto(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items: []SearchTowerItem{
			{ID: "a", Label: "A", Exec: "a"},
			{ID: "b", Label: "B", Exec: "b"},
			{ID: "c", Label: "C", Exec: "c"},
			{ID: "d", Label: "D", Exec: "d"},
			{ID: "e", Label: "E", Exec: "e"},
			{ID: "f", Label: "F", Exec: "f"},
			{ID: "g", Label: "G", Exec: "g"},
		},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller, "maxVisible": 3, "overflow": "auto"})
	c.highlighted = 5
	c.scrollOffset = 4
	c.refreshItems()
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
	// Only the viewport scrolls; header and footer remain fixed.
	list := tree.Root.Children[1].Children[0]
	if len(list.Children) != 3 {
		t.Fatalf("visible rows = %d, want 3", len(list.Children))
	}
}

func TestSearchTowerComponent_RenderOverflowAutoNegativeStart(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "a", Label: "A", Exec: "a"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller, "maxVisible": 3, "overflow": "auto"})
	c.scrollOffset = -5
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected render tree")
	}
}

func TestSearchTowerComponent_RenderOverflowAutoStartBeyondItems(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "a", Label: "A", Exec: "a"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller, "maxVisible": 3, "overflow": "auto"})
	c.scrollOffset = 10
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil {
		t.Fatal("expected render tree")
	}
}

func TestBuildItemNode_NoMatches(t *testing.T) {
	node := buildItemNode("> ", SearchTowerItem{Label: "Firefox"})
	if node.Type != RenderNodeText {
		t.Fatalf("type = %v, want RenderNodeText", node.Type)
	}
	if node.Text != "> Firefox" {
		t.Fatalf("text = %q, want %q", node.Text, "> Firefox")
	}
}

func TestBuildItemNode_WithMatches(t *testing.T) {
	item := SearchTowerItem{
		Label: "Firefox",
		Matches: []MatchSpan{
			{Start: 0, End: 4}, // "Fire"
			{Start: 4, End: 7}, // "fox"
		},
	}
	node := buildItemNode("> ", item)
	if node.Type != RenderNodeContainer {
		t.Fatalf("type = %v, want RenderNodeContainer", node.Type)
	}
	if len(node.Children) < 2 {
		t.Fatalf("children = %d, want >= 2", len(node.Children))
	}
	// First child is the prefix
	if node.Children[0].Text != "> " {
		t.Fatalf("prefix = %q, want %q", node.Children[0].Text, "> ")
	}
}

func TestBuildItemNode_SingleMatchMiddle(t *testing.T) {
	item := SearchTowerItem{
		Label: "myterminal",
		Matches: []MatchSpan{
			{Start: 2, End: 6}, // "term"
		},
	}
	node := buildItemNode("  ", item)
	if node.Type != RenderNodeContainer {
		t.Fatalf("type = %v, want RenderNodeContainer", node.Type)
	}
	// Children: prefix, "my"(dim), "term"(highlight), "inal"(dim)
	// So 1 prefix + 3 text children = 4
	if len(node.Children) != 4 {
		t.Fatalf("children = %d, want 4", len(node.Children))
	}
}

func TestMergeSpans_Single(t *testing.T) {
	spans := []MatchSpan{{Start: 0, End: 3}}
	merged := mergeSpans(spans)
	if len(merged) != 1 || merged[0].Start != 0 || merged[0].End != 3 {
		t.Fatalf("merged = %+v, want [{0,3}]", merged)
	}
}

func TestMergeSpans_Empty(t *testing.T) {
	merged := mergeSpans(nil)
	if merged != nil {
		t.Fatalf("merged = %v, want nil", merged)
	}
}

func TestMergeSpans_Overlapping(t *testing.T) {
	spans := []MatchSpan{
		{Start: 0, End: 3},
		{Start: 2, End: 5},
	}
	merged := mergeSpans(spans)
	if len(merged) != 1 || merged[0].Start != 0 || merged[0].End != 5 {
		t.Fatalf("merged = %+v, want [{0,5}]", merged)
	}
}

func TestMergeSpans_Adjacent(t *testing.T) {
	spans := []MatchSpan{
		{Start: 0, End: 2},
		{Start: 2, End: 4},
	}
	merged := mergeSpans(spans)
	if len(merged) != 1 || merged[0].Start != 0 || merged[0].End != 4 {
		t.Fatalf("merged = %+v, want [{0,4}]", merged)
	}
}

func TestMergeSpans_Disjoint(t *testing.T) {
	spans := []MatchSpan{
		{Start: 0, End: 2},
		{Start: 5, End: 7},
	}
	merged := mergeSpans(spans)
	if len(merged) != 2 {
		t.Fatalf("merged len = %d, want 2", len(merged))
	}
	if merged[0].Start != 0 || merged[0].End != 2 {
		t.Fatalf("merged[0] = %+v, want {0,2}", merged[0])
	}
	if merged[1].Start != 5 || merged[1].End != 7 {
		t.Fatalf("merged[1] = %+v, want {5,7}", merged[1])
	}
}

func TestBuildItemNode_MatchAtStart(t *testing.T) {
	item := SearchTowerItem{
		Label: "firefox",
		Matches: []MatchSpan{
			{Start: 0, End: 4}, // "fire"
		},
	}
	node := buildItemNode("", item)
	// Children: "fire"(highlight), "fox"(dim) = 2 text children
	if len(node.Children) != 2 {
		t.Fatalf("children = %d, want 2", len(node.Children))
	}
}
