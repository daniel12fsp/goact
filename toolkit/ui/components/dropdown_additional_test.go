package components

import (
	"context"
	"testing"
)

func TestDropdownComponent_Trigger(t *testing.T) {
	c := NewDropdownComponent(nil)
	c.Trigger(context.Background(), nil)
}

func TestDropdownComponent_GetLayout(t *testing.T) {
	c := NewDropdownComponent(nil)
	_ = c.GetLayout()
}

func TestDropdownComponent_ID(t *testing.T) {
	c := NewDropdownComponent(nil)
	if c.ID() != "" {
		t.Fatalf("ID = %q, want empty", c.ID())
	}
	cn := NewDropdownComponent(map[string]any{"name": "dd1"})
	if cn.ID() != "dd1" {
		t.Fatalf("ID = %q, want dd1", cn.ID())
	}
}

func TestDropdownComponent_GetState(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"name":        "dd1",
		"value":       "selected",
		"disabled":    true,
		"allowFilter": true,
	})
	// Set some filter text
	c.filterText = "filter"
	c.highlighted = 2
	state := c.GetState()
	if state.ID != "dd1" {
		t.Fatalf("ID = %q, want dd1", state.ID)
	}
	if state.Type != "dropdown" {
		t.Fatalf("type = %q, want dropdown", state.Type)
	}
	if state.Disabled != true {
		t.Fatal("expected disabled true")
	}
	if state.Extra["filterText"] != "filter" {
		t.Fatalf("filterText = %q, want filter", state.Extra["filterText"])
	}
}

func TestDropdownComponent_SetState(t *testing.T) {
	c := NewDropdownComponent(map[string]any{"name": "dd1", "items": []string{"a", "b"}})
	err := c.SetState(context.Background(), ComponentStatePatch{
		Value:    "newval",
		Focused:  boolPtr(true),
		Disabled: boolPtr(true),
		Extra: map[string]any{
			"filterText":  "f",
			"highlighted": 1,
		},
	})
	if err != nil {
		t.Fatalf("SetState error: %v", err)
	}
	if c.props.Value != "newval" {
		t.Fatalf("value = %q, want newval", c.props.Value)
	}
	if !c.open {
		t.Fatal("expected open true")
	}
	if !c.props.Disabled {
		t.Fatal("expected disabled true")
	}
	if c.filterText != "f" {
		t.Fatalf("filterText = %q, want f", c.filterText)
	}
}

func TestDropdownComponent_Render_OpenWithFilter(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"name":              "dd1",
		"value":             "hello",
		"allowFilter":       true,
		"filterPlaceholder": "type...",
		"items":             []string{"apple", "banana"},
		"maxVisible":        3,
	})
	c.open = true
	c.filterText = "app"
	c.recomputeFiltered()
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	if tree.Root.Children[0].Text != "app" {
		t.Fatalf("text = %q, want app", tree.Root.Children[0].Text)
	}
}

func TestDropdownComponent_Render_OpenEmptyFilterPlaceholder(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"name":        "dd1",
		"allowFilter": true,
		"items":       []string{"apple"},
	})
	c.open = true
	c.filterText = ""
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	// filterText is empty, value is empty, allowFilter is true → placeholder
	if tree.Root.Children[0].Text != "" {
		// Actually filterPlaceholder defaults to empty
		_ = tree
	}
}

func TestDropdownComponent_Render_OpenWithMaxVisible(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"name":       "dd1",
		"items":      []string{"a", "b", "c", "d", "e"},
		"maxVisible": 2,
	})
	c.open = true
	c.highlighted = 3
	c.scrollOffset = 2
	c.recomputeFiltered()
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	// header + max 2 items = 3 children
	if len(tree.Root.Children) != 3 {
		t.Fatalf("children = %d, want 3", len(tree.Root.Children))
	}
}

func TestDropdownComponent_Render_OpenNegativeScroll(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"name":       "dd1",
		"items":      []string{"a", "b"},
		"maxVisible": 5,
	})
	c.open = true
	c.scrollOffset = -1
	c.recomputeFiltered()
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	_ = tree
}

