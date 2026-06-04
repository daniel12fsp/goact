package app

import (
	"testing"

	"toolkit/component"
	"toolkit/core"
	"toolkit/cursor"
	"toolkit/dsl"
	"toolkit/flex"
	"toolkit/styles"
)

func TestSampleInput_OnEventMirrorsText(t *testing.T) {
	s := NewSampleInput(SampleInputProps{Placeholder: "enter text"})

	// Initially label is empty.
	if got := s.label.Get(); got != "" {
		t.Errorf("initial label = %q, want %q", got, "")
	}

	// Simulate typing: apply events to the binding, then dispatch EventChange.
	applyAndChange := func(r rune) {
		evt := core.Event{
			Type: core.EventKeyDown,
			Data: core.KeyEventData{Rune: r},
		}
		s.binding.ApplyEvent(evt)
		s.OnEvent(core.Event{Type: core.EventChange})
	}

	applyAndChange('h')
	if got := s.label.Get(); got != "h" {
		t.Errorf("after typing 'h', label = %q, want %q", got, "h")
	}

	applyAndChange('i')
	if got := s.label.Get(); got != "hi" {
		t.Errorf("after typing 'i', label = %q, want %q", got, "hi")
	}
}

func TestSampleInput_NonChangeEventsIgnored(t *testing.T) {
	s := NewSampleInput(SampleInputProps{})

	s.label.Set("should not change")

	// Non-change events should not modify the label.
	s.OnEvent(core.Event{Type: core.EventClick, Data: "whatever"})
	s.OnEvent(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: 'x'}})
	s.OnEvent(core.Event{Type: core.EventFocus})

	if got := s.label.Get(); got != "should not change" {
		t.Errorf("label changed to %q after non-change events", got)
	}
}

func TestSampleInput_BackspaceUpdatesLabel(t *testing.T) {
	s := NewSampleInput(SampleInputProps{})

	// First insert text.
	s.binding.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'a'},
	})
	s.binding.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'b'},
	})
	s.OnEvent(core.Event{Type: core.EventChange})
	if got := s.label.Get(); got != "ab" {
		t.Errorf("after typing 'ab', label = %q, want %q", got, "ab")
	}

	// Backspace.
	s.binding.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "Backspace"},
	})
	s.OnEvent(core.Event{Type: core.EventChange})
	if got := s.label.Get(); got != "a" {
		t.Errorf("after backspace, label = %q, want %q", got, "a")
	}
}

func TestSampleInput_RenderContainsInputField(t *testing.T) {
	s := NewSampleInput(SampleInputProps{Placeholder: "type here"})
	node := s.Render(component.Context{})

	// Root should be a centered flex column.
	if node.Kind != flex.KindCol {
		t.Errorf("root node kind = %v, want %v", node.Kind, flex.KindCol)
	}
	container := flex.ContainerFor(&node)
	if container.JustifyContent != flex.JustifyCenter || container.AlignItems != flex.AlignItemsCenter {
		t.Errorf("root alignment = justify %v align %v, want center/center", container.JustifyContent, container.AlignItems)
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

func TestSampleInput_RenderUsesPolishedInputStyle(t *testing.T) {
	s := NewSampleInput(SampleInputProps{})

	node := s.Render(component.Context{})
	if len(node.Children) < 1 {
		t.Fatal("expected input child")
	}
	inputNode := &node.Children[0]
	if inputNode.CursorShape != cursor.Text {
		t.Errorf("cursor = %v, want text", inputNode.CursorShape)
	}
	rs, ok := styles.DefaultRegistry().Resolve(inputNode.Style)
	if !ok {
		t.Fatal("input style did not resolve")
	}
	if rs.Radius != 7 || rs.Border.Width != 1 {
		t.Errorf("input style = %+v, want 7px radius and 1px border", rs.Descriptor)
	}
	hover, ok := styles.DefaultRegistry().Resolve(inputNode.HoverStyle)
	if !ok {
		t.Fatal("hover input style did not resolve")
	}
	if hover.Border.Width != 1 {
		t.Errorf("hover border width = %v, want 1", hover.Border.Width)
	}
	focus, ok := styles.DefaultRegistry().Resolve(inputNode.FocusedStyle)
	if !ok {
		t.Fatal("focused input style did not resolve")
	}
	_, g, _, _ := focus.Border.Color.RGBA()
	if focus.Border.Width != 2 || g != 212 {
		t.Errorf("focused border = %+v, want teal 2px", focus.Border)
	}
}

func TestSampleInput_HandleEventImplementsTarget(t *testing.T) {
	s := NewSampleInput(SampleInputProps{})
	var _ core.Target = s
}

func TestSampleInput_CtrlASelectAllRendersSelection(t *testing.T) {
	s := NewSampleInput(SampleInputProps{Placeholder: "type"})

	// Type "hello".
	for _, r := range "hello" {
		s.binding.ApplyEvent(core.Event{
			Type: core.EventKeyDown,
			Data: core.KeyEventData{Rune: r},
		})
	}
	s.OnEvent(core.Event{Type: core.EventChange})

	// Ctrl+A: select all.
	s.binding.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 'a', Modifiers: core.CtrlMask},
	})

	node := s.Render(component.Context{})
	if len(node.Children) < 1 {
		t.Fatal("expected at least 1 child")
	}
	inputNode := &node.Children[0]
	if inputNode.SelectionStart != 0 || inputNode.SelectionEnd != 5 {
		t.Errorf("selection = (%d,%d), want (0,5)", inputNode.SelectionStart, inputNode.SelectionEnd)
	}
}

func TestSampleInput_ShiftArrowExtendsSelection(t *testing.T) {
	s := NewSampleInput(SampleInputProps{})

	// Type "hello".
	for _, r := range "hello" {
		s.binding.ApplyEvent(core.Event{
			Type: core.EventKeyDown,
			Data: core.KeyEventData{Rune: r},
		})
	}
	s.OnEvent(core.Event{Type: core.EventChange})

	// Shift+ArrowLeft once from end: extends selection (4,5).
	s.binding.ApplyEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowLeft", Modifiers: core.ShiftMask},
	})

	node := s.Render(component.Context{})
	if len(node.Children) < 1 {
		t.Fatal("expected at least 1 child")
	}
	inputNode := &node.Children[0]
	if inputNode.SelectionStart != 4 || inputNode.SelectionEnd != 5 {
		t.Errorf("selection = (%d,%d), want (4,5)", inputNode.SelectionStart, inputNode.SelectionEnd)
	}
	if inputNode.CursorPos != 4 {
		t.Errorf("cursor = %d, want 4", inputNode.CursorPos)
	}
}
