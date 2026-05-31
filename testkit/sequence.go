package testkit

import (
	"time"

	"toolkit/core"
)

// seqOpKind enumerates the supported input operation types.
type seqOpKind int

const (
	opMove seqOpKind = iota
	opClick
	opRightClick
	opKeyDown
	opKeyUp
	opKeyRune
	opDrag
	opScroll
	opWait
	opCompose
)

// seqOp is a single recorded operation in an InputSequence.
type seqOp struct {
	kind seqOpKind

	// Pointer operations
	x, y      float64
	x2, y2    float64
	button    int
	dx, dy    float64

	// Keyboard operations
	key   string
	r     rune
	mods  uint16

	// Wait
	duration time.Duration

	// Compose
	text    string
	display string
}

// InputSequence is a fluent builder for constructing and replaying a
// sequence of platform input events through a test harness.
//
// Use NewInputSequence to create one, chain builder methods, then call
// Run(h) to inject the events.
//
// Call Run exactly once — a second call panics.
type InputSequence struct {
	ops      []seqOp
	executed bool
}

// NewInputSequence creates an empty InputSequence ready for chaining.
func NewInputSequence() *InputSequence {
	return &InputSequence{}
}

// Move records a pointer-move to (x, y). Future pointer operations
// (Click, etc.) use the last moved position.
func (s *InputSequence) Move(x, y float64) *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opMove, x: x, y: y})
	return s
}

// Click records a click at the last pointer position with the given
// button. Button 1 is the primary button.
func (s *InputSequence) Click(button int) *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opClick, button: button})
	return s
}

// RightClick records a click with button 3 (right mouse button).
func (s *InputSequence) RightClick() *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opRightClick})
	return s
}

// KeyDown records a raw key-down event for the given key name.
func (s *InputSequence) KeyDown(key string, mods uint16) *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opKeyDown, key: key, mods: mods})
	return s
}

// KeyUp records a raw key-up event for the given key name.
func (s *InputSequence) KeyUp(key string, mods uint16) *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opKeyUp, key: key, mods: mods})
	return s
}

// Key records a character input event (rune + modifiers).
func (s *InputSequence) Key(r rune, mods uint16) *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opKeyRune, r: r, mods: mods})
	return s
}

// Drag records a pointer press at (x1,y1), move to (x2,y2), and
// release. When start and end are identical, the sequence still
// dispatches press → move(0,0) → release.
func (s *InputSequence) Drag(x1, y1, x2, y2 float64, button int) *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opDrag, x: x1, y: y1, x2: x2, y2: y2, button: button})
	return s
}

// Scroll records a scroll by (dx, dy). Positive dy scrolls up.
func (s *InputSequence) Scroll(dx, dy float64) *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opScroll, dx: dx, dy: dy})
	return s
}

// Wait records a pause that advances the test clock by d.
// A zero-duration Wait is a no-op.
func (s *InputSequence) Wait(d time.Duration) *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opWait, duration: d})
	return s
}

// Compose records a full IME composition cycle: CompositionStart,
// CompositionUpdate with the composing text and display string, then
// CompositionEnd.
func (s *InputSequence) Compose(text, display string) *InputSequence {
	s.ops = append(s.ops, seqOp{kind: opCompose, text: text, display: display})
	return s
}

// Run replays all recorded operations through the harness, injecting
// events into the harness Driver and advancing the harness Clock for
// Wait operations.
//
// Run panics if called more than once on the same sequence.
// An empty sequence is a no-op.
func (s *InputSequence) Run(h *Harness) error {
	if s.executed {
		panic("testkit: InputSequence already executed")
	}
	s.executed = true

	return s.runOps(h)
}

// runOps iterates the recorded operations and applies each one.
func (s *InputSequence) runOps(h *Harness) error {
	drv := h.Driver
	clk := h.Clock

	var curX, curY float64

	for _, op := range s.ops {
		switch op.kind {
		case opMove:
			curX, curY = op.x, op.y
			drv.InjectPointerMove(curX, curY)

		case opClick:
			drv.InjectPointer(curX, curY, op.button)

		case opRightClick:
			drv.InjectPointer(curX, curY, 3)

		case opKeyDown:
			drv.InjectKeyDown(op.key, op.mods)

		case opKeyUp:
			drv.InjectKeyUp(op.key, op.mods)

		case opKeyRune:
			drv.InjectRune(op.r, op.mods)

		case opDrag:
			drv.InjectPointer(op.x, op.y, op.button)
			curX, curY = op.x, op.y
			drv.InjectPointerMove(op.x2, op.y2)
			curX, curY = op.x2, op.y2
			drv.InjectPointerUp(op.button)

		case opScroll:
			drv.InjectScroll(op.dx, op.dy)

		case opWait:
			if op.duration > 0 {
				clk.Advance(op.duration)
			}

		case opCompose:
			drv.QueueEvent(core.Event{
				Type: core.EventCompositionStart,
				Data: core.CompositionEventData{},
			})
			drv.QueueEvent(core.Event{
				Type: core.EventCompositionUpdate,
				Data: core.CompositionEventData{
					ComposingText: op.text,
					CommittedText: "",
				},
			})
			drv.QueueEvent(core.Event{
				Type: core.EventCompositionEnd,
				Data: core.CompositionEventData{
					ComposingText: op.text,
					CommittedText: op.text,
				},
			})
		}
	}

	return nil
}
