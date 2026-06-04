package headless

import "toolkit/core"

// headlessTarget implements core.Target by collecting events in a queue.
// Each HandleEvent call appends the event to the driver's event slice
// for later retrieval via RecordedEvents or Poll draining.
type headlessTarget struct {
	driver *Driver
}

// HandleEvent queues the event on the driver's event list.
// Events are drained by Poll() and/or RecordedEvents().
func (t *headlessTarget) HandleEvent(evt core.Event) {
	t.driver.mu.Lock()
	defer t.driver.mu.Unlock()
	t.driver.events = append(t.driver.events, evt)
}

// NodeIdentity returns an empty string — headless targets have no render identity.
func (t *headlessTarget) NodeIdentity() string { return "" }

// compile-time interface check.
var _ core.Target = (*headlessTarget)(nil)
