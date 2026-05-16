package x11

import (
	"image"
	"testing"

	"github.com/jezek/xgb/xproto"

	displayer "toolkit/displayer"
	"toolkit/render"
)

func TestX11Backend_HandleButtonPress(t *testing.T) {
	backend := &backend{}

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
	var receivedClick displayer.ClickPoint
	backend.SetClickHandler(func(action interface{}) error {
		handlerCalled = true
		clickPoint, ok := action.(displayer.ClickPoint)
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
	backend := &backend{}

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

	// Empty-space clicks are forwarded to the framework so it can blur focus.
	if !handlerCalled {
		t.Error("expected handler to be called for empty-space click")
	}
}

func TestX11Backend_HandleButtonPress_NoRegions(t *testing.T) {
	backend := &backend{}

	handlerCalled := false
	backend.SetClickHandler(func(action interface{}) error {
		handlerCalled = true
		return nil
	})

	backend.handleButtonPress(25, 15, 1)

	// Empty-space clicks are forwarded to the framework so it can blur focus.
	if !handlerCalled {
		t.Error("expected handler to be called for empty-space click")
	}
}

func TestX11Backend_HandleButtonPress_NoHandler(t *testing.T) {
	backend := &backend{}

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
	backend := &backend{}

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
	backend := &backend{}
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
	backend := &backend{}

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
	backend := &backend{}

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

func TestShouldFocusKeyboardForRegion(t *testing.T) {
	if shouldFocusKeyboardForRegion(nil) {
		t.Fatal("expected nil region not to request keyboard focus")
	}

	nonInput := &render.ClickRegion{EventPayload: "workspace:1", Interactive: true}
	if shouldFocusKeyboardForRegion(nonInput) {
		t.Fatal("expected non-input payload not to request keyboard focus")
	}

	input := &render.ClickRegion{EventPayload: "input:123", Interactive: true}
	if !shouldFocusKeyboardForRegion(input) {
		t.Fatal("expected input payload to request keyboard focus")
	}
}

func TestX11Backend_ClickableRegionAt(t *testing.T) {
	backend := &backend{}
	regions := []render.ClickRegion{
		{Bounds: image.Rect(0, 0, 80, 20), EventPayload: "outer", Interactive: true},
		{Bounds: image.Rect(10, 0, 50, 20), EventPayload: "input:inner", Interactive: true},
	}

	region := backend.clickableRegionAt(15, 10, regions)
	if region == nil {
		t.Fatal("expected clickable region")
	}
	if region.EventPayload != "input:inner" {
		t.Fatalf("expected topmost matching region, got %q", region.EventPayload)
	}

	miss := backend.clickableRegionAt(200, 10, regions)
	if miss != nil {
		t.Fatalf("expected no region for miss, got %+v", miss)
	}
}

func TestIsRestorableFocusWindow(t *testing.T) {
	barWindow := xproto.Window(100)

	if isRestorableFocusWindow(0, barWindow) {
		t.Fatal("expected zero focus window to be non-restorable")
	}
	if isRestorableFocusWindow(barWindow, barWindow) {
		t.Fatal("expected bar focus window to be non-restorable")
	}
	if isRestorableFocusWindow(xproto.Window(xproto.InputFocusPointerRoot), barWindow) {
		t.Fatal("expected pointer-root focus marker to be non-restorable")
	}
	if isRestorableFocusWindow(xproto.Window(xproto.InputFocusNone), barWindow) {
		t.Fatal("expected none focus marker to be non-restorable")
	}
	if !isRestorableFocusWindow(xproto.Window(77), barWindow) {
		t.Fatal("expected normal app window to be restorable")
	}
}

func TestX11Backend_KeySymForKeycode_MapsCtrlLetterToControlCode(t *testing.T) {
	backend := &backend{
		minKeycode:    8,
		maxKeycode:    8,
		keysymsPerKey: 2,
		keysyms:       []xproto.Keysym{'a', 'A'},
	}

	got := backend.keySymForKeycode(8, uint16(xproto.KeyButMaskControl))
	if got != 1 {
		t.Fatalf("expected Ctrl+A control code 1, got %d", got)
	}
}

func TestX11Backend_KeySymForKeycode_MapsCtrlLetterWhenPrimaryIsNonASCII(t *testing.T) {
	backend := &backend{
		minKeycode:    8,
		maxKeycode:    8,
		keysymsPerKey: 4,
		keysyms:       []xproto.Keysym{0x010000E4, 0x010000C4, 'a', 'A'},
	}

	got := backend.keySymForKeycode(8, uint16(xproto.KeyButMaskControl))
	if got != 1 {
		t.Fatalf("expected Ctrl+A control code 1 from alternate column, got %d", got)
	}
}

func TestX11Backend_KeySymForKeycode_MapsShiftArrowLeft(t *testing.T) {
	backend := &backend{
		minKeycode:    8,
		maxKeycode:    8,
		keysymsPerKey: 2,
		keysyms:       []xproto.Keysym{65361, 65361},
	}

	got := backend.keySymForKeycode(8, uint16(xproto.KeyButMaskShift))
	if got != keySymShiftArrowLeft {
		t.Fatalf("expected shifted left keysym %d, got %d", uint32(keySymShiftArrowLeft), got)
	}
}

func TestX11Backend_KeySymForKeycode_MapsShiftArrowLeftWhenSecondColumnMissing(t *testing.T) {
	backend := &backend{
		minKeycode:    8,
		maxKeycode:    8,
		keysymsPerKey: 2,
		keysyms:       []xproto.Keysym{65361, 0},
	}

	got := backend.keySymForKeycode(8, uint16(xproto.KeyButMaskShift))
	if got != keySymShiftArrowLeft {
		t.Fatalf("expected shifted left keysym %d, got %d", uint32(keySymShiftArrowLeft), got)
	}
}

func TestControlCodeForKeycode(t *testing.T) {
	tests := []struct {
		name    string
		keysyms []xproto.Keysym
		base    int
		count   int
		want    uint32
		ok      bool
	}{
		{name: "uppercase", keysyms: []xproto.Keysym{'A'}, base: 0, count: 1, want: 1, ok: true},
		{name: "lowercase", keysyms: []xproto.Keysym{'v'}, base: 0, count: 1, want: 22, ok: true},
		{name: "alternate column", keysyms: []xproto.Keysym{0x010000E4, 0x010000C4, 'c'}, base: 0, count: 3, want: 3, ok: true},
		{name: "non letter", keysyms: []xproto.Keysym{'1', '2'}, base: 0, count: 2, want: 0, ok: false},
		{name: "out of bounds", keysyms: []xproto.Keysym{'a'}, base: 3, count: 1, want: 0, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := controlCodeForKeycode(tt.keysyms, tt.base, tt.count)
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
			if got != tt.want {
				t.Fatalf("controlCodeForKeycode() = %d, want %d", got, tt.want)
			}
		})
	}
}
