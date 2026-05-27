package testkit

import "toolkit/core"

// Driver implements core.Driver for deterministic testing.
// All calls are recorded for later inspection.
type Driver struct {
	width  int
	height int

	initCalled    bool
	pollCalled    bool
	presentCalled bool
	closeCalled   bool

	pollError    error
	presentError error
	initError    error

	// Recorded events
	events []core.Event
}

// NewDriver creates a fake driver with the given surface dimensions.
func NewDriver(width, height int) *Driver {
	return &Driver{
		width:  width,
		height: height,
	}
}

// Init records the call and returns a no-op target.
func (d *Driver) Init() (core.Target, error) {
	d.initCalled = true
	return &noopTarget{}, d.initError
}

// Poll records the call and dispatches any queued events.
// In the basic fake, Poll simply records the call.
func (d *Driver) Poll() error {
	d.pollCalled = true
	return d.pollError
}

// Present records the call.
func (d *Driver) Present() error {
	d.presentCalled = true
	return d.presentError
}

// Size returns the configured surface dimensions.
func (d *Driver) Size() (width, height int) {
	return d.width, d.height
}

// Close records the call.
func (d *Driver) Close() error {
	d.closeCalled = true
	return nil
}

// QueueEvent adds an event to the driver's event queue for Poll to dispatch.
func (d *Driver) QueueEvent(evt core.Event) {
	d.events = append(d.events, evt)
}

// RecordedEvents returns and clears the event queue.
func (d *Driver) RecordedEvents() []core.Event {
	evts := d.events
	d.events = nil
	return evts
}

// Called returns a record of which methods were called.
func (d *Driver) Called() struct {
	Init, Poll, Present, Close bool
} {
	return struct {
		Init, Poll, Present, Close bool
	}{
		Init:    d.initCalled,
		Poll:    d.pollCalled,
		Present: d.presentCalled,
		Close:   d.closeCalled,
	}
}

// Reset clears all call records and the event queue.
func (d *Driver) Reset() {
	d.initCalled = false
	d.pollCalled = false
	d.presentCalled = false
	d.closeCalled = false
	d.events = nil
	d.pollError = nil
	d.presentError = nil
	d.initError = nil
}

// SetPollError sets the error returned by Poll.
func (d *Driver) SetPollError(err error) { d.pollError = err }

// SetPresentError sets the error returned by Present.
func (d *Driver) SetPresentError(err error) { d.presentError = err }

// SetInitError sets the error returned by Init.
func (d *Driver) SetInitError(err error) { d.initError = err }

// noopTarget is a Target that does nothing.
type noopTarget struct{}

func (noopTarget) HandleEvent(core.Event) {}
