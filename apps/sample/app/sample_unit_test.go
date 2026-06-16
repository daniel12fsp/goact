package app_test

import (
	"testing"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/ui"
)

// ── SampleCount ──

func TestSampleCount_New(t *testing.T) {
	t.Parallel()
	c := sampleapp.NewSampleCount()
	if c == nil {
		t.Fatal("NewSampleCount returned nil")
	}
	if c.Count == nil {
		t.Fatal("Count field is nil")
	}
	if c.Count.Get() != 0 {
		t.Errorf("initial count = %d, want 0", c.Count.Get())
	}
}

func TestSampleCount_CountSignal(t *testing.T) {
	t.Parallel()
	c := sampleapp.NewSampleCount()
	c.Count.Set(5)
	if c.Count.Get() != 5 {
		t.Errorf("count = %d, want 5", c.Count.Get())
	}
}

func TestSampleCount_Render_Default(t *testing.T) {
	t.Parallel()
	c := sampleapp.NewSampleCount()
	node := c.Render(nil)

	if node.Kind != ui.KindRow {
		t.Errorf("expected KindRow, got %v", node.Kind)
	}
	// Row should have: -1 button, display view, +1 button
	if len(node.Children) != 3 {
		t.Fatalf("expected 3 children, got %d", len(node.Children))
	}

	// First child: "-1" button
	btn1 := node.Children[0].(*ui.Node)
	if btn1.Kind != ui.KindButton {
		t.Errorf("expected KindButton for -1, got %v", btn1.Kind)
	}
	if bp, ok := btn1.Props.(*ui.ButtonProps); ok {
		if bp.Label != "-1" {
			t.Errorf("button label = %q, want %q", bp.Label, "-1")
		}
	}

	// Second child: display view with text "0"
	displayView := node.Children[1].(*ui.Node)
	if displayView.Kind != ui.KindView {
		t.Errorf("expected KindView for display, got %v", displayView.Kind)
	}
	if len(displayView.Children) != 1 {
		t.Fatalf("expected 1 child in display, got %d", len(displayView.Children))
	}
	textNode := displayView.Children[0].(*ui.Node)
	if textNode.Kind != ui.KindText {
		t.Errorf("expected KindText for count, got %v", textNode.Kind)
	}
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "0" {
			t.Errorf("count text = %q, want %q", tp.Content, "0")
		}
	}

	// Third child: "+1" button
	btn2 := node.Children[2].(*ui.Node)
	if btn2.Kind != ui.KindButton {
		t.Errorf("expected KindButton for +1, got %v", btn2.Kind)
	}
	if bp, ok := btn2.Props.(*ui.ButtonProps); ok {
		if bp.Label != "+1" {
			t.Errorf("button label = %q, want %q", bp.Label, "+1")
		}
	}
}

func TestSampleCount_Render_AfterSet(t *testing.T) {
	t.Parallel()
	c := sampleapp.NewSampleCount()
	c.Count.Set(7)
	node := c.Render(nil)

	displayView := node.Children[1].(*ui.Node)
	textNode := displayView.Children[0].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "7" {
			t.Errorf("count text = %q, want %q", tp.Content, "7")
		}
	}
}


