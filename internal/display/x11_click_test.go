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
	var receivedClick ClickPoint
	backend.SetClickHandler(func(action interface{}) error {
		handlerCalled = true
		clickPoint, ok := action.(ClickPoint)
		if !ok {
			t.Fatalf("expected ClickPoint, got %T", action)
		}
		receivedClick = clickPoint
		return nil
	})

	backend.handleButtonPress(25, 15)

	if !handlerCalled {
		t.Error("expected handler to be called")
	}

	if receivedClick.X != 25 || receivedClick.Y != 15 {
		t.Errorf("expected click point (25,15), got (%d,%d)", receivedClick.X, receivedClick.Y)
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

func TestX11Backend_HandleButtonPress_OverlappingPrefersClickable(t *testing.T) {
	backend := &X11Backend{}

	regions := []render.ClickRegion{
		{
			Bounds: image.Rect(0, 0, 100, 30),
			Action: nil,
		},
		{
			Bounds: image.Rect(10, 0, 80, 30),
			Action: &module.Action{Type: module.ActionClick, Payload: "child"},
		},
	}
	backend.setRegions(regions)

	handlerCalled := false
	backend.SetClickHandler(func(action interface{}) error {
		handlerCalled = true
		return nil
	})

	backend.handleButtonPress(20, 15)

	if !handlerCalled {
		t.Error("expected handler to be called for clickable topmost region")
	}
}

func TestX11Backend_HandleMotionNotify_TracksPointerState(t *testing.T) {
	backend := &X11Backend{}
	backend.setRegions([]render.ClickRegion{{
		Bounds: image.Rect(0, 0, 50, 30),
		Action: &module.Action{Type: module.ActionClick, Payload: "test"},
	}})

	backend.handleMotionNotify(10, 10)
	if !backend.pointerActive {
		t.Fatal("expected pointerActive to be true on clickable region")
	}

	backend.handleMotionNotify(100, 10)
	if backend.pointerActive {
		t.Fatal("expected pointerActive to be false outside clickable region")
	}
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