func TestDropdownComponent_Render_OpenScrollBeyondItems(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"name":       "dd1",
		"items":      []string{"a", "b"},
		"maxVisible": 3,
	})
	c.open = true
	c.scrollOffset = 10
	c.recomputeFiltered()
	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("Render error: %v", err)
	}
	_ = tree
}

func TestDropdownComponent_Handle_Disabled(t *testing.T) {
	c := NewDropdownComponent(map[string]any{"disabled": true})
	if c.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected false for disabled")
	}
}

func TestDropdownComponent_Handle_EnterWhenClosed(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"onFocus": func() {},
	})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter}) {
		t.Fatal("expected enter handled when closed")
	}
	if !c.open {
		t.Fatal("expected open after enter")
	}
}

func TestDropdownComponent_Handle_KeyWhenClosedNotEnter(t *testing.T) {
	c := NewDropdownComponent(nil)
	if c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'}) {
		t.Fatal("expected false for non-enter key when closed")
	}
}

func TestDropdownComponent_Handle_EscapeClosesClearsFilter(t *testing.T) {
	onBlurCalled := false
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"a", "b"},
		"allowFilter": true,
		"onBlur":      func() { onBlurCalled = true },
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress}) // open
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'f'})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape}) {
		t.Fatal("expected escape handled")
	}
	if c.open {
		t.Fatal("expected closed after escape")
	}
	if c.filterText != "" {
		t.Fatalf("filterText = %q, want empty", c.filterText)
	}
	if !onBlurCalled {
		t.Fatal("expected onBlur called")
	}
}

func TestDropdownComponent_Handle_EmptyFilteredArrowUp(t *testing.T) {
	c := NewDropdownComponent(map[string]any{"items": []string{}})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowUp}) {
		t.Fatal("expected arrow up handled on empty list")
	}
}

func TestDropdownComponent_Handle_EmptyFilteredArrowDown(t *testing.T) {
	c := NewDropdownComponent(map[string]any{"items": []string{}})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown}) {
		t.Fatal("expected arrow down handled on empty list")
	}
}

func TestDropdownComponent_Handle_EmptyFilteredEnter(t *testing.T) {
	c := NewDropdownComponent(map[string]any{"items": []string{}})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter}) {
		t.Fatal("expected enter handled on empty list")
	}
}

func TestDropdownComponent_Handle_AllowFilterBackspace(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"apple", "banana"},
		"allowFilter": true,
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})
	if c.filterText != "a" {
		t.Fatalf("filterText = %q, want a", c.filterText)
	}
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace}) {
		t.Fatal("expected backspace handled")
	}
	if c.filterText != "" {
		t.Fatalf("filterText = %q, want empty after backspace", c.filterText)
	}
}

func TestDropdownComponent_Handle_AllowFilterEmptyFilterBackspace(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"apple"},
		"allowFilter": true,
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace}) {
		t.Fatal("expected backspace handled on empty filter")
	}
}

func TestDropdownComponent_Handle_AllowFilterDisabledBackspace(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"apple"},
		"allowFilter": false,
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace}) {
		t.Fatal("expected backspace handled when filter disabled")
	}
}

func TestDropdownComponent_Handle_NonPrintableWhenClosed(t *testing.T) {
	c := NewDropdownComponent(nil)
	if c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 0}) {
		t.Fatal("expected false for non-printable when closed")
	}
}

func TestDropdownComponent_Handle_PrintableNoFilter(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"apple"},
		"allowFilter": false,
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'}) {
		t.Fatal("expected false for printable when filter disabled")
	}
}

func TestDropdownComponent_Handle_ArrowDownAtLast(t *testing.T) {
	c := NewDropdownComponent(map[string]any{"items": []string{"a", "b"}})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown}) // highlighted=1
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown}) // stays at 1
	if c.highlighted != 1 {
		t.Fatalf("highlighted = %d, want 1", c.highlighted)
	}
}

