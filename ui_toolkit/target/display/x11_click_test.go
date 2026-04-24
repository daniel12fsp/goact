package display

import (
	"image"
	"testing"

	"ui_toolkit/render"
)

func TestX11Backend_HandleButtonPress(t *testing.T) {
	backend := &X11Backend{}

	regions := []render.ClickRegion{
		{
			Bounds:       image.Rect(0, 0, 50, 30),
			EventPayload: "test:toggle",
			ModuleName:   "testmod",
			Interactive:  true,
		},
		{
			Bounds:       image.Rect(50, 0, 100, 30),
			EventPayload: "other",
			Interactive:  true,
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

	backend.handleButtonPress(25, 15, 1)

	if !handlerCalled {
		t.Error("expected handler to be called")
	}

	if receivedClick.X != 25 || receivedClick.Y != 15 {
		t.Errorf("expected click point (25,15), got (%d,%d)", receivedClick.X, receivedClick.Y)
	}
	if receivedClick.Button != 1 {
		t.Errorf("expected button 1, got %d", receivedClick.Button)
	}
}

func TestX11Backend_HandleButtonPress_NoMatch(t *testing.T) {
	backend := &X11Backend{}

	regions := []render.ClickRegion{
		{
			Bounds:       image.Rect(0, 0, 50, 30),
			EventPayload: "test",
			Interactive:  true,
		},
	}
	backend.setRegions(regions)

	handlerCalled := false
	backend.SetClickHandler(func(action interface{}) error {
		handlerCalled = true
		return nil
	})

	backend.handleButtonPress(100, 100, 1)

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

	backend.handleButtonPress(25, 15, 1)

	if handlerCalled {
		t.Error("expected handler NOT to be called when no regions")
	}
}

func TestX11Backend_HandleButtonPress_NoHandler(t *testing.T) {
	backend := &X11Backend{}

	regions := []render.ClickRegion{
		{
			Bounds:       image.Rect(0, 0, 50, 30),
			EventPayload: "test",
			Interactive:  true,
		},
	}
	backend.setRegions(regions)

	backend.handleButtonPress(25, 15, 1)
}

func TestX11Backend_HandleButtonPress_OverlappingPrefersClickable(t *testing.T) {
	backend := &X11Backend{}

	regions := []render.ClickRegion{
		{
			Bounds:      image.Rect(0, 0, 100, 30),
			Interactive: false,
		},
		{
			Bounds:       image.Rect(10, 0, 80, 30),
			EventPayload: "child",
			Interactive:  true,
		},
	}
	backend.setRegions(regions)

	handlerCalled := false
	backend.SetClickHandler(func(action interface{}) error {
		handlerCalled = true
		return nil
	})

	backend.handleButtonPress(20, 15, 1)

	if !handlerCalled {
		t.Error("expected handler to be called for clickable topmost region")
	}
}

func TestX11Backend_HandleMotionNotify_TracksPointerState(t *testing.T) {
	backend := &X11Backend{}
	backend.setRegions([]render.ClickRegion{{
		Bounds:       image.Rect(0, 0, 50, 30),
		EventPayload: "test",
		Interactive:  true,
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
			Bounds:       image.Rect(0, 0, 50, 30),
			EventPayload: "test",
			Interactive:  true,
		},
	}
	backend.setRegions(regions)

	got := backend.getRegions()
	if len(got) != 1 {
		t.Errorf("expected 1 region, got %d", len(got))
	}
}

func TestX11Backend_HandleKeyPress(t *testing.T) {
	backend := &X11Backend{}

	var got uint32
	backend.SetKeyHandler(func(keySym uint32) error {
		got = keySym
		return nil
	})

	backend.handleKeyPress('a')

	if got != 'a' {
		t.Fatalf("expected keysym %d, got %d", uint32('a'), got)
	}
}
