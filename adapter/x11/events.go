package x11

import "toolkit/core"

// X11 event type constants. These mirror the values defined in
// <X11/X.h>.
const (
	ButtonPress     = 4
	ButtonRelease   = 5
	KeyPress        = 2
	KeyRelease      = 3
	MotionNotify    = 6
	EnterNotify     = 7
	LeaveNotify     = 8
	FocusIn         = 9
	FocusOut        = 10
	Expose          = 12
	DestroyNotify   = 17
	MapNotify       = 19
	UnmapNotify     = 20
	ConfigureNotify = 22
	MappingNotify   = 34
	ClientMessage   = 33
)

// X11Button identifies an X11 pointer button.
type X11Button int

// X11 pointer button constants.
const (
	Button1 X11Button = 1 // left
	Button2 X11Button = 2 // middle
	Button3 X11Button = 3 // right
	Button4 X11Button = 4 // scroll up
	Button5 X11Button = 5 // scroll down
	Button6 X11Button = 6 // scroll left
	Button7 X11Button = 7 // scroll right
)

// X11Event holds the flattened fields of a generic X11 event suitable for
// seam injection. Production code would decode a native XEvent; tests
// construct X11Event values directly.
type X11Event struct {
	Type    int
	Window  uint
	Detail  int
	RootX   int16
	RootY   int16
	EventX  int16
	EventY  int16
	State   uint16
	Button  uint8
	Keycode uint
	Width   int
	Height  int
}

// NormalizedEvent holds the result of converting an X11 platform event
// into a toolkit-core event type plus the relevant data fields.
type NormalizedEvent struct {
	EventType core.EventType

	// Pointer/click coordinates relative to the event window.
	X int
	Y int

	// Button is set for mouse-button and scroll events.
	Button X11Button

	// Buttons is a bitmask of currently held pointer buttons.
	// Bit 0=primary, bit 1=auxiliary, bit 2=secondary. Zero means no buttons held.
	Buttons uint8

	// Keycode is set for keyboard events.
	Keycode uint

	// State is the X11 modifier mask (Shift, Ctrl, AltGr, etc.) for
	// keyboard events. Carried through to keysym resolution.
	State uint16

	// Width/Height are set for resize events.
	Width  int
	Height int

	// SourceX11 is always true for events produced by NormalizeEvent.
	SourceX11 bool
}

func (NormalizedEvent) EventPayloadMarker() {}

// NormalizeEvent converts a raw X11 event to a NormalizedEvent.
//
// Scroll-wheel events (buttons 4–7) map to EventScroll.
// All other button events map to EventClick.
// Key press/release maps to EventKeyDown/EventKeyUp.
// Motion, enter, leave, and unknown event types map to EventPointer.
// Focus events map to EventFocus/EventBlur.
// ConfigureNotify maps to EventResize.
func NormalizeEvent(xev X11Event) NormalizedEvent {
	switch xev.Type {
	case ButtonPress:
		btn := X11Button(xev.Button)
		buttons := pressButtonMask(xev.State, uint8(btn))
		if btn >= Button4 && btn <= Button7 {
			return NormalizedEvent{
				EventType: core.EventScroll,
				Button:    btn,
				Buttons:   buttons,
				X:         int(xev.EventX),
				Y:         int(xev.EventY),
				SourceX11: true,
			}
		}
		return NormalizedEvent{
			EventType: core.EventClick,
			X:         int(xev.EventX),
			Y:         int(xev.EventY),
			Button:    btn,
			Buttons:   buttons,
			SourceX11: true,
		}

	case ButtonRelease:
		return NormalizedEvent{
			EventType: core.EventPointer,
			X:         int(xev.EventX),
			Y:         int(xev.EventY),
			Button:    0,
			Buttons:   releaseButtonMask(xev.State, xev.Button),
			SourceX11: true,
		}

	case MotionNotify, EnterNotify, LeaveNotify:
		return NormalizedEvent{
			EventType: core.EventPointer,
			X:         int(xev.EventX),
			Y:         int(xev.EventY),
			Buttons:   stateToButtons(xev.State),
			SourceX11: true,
		}

	case KeyPress:
		return NormalizedEvent{
			EventType: core.EventKeyDown,
			Keycode:   xev.Keycode,
			State:     xev.State,
			SourceX11: true,
		}

	case KeyRelease:
		return NormalizedEvent{
			EventType: core.EventKeyUp,
			Keycode:   xev.Keycode,
			State:     xev.State,
			SourceX11: true,
		}

	case FocusIn:
		return NormalizedEvent{
			EventType: core.EventFocus,
			SourceX11: true,
		}

	case FocusOut:
		return NormalizedEvent{
			EventType: core.EventBlur,
			SourceX11: true,
		}

	case ConfigureNotify:
		return NormalizedEvent{
			EventType: core.EventResize,
			Width:     xev.Width,
			Height:    xev.Height,
			X:         int(xev.EventX),
			Y:         int(xev.EventY),
			SourceX11: true,
		}

	default:
		return NormalizedEvent{
			EventType: core.EventPointer,
			X:         int(xev.EventX),
			Y:         int(xev.EventY),
			SourceX11: true,
		}
	}
}

// stateToButtons converts an X11 button state mask to a PointerEventData.Buttons bitmask.
// X11 mask values: Button1=256 (0x100), Button2=512 (0x200), Button3=1024 (0x400).
func stateToButtons(state uint16) uint8 {
	var b uint8
	if state&256 != 0 {
		b |= 1 // primary
	}
	if state&512 != 0 {
		b |= 2 // auxiliary
	}
	if state&1024 != 0 {
		b |= 4 // secondary
	}
	return b
}

// pressButtonMask returns the Buttons bitmask after the given button is pressed.
// Combines the existing held state from the X11 state mask with the newly pressed button.
func pressButtonMask(state uint16, btn uint8) uint8 {
	b := stateToButtons(state)
	if btn >= 1 && btn <= 3 {
		b |= 1 << (btn - 1)
	}
	return b
}

// releaseButtonMask returns the Buttons bitmask after the given button is released.
// X11 ButtonRelease state can still include the button being released, so clear it.
func releaseButtonMask(state uint16, btn uint8) uint8 {
	b := stateToButtons(state)
	if btn >= 1 && btn <= 3 {
		b &^= 1 << (btn - 1)
	}
	return b
}
