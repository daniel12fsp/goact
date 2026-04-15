package display

import (
	"image"
	"testing"

	"my_bar/internal/module"
	"my_bar/internal/render"
)

func TestX11Backend_HandleButtonPress(t *testing.T) {
	backend := &X11Backend{}

	regions := []render.ClickRegion{
		{
			Bounds:     image.Rect(0, 0, 50, 30),
			Action:     &module.Action{Type: module.ActionClick, Payload: "test:toggle"},
			ModuleName: "testmod",
		},
		{
			Bounds: image.Rect(50, 0, 100, 30),
			Action: &module.Action{Type: module.ActionCustom, Payload: "other"},
		},
	}
	backend.setRegions(regions)

	handlerCalled := false
	var receivedAction interface{}
	backend.SetClickHandler(func(action interface{}) error {
		handlerCalled = true
		receivedAction = action
		return nil
	})

	backend.handleButtonPress(25, 15)

	if !handlerCalled {
		t.Error("expected handler to be called")
	}

	action, ok := receivedAction.(*module.Action)
	if !ok {
		t.Fatalf("expected *module.Action, got %T", receivedAction)
	}

	if action.Type != module.ActionClick {
		t.Errorf("expected ActionClick, got %v", action.Type)
	}

	if action.Payload != "test:toggle" {
		t.Errorf("expected payload 'test:toggle', got %q", action.Payload)
	}
}

func TestX11Backend_HandleButtonPress_NoMatch(t *testing.T) {
	backend := &X11Backend{}

	regions := []render.ClickRegion{
		{
			Bounds: image.Rect(0, 0, 50, 30),
			Action: &module.Action{Type: module.ActionClick, Payload: "test"},
		},
	}
	backend.setRegions(regions)

	handlerCalled := false
	backend.SetClickHandler(func(action interface{}) error {
		handlerCalled = true
		return nil
	})

	backend.handleButtonPress(100, 100)

	if handlerCalled {
		t.Error("expected handler NOT to be called for non-matching region")
	}
}

func TestX11Backend_HandleButtonPress_NoRegions(t *testing.T) {
	backend := &X11Backend{}

	handlerCalled := false
	backend.SetClickHandler(func(action interface{}) error {
		handlerCalled = true
		return nil
	})

	backend.handleButtonPress(25, 15)

	if handlerCalled {
		t.Error("expected handler NOT to be called when no regions")
	}
}

func TestX11Backend_HandleButtonPress_NoHandler(t *testing.T) {
	backend := &X11Backend{}

	regions := []render.ClickRegion{
		{
			Bounds: image.Rect(0, 0, 50, 30),
			Action: &module.Action{Type: module.ActionClick, Payload: "test"},
		},
	}
	backend.setRegions(regions)

	backend.handleButtonPress(25, 15)
}

func TestX11Backend_GetRegions(t *testing.T) {
	backend := &X11Backend{}

	regions := []render.ClickRegion{
		{
			Bounds: image.Rect(0, 0, 50, 30),
			Action: &module.Action{Type: module.ActionClick, Payload: "test"},
		},
	}
	backend.setRegions(regions)

	got := backend.getRegions()
	if len(got) != 1 {
		t.Errorf("expected 1 region, got %d", len(got))
	}
}
