package sample

import (
	"testing"

	"toolkit/core"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/render"
)

func TestSampleInput_OnEventMirrorsText(t *testing.T) {
	s := NewSampleInput(SampleInputProps{Placeholder: "enter text"})

	// Initially label is empty.
	if got := s.LabelSignal().Get(); got != "" {
		t.Errorf("initial label = %q, want %q", got, "")
	}

	// Simulate typing: apply events to the binding, then dispatch EventChange.
	applyAndChange := func(r rune) {
		evt := core.Event{
			Type: core.EventKeyDown,
			Data: input.KeyEvent{Rune: r},
		}
		s.Binding().ApplyEvent(evt)
		s.HandleEvent(core.Event{Type: core.EventChange})
	}

	applyAndChange('h')
	if got := s.LabelSignal().Get(); got != "h" {
		t.Errorf("after typing 'h', label = %q, want %q", got, "h")
	}

	applyAndChange('i')
	if got := s.LabelSignal().Get(); got != "hi" {
		t.Errorf("after typing 'i', label = %q, want %q", got, "hi")
	}
}

func TestSampleInput_NonChangeEventsIgnored(t *testing.T) {
	s := NewSampleInput(SampleInputProps{})

	s.LabelSignal().Set("should not change")

	// Non-change events should not modify the label.
	s.HandleEvent(core.Event{Type: core.EventClick, Data: "whatever"})
	s.HandleEvent(core.Event{Type: core.EventKeyDown, Data: input.KeyEvent{Rune: 'x'}})
	s.HandleEvent(core.Event{Type: core.EventFocus})

	if got := s.LabelSignal().Get(); got != "should not change" {
		t.Errorf("label changed to %q after non-change events", got)
	}
}

func TestSampleInput_BackspaceUpdatesLabel(t *testing.T) {
	s := NewSampleInput(SampleInputProps{})

	// First insert text.
	s.Binding().ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: input.KeyEvent{Rune: 'a'},
	})
	s.Binding().ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: input.KeyEvent{Rune: 'b'},
	})
	s.HandleEvent(core.Event{Type: core.EventChange})
	if got := s.LabelSignal().Get(); got != "ab" {
		t.Errorf("after typing 'ab', label = %q, want %q", got, "ab")
	}

	// Backspace.
	s.Binding().ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: input.KeyEvent{Key: "Backspace"},
	})
	s.HandleEvent(core.Event{Type: core.EventChange})
	if got := s.LabelSignal().Get(); got != "a" {
		t.Errorf("after backspace, label = %q, want %q", got, "a")
	}
}

func TestSampleInput_RenderContainsInputField(t *testing.T) {
	s := NewSampleInput(SampleInputProps{Placeholder: "type here"})
	node := s.Render()

	// Root should be a flex column.
	if node.Kind != flex.KindCol {
		t.Errorf("root node kind = %v, want %v", node.Kind, flex.KindCol)
	}

	// First child should be an InputField.
	if len(node.Children) < 1 {
		t.Fatal("expected at least 1 child")
	}
	inputChild := &node.Children[0]
	if inputChild.Kind != dsl.KindInputField {
		t.Errorf("first child kind = %v, want %v", inputChild.Kind, dsl.KindInputField)
	}
	if got := string(inputChild.Actions["placeholder"]); got != "type here" {
		t.Errorf("placeholder = %q, want %q", got, "type here")
	}
}

func TestSampleInput_RenderShowsMirroredLabel(t *testing.T) {
	s := NewSampleInput(SampleInputProps{})

	// Insert text and dispatch change.
	s.Binding().ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: input.KeyEvent{Rune: 'x'},
	})
	s.HandleEvent(core.Event{Type: core.EventChange})

	// Re-render and verify the label text shows 'x'.
	node := s.Render()
	labelText := findInputLabel(node)
	if labelText == nil {
		t.Fatal("expected a label text node in the render tree")
	}
	if got := string(labelText.Actions["content"]); got != "x" {
		t.Errorf("label content = %q, want %q", got, "x")
	}
}

func TestSampleInput_HandleEventImplementsTarget(t *testing.T) {
	s := NewSampleInput(SampleInputProps{})
	var _ core.Target = s
}

// findInputLabel walks the render tree to find the label text node
// (the second child of the column, which is a KindText node).
func findInputLabel(node render.RenderNode) *render.RenderNode {
	for i := range node.Children {
		child := &node.Children[i]
		if child.Kind == render.KindText {
			return child
		}
	}
	return nil
}
