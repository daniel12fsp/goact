package components

import (
	"context"
	"testing"
)

func TestDropdown_ClickToggleOpenClose(t *testing.T) {
	c := NewDropdownComponent(nil)

	if !c.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected first click handled")
	}
	if !c.open {
		t.Fatal("expected open=true after first click")
	}

	if !c.Handle(context.Background(), Event{Type: EventButtonPress}) {
		t.Fatal("expected second click handled")
	}
	if c.open {
		t.Fatal("expected open=false after second click")
	}
}

func TestDropdown_ArrowKeysMoveHighlight(t *testing.T) {
	c := NewDropdownComponent(map[string]any{"items": []string{"one", "two", "three"}})
	c.Handle(context.Background(), Event{Type: EventButtonPress})

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown})
	if c.highlighted != 2 {
		t.Fatalf("highlighted = %d, want 2", c.highlighted)
	}

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowUp})
	if c.highlighted != 1 {
		t.Fatalf("highlighted = %d, want 1", c.highlighted)
	}
}

func TestDropdown_EnterSelectsHighlightedAndCloses(t *testing.T) {
	selected := ""
	c := NewDropdownComponent(map[string]any{
		"items":    []string{"one", "two", "three"},
		"onChange": func(v string) { selected = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter})

	if !handled {
		t.Fatal("expected enter handled")
	}
	if selected != "two" {
		t.Fatalf("selected = %q, want two", selected)
	}
	if c.open {
		t.Fatal("expected dropdown closed after selection")
	}
}

func TestDropdown_EscapeClosesWithoutSelection(t *testing.T) {
	called := false
	c := NewDropdownComponent(map[string]any{
		"items":    []string{"one", "two"},
		"onChange": func(string) { called = true },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape})

	if !handled {
		t.Fatal("expected escape handled")
	}
	if c.open {
		t.Fatal("expected dropdown closed")
	}
	if called {
		t.Fatal("expected no selection callback")
	}
}

func TestDropdown_FilterUsesFuzzyWhenAllowFilter(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":       []string{"firefox", "code", "alacritty"},
		"allowFilter": true,
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'f'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'f'})

	if len(c.filtered) != 1 {
		t.Fatalf("filtered len = %d, want 1", len(c.filtered))
	}
	if c.filtered[0] != "firefox" {
		t.Fatalf("filtered[0] = %q, want firefox", c.filtered[0])
	}
}

func TestDropdown_MaxVisibleAppliesScrollableBehavior(t *testing.T) {
	c := NewDropdownComponent(map[string]any{
		"items":      []string{"a", "b", "c", "d"},
		"maxVisible": 2,
	})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymArrowDown})

	if c.highlighted != 3 {
		t.Fatalf("highlighted = %d, want 3", c.highlighted)
	}
	if c.scrollOffset == 0 {
		t.Fatalf("scrollOffset = %d, want > 0", c.scrollOffset)
	}

	tree, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if tree == nil || tree.Root == nil {
		t.Fatal("expected tree root")
	}
	if len(tree.Root.Children) != 3 {
		t.Fatalf("children len = %d, want 3 (header + 2 options)", len(tree.Root.Children))
	}
	if tree.Root.Children[2].Text != "> d" {
		t.Fatalf("last rendered option = %q, want highlighted d", tree.Root.Children[2].Text)
	}
}
