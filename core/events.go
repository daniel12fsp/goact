package core

import "toolkit/render"

// EventType categorises a UI event.
type EventType string

const (
	EventClick       EventType = "click"
	EventKeyDown     EventType = "keydown"
	EventKeyUp       EventType = "keyup"
	EventPointer     EventType = "pointer"
	EventFocus       EventType = "focus"
	EventBlur        EventType = "blur"
	EventResize      EventType = "resize"
	EventScroll      EventType = "scroll"
	EventClose       EventType = "close"
	EventAppQuit     EventType = "app-quit"
	EventChange      EventType = "change"
)

// Target is an interface for anything that can receive and handle events.
type Target interface {
	HandleEvent(event Event)
}

// Event represents a single UI event flowing through the tree.
type Event struct {
	Type   EventType
	Target Target
	Data   any

	prevented bool
	stopped   bool
}

// PreventDefault prevents the default platform action for this event.
func (e *Event) PreventDefault() { e.prevented = true }

// DefaultPrevented reports whether PreventDefault was called.
func (e *Event) DefaultPrevented() bool { return e.prevented }

// StopPropagation stops the event from propagating further.
func (e *Event) StopPropagation() { e.stopped = true }

// PropagationStopped reports whether StopPropagation was called.
func (e *Event) PropagationStopped() bool { return e.stopped }

// Action is a convenience type for dispatching named actions from events.
type Action struct {
	Type   string
	Source Target
	Data   any
}

// ---------------------------------------------------------------------------
// Typed event payloads
// ---------------------------------------------------------------------------

// PointerEventData carries pointer/click event detail from platform adapters.
type PointerEventData struct {
	X      float64
	Y      float64
	Button int
	Source string
}

// KeyEventData carries keyboard event detail from platform adapters.
type KeyEventData struct {
	Rune      rune
	Key       string
	Code      uint
	Modifiers uint16
	Source    string
}

// ActionEventData wraps a render action ID produced by hit-test dispatch.
type ActionEventData struct {
	Action   render.ActionID
	Original Event
}

// InputBinding is the structural contract for text input bindings.
// It lives in core to avoid import cycles between core and input.
type InputBinding interface {
	ApplyEvent(Event) bool
	Changed() bool
	ResetChanged()
}
