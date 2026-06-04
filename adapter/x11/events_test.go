package x11

import (
	"testing"

	"toolkit/core"
)

func TestNormalizeEventButtonPress(t *testing.T) {
	tests := []struct {
		name   string
		button uint8
		want   core.EventType
	}{
		{"left click", 1, core.EventClick},
		{"middle click", 2, core.EventClick},
		{"right click", 3, core.EventClick},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ne := NormalizeEvent(X11Event{
				Type:   ButtonPress,
				Button: tt.button,
				EventX: 100,
				EventY: 200,
			})
			if ne.EventType != tt.want {
				t.Errorf("EventType = %q, want %q", ne.EventType, tt.want)
			}
			if ne.X != 100 {
				t.Errorf("X = %d, want 100", ne.X)
			}
			if ne.Y != 200 {
				t.Errorf("Y = %d, want 200", ne.Y)
			}
			if ne.Button != X11Button(tt.button) {
				t.Errorf("Button = %d, want %d", ne.Button, tt.button)
			}
			if !ne.SourceX11 {
				t.Error("SourceX11 = false, want true")
			}
		})
	}
}

func TestNormalizeEventButtonPressScroll(t *testing.T) {
	tests := []struct {
		name   string
		button uint8
		want   core.EventType
	}{
		{"scroll up", 4, core.EventScroll},
		{"scroll down", 5, core.EventScroll},
		{"scroll left", 6, core.EventScroll},
		{"scroll right", 7, core.EventScroll},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ne := NormalizeEvent(X11Event{
				Type:   ButtonPress,
				Button: tt.button,
				EventX: 300,
				EventY: 400,
			})
			if ne.EventType != tt.want {
				t.Errorf("EventType = %q, want %q", ne.EventType, tt.want)
			}
			if ne.Button != X11Button(tt.button) {
				t.Errorf("Button = %d, want %d", ne.Button, tt.button)
			}
		})
	}
}

func TestNormalizeEventButtonRelease(t *testing.T) {
	ne := NormalizeEvent(X11Event{
		Type:   ButtonRelease,
		Button: 1,
		EventX: 50,
		EventY: 60,
	})
	if ne.EventType != core.EventPointer {
		t.Errorf("EventType = %q, want %q", ne.EventType, core.EventPointer)
	}
	if ne.X != 50 || ne.Y != 60 {
		t.Errorf("Position = (%d, %d), want (50, 60)", ne.X, ne.Y)
	}
	// ButtonRelease: Button=0 (no button changed), Buttons=0 (no buttons held after release).
	if ne.Button != 0 {
		t.Errorf("Button = %d, want 0", ne.Button)
	}
	if ne.Buttons != 0 {
		t.Errorf("Buttons = %d, want 0", ne.Buttons)
	}
	if !ne.SourceX11 {
		t.Error("SourceX11 = false, want true")
	}
}

func TestNormalizeEventButtonReleaseClearsReleasedButtonFromState(t *testing.T) {
	ne := NormalizeEvent(X11Event{
		Type:   ButtonRelease,
		Button: 1,
		State:  256 | 512,
	})
	if ne.Buttons != 2 {
		t.Errorf("Buttons = %d, want 2 after releasing button 1 with button 2 still held", ne.Buttons)
	}
}

func TestNormalizeEventMotion(t *testing.T) {
	ne := NormalizeEvent(X11Event{
		Type:   MotionNotify,
		EventX: 500,
		EventY: 600,
	})
	if ne.EventType != core.EventPointer {
		t.Errorf("EventType = %q, want %q", ne.EventType, core.EventPointer)
	}
	if ne.X != 500 || ne.Y != 600 {
		t.Errorf("Position = (%d, %d), want (500, 600)", ne.X, ne.Y)
	}
}

func TestNormalizeEventEnterLeave(t *testing.T) {
	t.Run("EnterNotify", func(t *testing.T) {
		ne := NormalizeEvent(X11Event{Type: EnterNotify, EventX: 10, EventY: 20})
		if ne.EventType != core.EventPointer {
			t.Errorf("EventType = %q, want %q", ne.EventType, core.EventPointer)
		}
		if ne.X != 10 || ne.Y != 20 {
			t.Errorf("Position = (%d, %d), want (10, 20)", ne.X, ne.Y)
		}
	})
	t.Run("LeaveNotify", func(t *testing.T) {
		ne := NormalizeEvent(X11Event{Type: LeaveNotify, EventX: 30, EventY: 40})
		if ne.EventType != core.EventPointer {
			t.Errorf("EventType = %q, want %q", ne.EventType, core.EventPointer)
		}
		if ne.X != 30 || ne.Y != 40 {
			t.Errorf("Position = (%d, %d), want (30, 40)", ne.X, ne.Y)
		}
	})
}

