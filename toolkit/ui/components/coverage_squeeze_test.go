package components

import (
	"context"
	"testing"
)

func TestDropdown_RenderScrollPastItems(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":      []string{"a", "b"},
		"maxVisible": 3,
	})
	c.open = true
	c.scrollOffset = 10 // beyond items
	c.recomputeFiltered()
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	// start clamped to len(filtered)=2, end=2, so no items rendered
	_ = tree
}

func TestDropdown_RenderOpenStartClampedAndMaxVisible(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":      []string{"a", "b", "c", "d"},
		"maxVisible": 2,
	})
	c.open = true
	c.scrollOffset = 1
	c.recomputeFiltered()
	// start=1, end=min(4, 1+2)=3 → items[1:3] = b,c
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	// header + 2 items = 3
	if len(tree.Root.Children) != 3 {
		t.Fatalf("children = %d, want 3", len(tree.Root.Children))
	}
}

func TestSearchTower_RenderScrollPastItems(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "a", Label: "A", Exec: "a"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller, "maxVisible": 3, "overflow": "auto"})
	c.scrollOffset = 10 // beyond items
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	_ = tree
}

func TestSearchTower_HandleEnterWithController(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "a", Label: "A", Exec: "a"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress}) // focus
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter}) {
		t.Fatal("expected enter handled")
	}
}

func TestSearchTower_HandleArrowDownBeyondEnd(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "a", Label: "A", Exec: "a"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	// A single-item list cycles back to the same item.
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown}) {
		t.Fatal("expected arrow down handled")
	}
	if c.highlighted != 0 {
		t.Fatalf("highlighted = %d, want 0 (at end)", c.highlighted)
	}
}

func TestSearchTower_HandleArrowDownWrapsToStart(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items: []SearchTowerItem{
			{ID: "a", Label: "A", Exec: "a"},
			{ID: "b", Label: "B", Exec: "b"},
		},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown}) // 0→1
	// highlighted at 1 (last item)
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown}) // 1→0
	if c.highlighted != 0 {
		t.Fatalf("highlighted = %d, want 0 after wrapping", c.highlighted)
	}
}

func TestSearchTower_HandleArrowUpWrapsToEnd(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items: []SearchTowerItem{
			{ID: "a", Label: "A", Exec: "a"},
			{ID: "b", Label: "B", Exec: "b"},
		},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowUp}) {
		t.Fatal("expected arrow up handled at top")
	}
	if c.highlighted != 1 {
		t.Fatalf("highlighted = %d, want 1 after wrapping", c.highlighted)
	}
}

func TestSearchTower_EnsureHighlightVisibleDefaultMaxVisible(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"overflow": "auto", "maxVisible": 0})
	c.items = make([]SearchTowerItem, 10)
	c.highlighted = 0
	c.scrollOffset = 0
	c.ensureHighlightVisible()
	if c.scrollOffset != 0 {
		t.Fatalf("scrollOffset = %d, want 0", c.scrollOffset)
	}
}

func TestSearchTower_EnsureHighlightVisibleScrollOffsetClampZero(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"overflow": "auto", "maxVisible": 2})
	c.items = make([]SearchTowerItem, 3)
	c.highlighted = 0
	c.scrollOffset = -5
	c.ensureHighlightVisible()
	if c.scrollOffset != 0 {
		t.Fatalf("scrollOffset = %d, want 0", c.scrollOffset)
	}
}

func TestInputViewportText_ExitEarlySmallChars(t *testing.T) {
	vs := 0
	text, _ := inputViewportText("hi", 1, &vs, RenderStyle{Width: 200})
	if text != "hi" {
		t.Fatalf("text = %q, want hi (all chars fit)", text)
	}
	if vs != 0 {
		t.Fatalf("viewStart = %d, want 0", vs)
	}
}

func TestParseBoxSpacing_SliceInt3Elements(t *testing.T) {
	_, ok := parseBoxSpacing([]int{1, 2, 3})
	if ok {
		t.Fatal("expected false for 3-element int slice")
	}
}

func TestParseBoxSpacing_SliceAny4Elements(t *testing.T) {
	result, ok := parseBoxSpacing([]any{int(3), float64(4), int(5), float64(6)})
	if !ok {
		t.Fatal("expected ok for 4-element any slice")
	}
	if result != [4]int{3, 4, 5, 6} {
		t.Fatalf("result = %v, want [3 4 5 6]", result)
	}
}
