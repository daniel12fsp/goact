package components

import (
	"testing"

	"toolkit/ui"
)

func TestButtonDefaultStylesRender(t *testing.T) {
	clicked := false
	node := Button(ButtonConfig{Label: "Save", OnClick: func() { clicked = true }})
	if node.Kind != ui.KindButton {
		t.Fatalf("button kind = %v, want button", node.Kind)
	}
	props := node.Props.(*ui.ButtonProps)
	if props.Label != "Save" {
		t.Fatalf("label = %q, want Save", props.Label)
	}
	if props.Style.IsZero() || props.Hover.IsZero() || props.Pressed.IsZero() {
		t.Fatal("default button styles must be set")
	}
	props.OnClick()
	if !clicked {
		t.Fatal("click handler was not wired")
	}
}

func TestButtonStyleOverrideMergesWithDefaults(t *testing.T) {
	bg := ui.RGBA(0, 0, 0, 0)
	node := Button(ButtonConfig{Label: "Ghost", Style: ButtonStyles{Style: &Style{Background: &bg}}})
	props := node.Props.(*ui.ButtonProps)
	if props.Style.Background != bg {
		t.Fatalf("background = %v, want explicit transparent", props.Style.Background)
	}
	if props.Style.Foreground == bg {
		t.Fatalf("foreground was not defaulted after partial override")
	}
}