func TestNormalizeEventKeyPressRelease(t *testing.T) {
	t.Run("KeyPress", func(t *testing.T) {
		ne := NormalizeEvent(X11Event{Type: KeyPress, Keycode: 38})
		if ne.EventType != core.EventKeyDown {
			t.Errorf("EventType = %q, want %q", ne.EventType, core.EventKeyDown)
		}
		if ne.Keycode != 38 {
			t.Errorf("Keycode = %d, want 38", ne.Keycode)
		}
		if !ne.SourceX11 {
			t.Error("SourceX11 = false, want true")
		}
	})

	t.Run("KeyRelease", func(t *testing.T) {
		ne := NormalizeEvent(X11Event{Type: KeyRelease, Keycode: 65})
		if ne.EventType != core.EventKeyUp {
			t.Errorf("EventType = %q, want %q", ne.EventType, core.EventKeyUp)
		}
		if ne.Keycode != 65 {
			t.Errorf("Keycode = %d, want 65", ne.Keycode)
		}
	})
}

func TestNormalizeEventFocus(t *testing.T) {
	t.Run("FocusIn", func(t *testing.T) {
		ne := NormalizeEvent(X11Event{Type: FocusIn})
		if ne.EventType != core.EventFocus {
			t.Errorf("EventType = %q, want %q", ne.EventType, core.EventFocus)
		}
	})

	t.Run("FocusOut", func(t *testing.T) {
		ne := NormalizeEvent(X11Event{Type: FocusOut})
		if ne.EventType != core.EventBlur {
			t.Errorf("EventType = %q, want %q", ne.EventType, core.EventBlur)
		}
	})
}

func TestNormalizeEventConfigureNotify(t *testing.T) {
	ne := NormalizeEvent(X11Event{
		Type:   ConfigureNotify,
		Width:  1024,
		Height: 768,
		EventX: 0,
		EventY: 0,
	})
	if ne.EventType != core.EventResize {
		t.Errorf("EventType = %q, want %q", ne.EventType, core.EventResize)
	}
	if ne.Width != 1024 {
		t.Errorf("Width = %d, want 1024", ne.Width)
	}
	if ne.Height != 768 {
		t.Errorf("Height = %d, want 768", ne.Height)
	}
	if ne.X != 0 || ne.Y != 0 {
		t.Errorf("Position = (%d, %d), want (0, 0)", ne.X, ne.Y)
	}
}

func TestNormalizeEventUnknownType(t *testing.T) {
	ne := NormalizeEvent(X11Event{
		Type:   99, // invalid X11 event type
		EventX: 42,
		EventY: 99,
	})
	if ne.EventType != core.EventPointer {
		t.Errorf("EventType = %q, want %q", ne.EventType, core.EventPointer)
	}
	if ne.X != 42 || ne.Y != 99 {
		t.Errorf("Position = (%d, %d), want (42, 99)", ne.X, ne.Y)
	}
	if !ne.SourceX11 {
		t.Error("SourceX11 = false, want true")
	}
}

func TestNormalizeEventPreservesCoordsForKnownTypes(t *testing.T) {
	tests := []struct {
		name  string
		event X11Event
		wantX int
		wantY int
	}{
		{"ButtonPress", X11Event{Type: ButtonPress, Button: 1, EventX: 10, EventY: 20}, 10, 20},
		{"ButtonRelease", X11Event{Type: ButtonRelease, Button: 1, EventX: 30, EventY: 40}, 30, 40},
		{"MotionNotify", X11Event{Type: MotionNotify, EventX: 50, EventY: 60}, 50, 60},
		{"EnterNotify", X11Event{Type: EnterNotify, EventX: 70, EventY: 80}, 70, 80},
		{"LeaveNotify", X11Event{Type: LeaveNotify, EventX: 90, EventY: 100}, 90, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ne := NormalizeEvent(tt.event)
			if ne.X != tt.wantX {
				t.Errorf("X = %d, want %d", ne.X, tt.wantX)
			}
			if ne.Y != tt.wantY {
				t.Errorf("Y = %d, want %d", ne.Y, tt.wantY)
			}
		})
	}
}
