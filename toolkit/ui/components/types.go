package components

// WindowID is a unique identifier for a renderer window.
type WindowID uint32

// Box describes a rectangle in screen coordinates.
type Box struct {
	X int
	Y int
	W int
	H int
}

// EventType enumerates the kinds of UI events.
type EventType int

const (
	// EventButtonPress fires on pointer button press.
	EventButtonPress EventType = iota
	// EventMotion fires on pointer motion.
	EventMotion
	// EventKeyPress fires on keyboard input.
	EventKeyPress
	// EventExpose fires when a region needs redrawing.
)

// Event represents a single UI event with source and coordinates.
type Event struct {
	Type   EventType
	Target WindowID
	X      int
	Y      int
	KeySym uint32
}
