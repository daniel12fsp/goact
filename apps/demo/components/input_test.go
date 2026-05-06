package components

import (
	"testing"
)

func TestInputDemo(t *testing.T) {
	el := InputDemo()

	if el.Type == "" {
		t.Error("Element.Type is empty")
	}

	if el.Props == nil {
		t.Error("Element.Props is nil")
	}

	name, ok := el.Props["name"]
	if !ok {
		t.Error("name property not found")
	}
	if name != "demo-input" {
		t.Errorf("name = %q, want %q", name, "demo-input")
	}

	placeholder, ok := el.Props["placeholder"]
	if !ok {
		t.Error("placeholder property not found")
	}
	if placeholder != "Type here" {
		t.Errorf("placeholder = %q, want %q", placeholder, "Type here")
	}
}
