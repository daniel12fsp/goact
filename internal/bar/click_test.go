package bar

import (
	"image"
	"testing"

	"my_bar/internal/module"
	"my_bar/internal/render"
)

func TestClickHandler_GetHandler(t *testing.T) {
	h := NewClickHandler()
	h.RegisterModule("test-module", func(action *module.Action) error {
		return nil
	})
	handler := h.GetHandler("test-module")
	if handler == nil {
		t.Error("expected handler to be found")
	}
}

func TestClickHandler_GetHandlerMissing(t *testing.T) {
	h := NewClickHandler()
	handler := h.GetHandler("missing")
	if handler != nil {
		t.Error("expected nil for missing handler")
	}
}

func TestClickHandler_HandleClick_UIButton(t *testing.T) {
	h := NewClickHandler()
	h.RegisterModule("Click Me", func(action *module.Action) error {
		println("UI_BUTTON_CLICKED")
		return nil
	})

	h.SetRegions([]render.ClickRegion{
		{
			Bounds: image.Rect(0, 0, 100, 30),
			Action: &module.Action{Type: module.ActionClick, Payload: "Click Me"},
		},
	})

	err := h.HandleClick(50, 15)
	if err != nil {
		t.Errorf("HandleClick error: %v", err)
	}
}

func TestClickHandler_RegisteredHandlersContainButton(t *testing.T) {
	h := NewClickHandler()
	h.RegisterModule("Click Me", func(action *module.Action) error {
		return nil
	})

	handler := h.GetHandler("Click Me")
	if handler == nil {
		t.Error("expected handler for 'Click Me' to be registered")
	}
}

func TestClickHandler_CoordinateMatching(t *testing.T) {
	h := NewClickHandler()
	h.RegisterModule("Click Me", func(action *module.Action) error { return nil })

	h.SetRegions([]render.ClickRegion{
		{Bounds: image.Rect(0, 0, 100, 30), Action: &module.Action{Type: module.ActionClick, Payload: "Click Me"}},
	})

	err := h.HandleClick(50, 15)
	if err != nil {
		t.Errorf("HandleClick error: %v", err)
	}

	err = h.HandleClick(200, 200)
	if err != nil {
		t.Errorf("HandleClick outside bounds should not error: %v", err)
	}
}
