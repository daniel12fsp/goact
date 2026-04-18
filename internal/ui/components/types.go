package components

type WindowID uint32

type Box struct {
	X int
	Y int
	W int
	H int
}

type EventType int

const (
	EventButtonPress EventType = iota
	EventMotion
	EventKeyPress
	EventExpose
)

type Event struct {
	Type   EventType
	Target WindowID
	X      int
	Y      int
	KeySym uint32
}
