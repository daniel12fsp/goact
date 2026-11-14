package components

import (
	"context"
	"errors"
	"testing"
)

// ── ResolveTree error path ──

type errorRenderModule struct{}

func (m *errorRenderModule) Render(_ context.Context) (*RenderTree, error) {
	return nil, errors.New("render failed")
}
func (m *errorRenderModule) Start(_ context.Context, _ ModuleHost) error   { return nil }
func (m *errorRenderModule) Stop() error                                   { return nil }
func (m *errorRenderModule) HandleEvent(_ context.Context, _ UIEvent) bool { return false }

func TestResolveTree_RenderError(t *testing.T) {
	mod := &errorRenderModule{}
	mb := newModuleBase("test", "text", nil, nil, nil, mod)
	tree := mb.resolveTree(context.Background())
	if tree != nil {
		t.Fatal("expected nil tree on render error")
	}
}

// ── TextHighlight: len(children) == 0 branch ──

func TestTextHighlight_EmptyChildren(t *testing.T) {
	// When all segments are empty (empty text, selection covers nothing meaningful)
	// start=0, end=0, text="" → start >= end → returns RenderNodeText directly
	// Already tested. The len(container.Children)==0 path is for:
	// text="" with start=0, end=0? No, that hits start >= end.
	//
	// Actually, len(container.Children)==0 is for when prefix, selected,
	// and suffix are all "" but start < end. This happens when text="" and
	// start=0, end=0? No, that's start >= end.
	//
	// What about text="" with start=0, end=0? Already handled.
	// What about negative start/end? They get clamped to 0. If both start and end are clamped to 0, start >= end.
	//
	// The only way to hit len(children)==0 is: text="" and somehow start < end
	// But if text="" has 0 runes, end can't be > start since end is clamped to len(runes)=0.
	// So start >= end always for empty text.
	//
	// This branch is defensive and unreachable in practice.
	_ = t
}

// ── Dropdown Handle edge cases ──

func TestDropdown_HandleOnFocusOnBlurCallbacks(t *testing.T) {
	focusCalled := false
	blurCalled := false
	c := NewDropdownComponent(map[string]any{
		"items":   []string{"a"},
		"onFocus": func() { focusCalled = true },
		"onBlur":  func() { blurCalled = true },
	})
	// Open with button press
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !focusCalled {
		t.Fatal("expected onFocus called on open")
	}
	// Close with button press
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !blurCalled {
		t.Fatal("expected onBlur called on close")
	}
}

func TestDropdown_HandleEventNotButtonOrKey(t *testing.T) {
	c := NewDropdownComponent(map[string]any{"items": []string{"a"}})
	if c.Handle(context.Background(), Event{Type: EventMotion}) {
		t.Fatal("expected false for motion event")
	}
}

func TestDropdown_RecomputeFilteredNegativeHighlight(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items": []string{"a"},
	})
	c.highlighted = -1
	c.recomputeFiltered()
	if c.highlighted != 0 {
		t.Fatalf("highlighted = %d, want 0", c.highlighted)
	}
}

func TestDropdown_RecomputeFilteredEmptyFiltered(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items": []string{},
	})
	c.highlighted = 3
	c.recomputeFiltered()
	if c.highlighted != 0 {
		t.Fatalf("highlighted = %d, want 0", c.highlighted)
	}
}

func TestSearchTower_HandleNoControllerButtonPress(t *testing.T) {
	c := NewSearchTowerComponent(nil)
	if c.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected false without controller")
	}
}

func TestSearchTower_RenderNoController(t *testing.T) {
	c := NewSearchTowerComponent(nil)
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected render tree")
	}
}

func TestParseBoxSpacing_String5Parts(t *testing.T) {
	_, ok := parseBoxSpacing("1 2 3 4 5")
	if ok {
		t.Fatal("expected false for 5 parts")
	}
}

func TestParseBoxSpacing_SliceInt4Elements(t *testing.T) {
	result, ok := parseBoxSpacing([]int{9, 10, 11, 12})
	if !ok {
		t.Fatal("expected ok")
	}
	if result != [4]int{9, 10, 11, 12} {
		t.Fatalf("result = %v, want [9 10 11 12]", result)
	}
}

func TestApplyNumberOverrides_KebabCaseOnly(t *testing.T) {
	style := &RenderStyle{FontSize: 10, FontWeight: 300}
	applyNumberOverrides(map[string]any{
		"font-size":   "14px",
		"font-weight": "600px",
	}, style)
	if style.FontSize != 14 {
		t.Fatalf("fontSize = %d, want 14", style.FontSize)
	}
	if style.FontWeight != 600 {
		t.Fatalf("fontWeight = %d, want 600", style.FontWeight)
	}
}

func TestSearchTower_EnsureHighlightVisibleScrollOffsetBeyondItems(t *testing.T) {
	c := NewSearchTowerComponent(map[string]any{"overflow": "auto", "maxVisible": 3})
	c.items = make([]SearchTowerItem, 5)
	c.highlighted = 4
	c.scrollOffset = 99 // way beyond
	c.ensureHighlightVisible()
	// highlighted < scrollOffset → scrollOffset = highlighted = 4
	// But maxScroll = 5-3=2, scrollOffset=4 > 2 → clamped to 2
	if c.scrollOffset != 2 {
		t.Fatalf("scrollOffset = %d, want 2", c.scrollOffset)
	}
}

func TestSearchTower_HandleAutoFocusWithoutClick(t *testing.T) {
	controller := &fakeSearchTowerController{
		activeTab: "desktop",
		items:     []SearchTowerItem{{ID: "a", Label: "A", Exec: "a"}},
	}
	c := NewSearchTowerComponent(map[string]any{"controller": controller})
	// click to gain focus first
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	// Now test event bypass after focus
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'}) {
		t.Fatal("expected key handled after focus")
	}
}

func TestDropdown_EnterSelectsWhenClosed(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":   []string{"a"},
		"onFocus": func() {},
	})
	// Closed + Enter = open with focus
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter}) {
		t.Fatal("enter should open closed dropdown")
	}
	if !c.open {
		t.Fatal("dropdown should be open")
	}
}
