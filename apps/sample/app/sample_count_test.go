package app

import (
	"testing"

	"toolkit/core"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/render"
)

func TestSampleCount_IncrementUpdatesLabel(t *testing.T) {
	s := NewSampleCount()

	// Initially count is 0.
	node := s.Render()
	labelText := findCountLabel(node)
	if labelText == nil {
		t.Fatal("expected a count label text node in the render tree")
	}
	if got := string(labelText.Actions["content"]); got != "0" {
		t.Errorf("initial label content = %q, want %q", got, "0")
	}

	// Trigger increment.
	s.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:increment",
	})

	// Re-render and check updated label.
	node = s.Render()
	labelText = findCountLabel(node)
	if labelText == nil {
		t.Fatal("expected a count label text node after increment")
	}
	if got := string(labelText.Actions["content"]); got != "1" {
		t.Errorf("after increment, label content = %q, want %q", got, "1")
	}
}

func TestSampleCount_DecrementUpdatesLabel(t *testing.T) {
	s := NewSampleCount()

	// Start at 0, then increment to 1 first.
	s.count.Set(1)

	// Verify initial state.
	node := s.Render()
	labelText := findCountLabel(node)
	if labelText == nil {
		t.Fatal("expected a count label text node")
	}
	if got := string(labelText.Actions["content"]); got != "1" {
		t.Errorf("initial label content = %q, want %q", got, "1")
	}

	// Trigger decrement.
	s.OnEvent(core.Event{
		Type: core.EventClick,
		Data: "sample:decrement",
	})

	// Re-render and check updated label.
	node = s.Render()
	labelText = findCountLabel(node)
	if labelText == nil {
		t.Fatal("expected a count label text node after decrement")
	}
	if got := string(labelText.Actions["content"]); got != "0" {
		t.Errorf("after decrement, label content = %q, want %q", got, "0")
	}
}

func TestSampleCount_StylesAndStructure(t *testing.T) {
	s := NewSampleCount()
	_ = s.Render()

	// Verify +1 button has red background.
	plusStyle := dsl.StyleFor(s.plusBtn)
	r, g, b, _ := plusStyle.Background.RGBA()
	if r != 255 || g != 0 || b != 0 {
		t.Errorf("+1 button background = rgba(%d,%d,%d,?), want rgba(255,0,0,?)", r, g, b)
	}

	// Verify -1 button has blue background.
	minusStyle := dsl.StyleFor(s.minusBtn)
	r, g, b, _ = minusStyle.Background.RGBA()
	if r != 0 || g != 0 || b != 255 {
		t.Errorf("-1 button background = rgba(%d,%d,%d,?), want rgba(0,0,255,?)", r, g, b)
	}

	// Verify the label is wrapped in a KindView (which triggers border drawing).
	if s.labelView.Kind != render.KindView {
		t.Errorf("label wrapper kind = %v, want %v", s.labelView.Kind, render.KindView)
	}

	// Verify the label view has a text child with the count.
	if len(s.labelView.Children) != 1 {
		t.Fatalf("label view has %d children, want 1", len(s.labelView.Children))
	}
	if s.labelView.Children[0].Kind != render.KindText {
		t.Errorf("label child kind = %v, want %v", s.labelView.Children[0].Kind, render.KindText)
	}
}

func TestSampleCount_FlexRowStructure(t *testing.T) {
	s := NewSampleCount()
	node := s.Render()

	// Root should be a centered flex row.
	if node.Kind != flex.KindRow {
		t.Errorf("root node kind = %v, want %v", node.Kind, flex.KindRow)
	}
	container := flex.ContainerFor(&node)
	if container.JustifyContent != flex.JustifyCenter || container.AlignItems != flex.AlignItemsCenter {
		t.Errorf("root alignment = justify %v align %v, want center/center", container.JustifyContent, container.AlignItems)
	}

	// Row should have exactly 3 children.
	if len(node.Children) != 3 {
		t.Fatalf("row has %d children, want 3", len(node.Children))
	}

	// First child: +1 button.
	plusChild := &node.Children[0]
	if plusChild.Kind != dsl.KindButton {
		t.Errorf("first child kind = %v, want %v", plusChild.Kind, dsl.KindButton)
	}
	if got := string(plusChild.Actions["label"]); got != "+1" {
		t.Errorf("+1 button label = %q, want %q", got, "+1")
	}
	if got := string(plusChild.EventActions["click"]); got != "sample:increment" {
		t.Errorf("+1 button click action = %q, want %q", got, "sample:increment")
	}

	// Second child: bordered label (View wrapper).
	labelChild := &node.Children[1]
	if labelChild.Kind != render.KindView {
		t.Errorf("label wrapper kind = %v, want %v", labelChild.Kind, render.KindView)
	}

	// Third child: -1 button.
	minusChild := &node.Children[2]
	if minusChild.Kind != dsl.KindButton {
		t.Errorf("third child kind = %v, want %v", minusChild.Kind, dsl.KindButton)
	}
	if got := string(minusChild.Actions["label"]); got != "-1" {
		t.Errorf("-1 button label = %q, want %q", got, "-1")
	}
	if got := string(minusChild.EventActions["click"]); got != "sample:decrement" {
		t.Errorf("-1 button click action = %q, want %q", got, "sample:decrement")
	}
}

func TestSampleCount_HandleEventRoutesByAction(t *testing.T) {
	s := NewSampleCount()

	// Test that unknown actions are silently ignored.
	prev := s.count.Get()
	s.HandleEvent(core.Event{
		Type: core.EventClick,
		Data: "unknown:action",
	})
	if s.count.Get() != prev {
		t.Errorf("unknown action changed count from %d to %d", prev, s.count.Get())
	}

	// Non-click events are ignored.
	prev = s.count.Get()
	s.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: "sample:increment",
	})
	if s.count.Get() != prev {
		t.Errorf("non-click event changed count from %d to %d", prev, s.count.Get())
	}
}

func TestSampleCount_HandleEventImplementsTarget(t *testing.T) {
	s := NewSampleCount()
	var _ core.Target = s
}

// findCountLabel walks the render tree to find the count label text node.
// It looks for a KindText node whose parent is a KindView inside the flex row.
func findCountLabel(node render.RenderNode) *render.RenderNode {
	for i := range node.Children {
		child := &node.Children[i]
		if child.Kind == render.KindView && len(child.Children) > 0 {
			text := &child.Children[0]
			if text.Kind == render.KindText {
				return text
			}
		}
	}
	return nil
}