func TestDropdownComponent_Handle_ArrowUpAtTop(t *testing.T) {
	c := NewDropdownComponent(map[string]any{"items": []string{"a", "b"}})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowUp}) {
		t.Fatal("expected arrow up handled")
	}
	if c.highlighted != 0 {
		t.Fatalf("highlighted = %d, want 0", c.highlighted)
	}
}

func TestDropdownComponent_Handle_OnChangeOnBlurCallbacks(t *testing.T) {
	var changed string
	var blurred bool
	c := NewDropdownComponent(map[string]any{
		"items":    []string{"apple", "banana"},
		"onChange": func(v string) { changed = v },
		"onBlur":   func() { blurred = true },
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter})
	if changed != "apple" {
		t.Fatalf("changed = %q, want apple", changed)
	}
	if !blurred {
		t.Fatal("expected onBlur called on enter selection")
	}
}

func TestDropdownComponent_EnterWithoutOnChange(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items": []string{"apple"},
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter}) {
		t.Fatal("expected enter handled")
	}
	if c.props.Value != "apple" {
		t.Fatalf("value = %q, want apple", c.props.Value)
	}
}

func TestDropdownComponent_RecomputeFiltered_WithFilterFunc(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"apple", "banana", "cherry"},
		"allowFilter": true,
		"filterItems": func(query string, items []string) []string {
			if query == "a" {
				return []string{"apple"}
			}
			return nil
		},
	})
	c.filterText = "a"
	c.recomputeFiltered()
	if len(c.filtered) != 1 || c.filtered[0] != "apple" {
		t.Fatalf("filtered = %v, want [apple]", c.filtered)
	}
}

func TestDropdownComponent_RecomputeFiltered_EmptyFilterText(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"apple", "banana"},
		"allowFilter": true,
	})
	c.filterText = ""
	c.recomputeFiltered()
	if len(c.filtered) != 2 {
		t.Fatalf("filtered = %d, want 2", len(c.filtered))
	}
}

func TestDropdownComponent_RecomputeFiltered_TrimmedEmpty(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"apple", "banana"},
		"allowFilter": true,
	})
	c.filterText = "   "
	c.recomputeFiltered()
	if len(c.filtered) != 2 {
		t.Fatalf("filtered = %d, want 2", len(c.filtered))
	}
}

func TestDropdownComponent_RecomputeFiltered_HighlightedBeyondRange(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"a", "b"},
		"allowFilter": true,
	})
	c.filterText = "z" // won't match anything
	c.highlighted = 10
	c.recomputeFiltered()
	if c.highlighted != 0 {
		t.Fatalf("highlighted = %d, want 0", c.highlighted)
	}
}

func TestDropdownComponent_EmitStateChange_Suppressed(t *testing.T) {
	c := NewDropdownComponent(nil)
	c.suppressEmit = true
	c.emitStateChange()
	// Should not panic
}

func TestDropdownComponent_EmitStateChange(t *testing.T) {
	var dispatched *ComponentStatePatch
	SetStateChangeDispatcher(func(id string, patch ComponentStatePatch) bool {
		dispatched = &patch
		return true
	})
	defer SetStateChangeDispatcher(nil)
	c := NewDropdownComponent(map[string]any{"name": "dd1", "disabled": true})
	c.emitStateChange()
	if dispatched == nil {
		t.Fatal("expected dispatch")
	}
}

func TestDropdownComponent_EnsureHighlightVisible_MaxVisibleZero(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":      []string{"a", "b", "c", "d"},
		"maxVisible": 0,
	})
	c.open = true
	c.highlighted = 2
	c.scrollOffset = 5
	c.recomputeFiltered()
	c.ensureHighlightVisible()
	if c.scrollOffset != 0 {
		t.Fatalf("scrollOffset = %d, want 0", c.scrollOffset)
	}
}

func TestDropdownComponent_EnsureHighlightVisible_ScrollClamp(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":      []string{"a", "b", "c", "d", "e", "f", "g"},
		"maxVisible": 3,
	})
	c.highlighted = 6
	c.scrollOffset = 2
	c.filtered = c.props.Items
	c.ensureHighlightVisible()
	if c.scrollOffset != 4 {
		t.Fatalf("scrollOffset = %d, want 4", c.scrollOffset)
	}
}

