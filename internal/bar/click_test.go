package bar

import (
	"image"
	"testing"

	module "my_bar/internal/bar/components"
	"my_bar/internal/render"
)

func TestClickHandler_GetHandler(t *testing.T) {
	h := NewClickHandler()
	h.RegisterModule("test-module", func(ev module.UIEvent) bool {
		_ = ev
		return true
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
	h.RegisterModule("Click Me", func(ev module.UIEvent) bool {
		_ = ev
		return true
	})

	h.SetRegions([]render.ClickRegion{
		{
			Bounds:       image.Rect(0, 0, 100, 30),
			EventPayload: "Click Me",
			Interactive:  true,
		},
	})

	err := h.HandleClick(50, 15)
	if err != nil {
		t.Errorf("HandleClick error: %v", err)
	}
}

func TestClickHandler_RegisteredHandlersContainButton(t *testing.T) {
	h := NewClickHandler()
	h.RegisterModule("Click Me", func(ev module.UIEvent) bool {
		_ = ev
		return true
	})

	handler := h.GetHandler("Click Me")
	if handler == nil {
		t.Error("expected handler for 'Click Me' to be registered")
	}
}

func TestClickHandler_CoordinateMatching(t *testing.T) {
	h := NewClickHandler()
	h.RegisterModule("Click Me", func(ev module.UIEvent) bool {
		_ = ev
		return true
	})

	h.SetRegions([]render.ClickRegion{
		{Bounds: image.Rect(0, 0, 100, 30), EventPayload: "Click Me", Interactive: true},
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

func TestClickHandler_HandleClick_PassesUIEventData(t *testing.T) {
	h := NewClickHandler()
	called := false
	h.RegisterModule("workspace", func(ev module.UIEvent) bool {
		called = true
		if ev.Type != module.UIEventButtonPress {
			t.Fatalf("event type = %v, want button press", ev.Type)
		}
		if ev.X != 12 || ev.Y != 7 {
			t.Fatalf("event coords = (%d,%d), want (12,7)", ev.X, ev.Y)
		}
		if ev.Payload != "2:web" {
			t.Fatalf("event payload = %q, want %q", ev.Payload, "2:web")
		}
		return true
	})

	h.SetRegions([]render.ClickRegion{
		{
			Bounds:       image.Rect(0, 0, 100, 30),
			ModuleName:   "workspace",
			EventPayload: "2:web",
			Interactive:  true,
		},
	})

	err := h.HandleClick(12, 7)
	if err != nil {
		t.Fatalf("HandleClick error: %v", err)
	}
	if !called {
		t.Fatal("expected module event handler to be called")
	}
}

func TestClickHandler_HandleClick_PrefersNestedRegionPayload(t *testing.T) {
	h := NewClickHandler()
	called := false
	h.RegisterModule("workspace", func(ev module.UIEvent) bool {
		called = true
		if ev.Payload != "2:web" {
			return false
		}
		return true
	})

	h.SetRegions([]render.ClickRegion{
		{
			Bounds:     image.Rect(0, 0, 100, 30),
			ModuleName: "workspace",
		},
		{
			Bounds:       image.Rect(10, 0, 90, 30),
			ModuleName:   "workspace",
			EventPayload: "2:web",
			Interactive:  true,
		},
	})

	err := h.HandleClick(20, 15)
	if err != nil {
		t.Fatalf("HandleClick error: %v", err)
	}
	if !called {
		t.Fatal("expected module handler to be called for nested region")
	}
}
