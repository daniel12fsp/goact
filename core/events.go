package core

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