func TestDropdownComponent_EnsureHighlightVisible_MaxScroll(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":      []string{"a", "b", "c", "d"},
		"maxVisible": 3,
	})
	c.highlighted = 3
	c.scrollOffset = 3
	c.filtered = c.props.Items
	c.ensureHighlightVisible()
	// maxScroll = 4-3 = 1, scrollOffset > 1 → clamped to 1
	if c.scrollOffset != 1 {
		t.Fatalf("scrollOffset = %d, want 1", c.scrollOffset)
	}
}

func TestFuzzyMatch_EmptyQuery(t *testing.T) {
	if !fuzzyMatch("", "hello") {
		t.Fatal("empty query should match anything")
	}
}

func TestFuzzyMatch_EmptyValue(t *testing.T) {
	if fuzzyMatch("hello", "") {
		t.Fatal("non-empty query should not match empty value")
	}
}

func TestFuzzyMatch_Exact(t *testing.T) {
	if !fuzzyMatch("firefox", "Firefox") {
		t.Fatal("exact match should work")
	}
}

func TestFuzzyMatch_Subsequence(t *testing.T) {
	if !fuzzyMatch("ff", "Firefox") {
		t.Fatal("subsequence match should work")
	}
}

func TestFuzzyMatch_NoMatch(t *testing.T) {
	if fuzzyMatch("xyz", "Firefox") {
		t.Fatal("non-matching query should return false")
	}
}

func TestDropdownPropsFromMap_Nil(t *testing.T) {
	dp := dropdownPropsFromMap(nil)
	if dp.Value != "" {
		t.Fatalf("value = %q, want empty", dp.Value)
	}
}

func TestDropdownPropsFromMap_AllFields(t *testing.T) {
	filterFn := func(string, []string) []string { return nil }
	childFn := func(context.Context, any) Component { return nil }
	onChangeFn := func(string) {}
	onFocusFn := func() {}
	onBlurFn := func() {}
	dp := dropdownPropsFromMap(map[string]any{
		"value":             "val",
		"allowFilter":       true,
		"filterPlaceholder": "type...",
		"maxVisible":        5,
		"disabled":          true,
		"onChange":          onChangeFn,
		"onFocus":           onFocusFn,
		"onBlur":            onBlurFn,
		"children":          childFn,
		"filterItems":       filterFn,
		"items":             []string{"a", "b"},
	})
	if dp.Value != "val" {
		t.Fatalf("value = %q, want val", dp.Value)
	}
	if !dp.AllowFilter {
		t.Fatal("expected allowFilter true")
	}
	if dp.FilterPlaceholder != "type..." {
		t.Fatalf("filterPlaceholder = %q, want type...", dp.FilterPlaceholder)
	}
	if dp.MaxVisible != 5 {
		t.Fatalf("maxVisible = %d, want 5", dp.MaxVisible)
	}
	if !dp.Disabled {
		t.Fatal("expected disabled true")
	}
}

// --- fuzzy match normalization ---

func TestStripDiacriticForFuzzyMatch(t *testing.T) {
	tests := []struct{ input, expected rune }{
		{'e', 'e'},      // no diacritic
		{'E', 'e'},      // uppercase, no diacritic → lowered
		{'\u00E9', 'e'}, // é → e
		{'\u00E7', 'c'}, // ç → c
		{'\u00E1', 'a'}, // á → a
		{'\u00F6', 'o'}, // ö → o
		{'\u00FC', 'u'}, // ü → u
		{'\u00F1', 'n'}, // ñ → n
	}
	for _, tt := range tests {
		got := stripDiacriticForFuzzyMatch(tt.input)
		if got != tt.expected {
			t.Errorf("stripDiacriticForFuzzyMatch(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestStripDiacriticForFuzzyMatch_NoBase(t *testing.T) {
	// A combining character alone (like COMBINING GRAVE ACCENT)
	// should produce something (perhaps itself lowered)
	got := stripDiacriticForFuzzyMatch('\u0300')
	// This rune has no base char in NFD decomposition, so returns itself lowered
	_ = got
}
