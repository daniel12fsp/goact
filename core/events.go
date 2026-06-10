package core

import "toolkit/render"

// EventPayload is the sealed interface for all event data payloads.
type EventPayload interface {
	EventPayloadMarker()
}

// StringPayload carries a plain string as event data.
type StringPayload string

func (StringPayload) EventPayloadMarker() {}

// EventType categorises a UI event.
type EventType string

const (
	EventClick   EventType = "click"
	EventKeyDown EventType = "keydown"
	EventKeyUp   EventType = "keyup"
	EventFocus   EventType = "focus"
	EventBlur    EventType = "blur"
	EventResize  EventType = "resize"
	EventScroll  EventType = "scroll"
	EventClose   EventType = "close"
	EventAppQuit EventType = "app-quit"
	EventChange  EventType = "change"
	// EventPointer is raw pointer motion from the platform adapter.
	// Used by the pipeline for hover tracking and drag delta calculation.
	// Components should not handle this directly; use EventPointerEnter/Leave instead.
	EventPointer      EventType = "pointer"
	EventPointerEnter EventType = "pointerenter"
	EventPointerLeave EventType = "pointerleave"
	// EventDrag carries a delta (DX, DY) from the previous pointer position.
	// Data: DragEventData. No separate EventDragStart — first event has dx=dy=0.
	EventDrag    EventType = "drag"
	EventDragEnd EventType = "dragend"
	// EventContextMenu is dispatched on button-3 press (right-click).
	// Data: PointerEventData (same as click).
	EventContextMenu      EventType = "contextmenu"
	EventCompositionStart EventType = "compositionstart"
	// EventCompositionUpdate carries intermediate IME composition text.
	// Data: CompositionEventData.
	EventCompositionUpdate EventType = "compositionupdate"
	EventCompositionEnd    EventType = "compositionend"
	// EventSelectionNotify is dispatched when an X11 SelectionNotify response
	// is received (async clipboard read result).
	// Data: SelectionNotifyData.
	EventSelectionNotify EventType = "selection-notify"
)

// SelectionNotifyData carries clipboard data from async X11 SelectionNotify events.
type SelectionNotifyData struct {
	Selection SelectionID
	Data      []byte
}

func (SelectionNotifyData) EventPayloadMarker() {}

// SelectionID identifies an X11 selection (CLIPBOARD, PRIMARY, SECONDARY).
type SelectionID int

const (
	SelIDClipboard SelectionID = iota
	SelIDPrimary
	SelIDSecondary
)

// Target is an interface for anything that carries a stable identity
// for status propagation and focus tracking.
type Target interface {
	NodeIdentity() string
}

// Event represents a single UI event flowing through the tree.
type Event struct {
	Type EventType
	Data EventPayload
}

// EventType returns the event type, satisfying render.Event.
func (e Event) EventType() render.EventType { return render.EventType(e.Type) }

// ---------------------------------------------------------------------------
// Typed event payloads
// ---------------------------------------------------------------------------

// PointerEventData carries pointer/click event detail from platform adapters.
type PointerEventData struct {
	X       float64
	Y       float64
	Button  int   // which button changed (0=none changed, 1=primary, 2=auxiliary, 3=secondary)
	Buttons uint8 // which buttons are currently held (bit 0=primary, 1=auxiliary, 2=secondary)
	Source  string
}

func (PointerEventData) EventPayloadMarker() {}

// KeyEventData carries keyboard event detail from platform adapters.
type KeyEventData struct {
	Rune      rune
	Key       string
	Code      uint
	Modifiers uint16
	Source    string
}

func (KeyEventData) EventPayloadMarker() {}

// DragEventData carries the pointer delta for EventDrag.
type DragEventData struct {
	DX float64
	DY float64
}

func (DragEventData) EventPayloadMarker() {}

// CompositionEventData carries IME composition state.
type CompositionEventData struct {
	ComposingText string
	CommittedText string
}

func (CompositionEventData) EventPayloadMarker() {}

// ActionEventData wraps a render action ID produced by hit-test dispatch.
type ActionEventData struct {
	Action   render.ActionID
	Original Event
}

func (ActionEventData) EventPayloadMarker() {}

// ---------------------------------------------------------------------------
// Modifier key name constants (placeholder until keysym package — TASK-007)
// ---------------------------------------------------------------------------

const (
	KeyShiftLeft    = "ShiftLeft"
	KeyShiftRight   = "ShiftRight"
	KeyControlLeft  = "ControlLeft"
	KeyControlRight = "ControlRight"
	KeyAltLeft      = "AltLeft"
	KeyAltRight     = "AltRight"
	KeyMetaLeft     = "MetaLeft"
	KeyMetaRight    = "MetaRight"
)

// ---------------------------------------------------------------------------
// Modifier bitmask constants
// ---------------------------------------------------------------------------

const (
	ShiftMask uint16 = 1 << iota
	CtrlMask
	AltMask
	MetaMask
)

// ModifierState tracks currently held keyboard modifiers.
type ModifierState struct {
	shift bool
	ctrl  bool
	alt   bool
	meta  bool
}

// Bits returns the current modifier state as a bitmask.
func (ms ModifierState) Bits() uint16 {
	var m uint16
	if ms.shift {
		m |= ShiftMask
	}
	if ms.ctrl {
		m |= CtrlMask
	}
	if ms.alt {
		m |= AltMask
	}
	if ms.meta {
		m |= MetaMask
	}
	return m
}

// InputBinding is the structural contract for text input bindings.
// It lives in core to avoid import cycles between core and input.
type InputBinding interface {
	ApplyEvent(Event) bool
	Changed() bool
	ResetChanged()

	// PlaceCursor sets the cursor to runeOffset and clears any selection.
	PlaceCursor(runeOffset int)
	// SetCursorAndSelection sets cursor to cursorOffset and selection
	// to [selStart, selEnd). Caller provides a normalized, clamped range.
	SetCursorAndSelection(cursorOffset, selStart, selEnd int)

	RenderInputBindingRef()
}
