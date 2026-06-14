package components

import (
	"testing"

	"toolkit/core"
	"toolkit/ui"
)

func TestInputDefaultStylesRender(t *testing.T) {
	in := NewInput(InputConfig{Placeholder: "search"})
	node := in.Render(nil)
	if node == nil || node.Kind != ui.KindCol {
		t.Fatalf("input root kind = %v, want col", node.Kind)
	}
	if len(node.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(node.Children))
	}
	field := node.Children[0].(*ui.Node)
	props := field.Props.(*ui.InputProps)
	if props.Style.IsZero() {
		t.Fatal("default input style is zero")
	}
	if props.Placeholder != "search" {
		t.Fatalf("placeholder = %q, want search", props.Placeholder)
	}
}

func TestInputStyleOverrideMergesWithDefaults(t *testing.T) {
	bg := ui.RGBA(0, 0, 0, 0)
	in := NewInput(InputConfig{Style: InputStyles{Style: &Style{Background: &bg}}})
	node := in.Render(nil)
	field := node.Children[0].(*ui.Node)
	props := field.Props.(*ui.InputProps)

	if props.Style.Background != bg {
		t.Fatalf("background = %v, want explicit transparent", props.Style.Background)
	}
	if props.Style.Foreground == (props.Style.Background) {
		t.Fatalf("foreground was not defaulted after partial override")
	}
	if props.Style.Padding == [4]float64{} {
		t.Fatalf("padding was not defaulted after partial override")
	}
}

func TestInputQueuesInputAndSubmitEvents(t *testing.T) {
	in := NewInput(InputConfig{})
	in.Binding.SetText("abc")
	events := in.DrainEvents()
	if len(events) != 1 || events[0].Type != InputEventInput || events[0].Value != "abc" {
		t.Fatalf("events after SetText = %#v, want input abc", events)
	}

	submit := in.HandleEvent(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Enter"}})
	if len(submit) != 1 || submit[0].Type != InputEventSubmit || submit[0].Value != "abc" {
		t.Fatalf("submit events = %#v, want submit abc", submit)
	}
}
