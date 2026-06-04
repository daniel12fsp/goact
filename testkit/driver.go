// Package testkit provides deterministic test helpers that replace the
// deprecated adapter/fake and renderer/fake packages.
//
// Use testkit.Driver for fake platform behavior and testkit.Renderer for
// fake frame recording. For offscreen headless rasterization use
// toolkit/adapter/headless and toolkit/renderer/headless.
package testkit

import (
	"toolkit/core"
)

const evtSourceTestkit = "testkit"

// Capability names for opt-in/opt-out capability control.
const (
	CapClipboard           = "clipboard"
	CapKeyboard            = "keyboard"
	CapPointer             = "pointer"
	CapTouch               = "touch"
	CapHardwareAccelerated = "hardware-accelerated"
	CapHighDPI             = "high-dpi"
	CapAccessibility       = "accessibility"
)

// Driver implements core.Driver for deterministic testing.
// All calls are recorded for later inspection.
//
// This replaces the deprecated adapter/fake package.
type Driver struct {
	width  int
	height int

	initCalled    bool
	pollCalled    bool
	presentCalled bool
	closeCalled   bool
	cursorSet     bool
	clipRead      bool
	clipWrite     bool
	imageCreated  bool

	pollError    error
	presentError error
	initError    error
	cursorError  error
	clipError    error

	// Last known pointer position (for pointer-up events)
	lastX float64
	lastY float64

	// Buttons bitmask of currently held pointer buttons.
	heldButtons uint8

	// Recorded events
	events   []core.Event
	cursor   core.CursorShape
	clipData string
	images   []core.ImageRef
	metrics  core.Metrics

	// Capability overrides for simulating unsupported features.
	// By default, all capabilities are supported.
	capabilities map[string]bool
}

// NewDriver creates a fake driver with the given surface dimensions.
// All optional capabilities are supported by default.
func NewDriver(width, height int) *Driver {
	return &Driver{
		width:  width,
		height: height,
		metrics: core.Metrics{
			Frames:        []core.FrameInfo{},
			MinFrameTime:  0,
			MaxFrameTime:  0,
			AvgFrameTime:  0,
			DroppedFrames: 0,
		},
		capabilities: map[string]bool{
			CapClipboard:           true,
			CapKeyboard:            true,
			CapPointer:             true,
			CapTouch:               true,
			CapHardwareAccelerated: true,
			CapHighDPI:             true,
			CapAccessibility:       true,
		},
	}
}

// Init records the call and returns a no-op target.
func (d *Driver) Init(config core.WindowConfig) (core.Target, error) {
	d.initCalled = true
	config.Normalize()
	d.width = config.Width
	d.height = config.Height
	return &noopTarget{}, d.initError
}

// Poll drains the event queue and returns all queued events along
// with any injected poll error. The queue is cleared after draining.
func (d *Driver) Poll() ([]core.Event, error) {
	d.pollCalled = true
	events := d.events
	d.events = nil
	return events, d.pollError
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

// SetCursor records the call and sets the active cursor shape.
func (d *Driver) SetCursor(shape core.CursorShape) error {
	d.cursorSet = true
	d.cursor = shape
	return d.cursorError
}

// Clipboard returns a fake clipboard that stores data in memory.
// Returns ErrUnsupported when the clipboard capability is disabled.
func (d *Driver) Clipboard() core.Clipboard {
	if !d.HasCapability(CapClipboard) {
		return &unsupportedClipboard{}
	}
	return &fakeClipboard{driver: d}
}

// CreateImage creates a fake ImageRef from the given pixel data.
func (d *Driver) CreateImage(data core.ImageData) (core.ImageRef, error) {
	d.imageCreated = true
	ref := &fakeImage{width: data.Width, height: data.Height}
	d.images = append(d.images, ref)
	return ref, nil
}

// Diagnostics returns cumulative frame performance metrics.
func (d *Driver) Diagnostics() core.Metrics {
	return d.metrics
}

// Chan returns nil — testkit driver has no async event source.
func (d *Driver) Chan() <-chan core.Event { return nil }

// InjectPointer enqueues an EventClick with the given pointer position and button.
func (d *Driver) InjectPointer(x, y float64, button int) {
	d.lastX = x
	d.lastY = y
	if button >= 1 && button <= 3 {
		d.heldButtons |= 1 << (button - 1)
	}
	d.events = append(d.events, core.Event{
		Type: core.EventClick,
		Data: core.PointerEventData{X: x, Y: y, Button: button, Buttons: d.heldButtons, Source: evtSourceTestkit},
	})
}

// InjectPointerMove enqueues an EventPointer with the given position.
func (d *Driver) InjectPointerMove(x, y float64) {
	d.lastX = x
	d.lastY = y
	d.events = append(d.events, core.Event{
		Type: core.EventPointer,
		Data: core.PointerEventData{X: x, Y: y, Buttons: d.heldButtons, Source: evtSourceTestkit},
	})
}

// InjectPointerUp enqueues an EventPointer with the given button at the last
// known pointer position.
func (d *Driver) InjectPointerUp(button int) {
	if button >= 1 && button <= 3 {
		d.heldButtons &^= 1 << (button - 1)
	}
	d.events = append(d.events, core.Event{
		Type: core.EventPointer,
		Data: core.PointerEventData{X: d.lastX, Y: d.lastY, Button: button, Buttons: d.heldButtons, Source: evtSourceTestkit},
	})
}

// InjectKeyDown enqueues an EventKeyDown with the given key name and modifiers.
func (d *Driver) InjectKeyDown(key string, mods uint16) {
	d.events = append(d.events, core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: 0, Key: key, Modifiers: mods, Source: evtSourceTestkit},
	})
}

// InjectKeyUp enqueues an EventKeyUp with the given key name and modifiers.
func (d *Driver) InjectKeyUp(key string, mods uint16) {
	d.events = append(d.events, core.Event{
		Type: core.EventKeyUp,
		Data: core.KeyEventData{Rune: 0, Key: key, Modifiers: mods, Source: evtSourceTestkit},
	})
}

// InjectRune enqueues an EventKeyDown with the given rune and modifiers.
// The key name is derived from the rune via keyNameFromRune.
func (d *Driver) InjectRune(r rune, mods uint16) {
	d.events = append(d.events, core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Rune: r, Key: keyNameFromRune(r), Modifiers: mods, Source: evtSourceTestkit},
	})
}

// InjectScroll enqueues an EventScroll with the given dx/dy delta.
func (d *Driver) InjectScroll(dx, dy float64) {
	d.events = append(d.events, core.Event{
		Type: core.EventScroll,
		Data: core.DragEventData{DX: dx, DY: dy},
	})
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
	Init, Poll, Present, Close, SetCursor, ClipboardRead, ClipboardWrite, CreateImage bool
} {
	return struct {
		Init, Poll, Present, Close, SetCursor, ClipboardRead, ClipboardWrite, CreateImage bool
	}{
		Init:           d.initCalled,
		Poll:           d.pollCalled,
		Present:        d.presentCalled,
		Close:          d.closeCalled,
		SetCursor:      d.cursorSet,
		ClipboardRead:  d.clipRead,
		ClipboardWrite: d.clipWrite,
		CreateImage:    d.imageCreated,
	}
}

// Reset clears all call records and the event queue.
func (d *Driver) Reset() {
	d.initCalled = false
	d.pollCalled = false
	d.presentCalled = false
	d.closeCalled = false
	d.cursorSet = false
	d.clipRead = false
	d.clipWrite = false
	d.imageCreated = false
	d.heldButtons = 0
	d.events = nil
	d.pollError = nil
	d.presentError = nil
	d.initError = nil
	d.cursorError = nil
	d.clipError = nil
	d.cursor = 0
	d.clipData = ""
	d.images = nil
	d.metrics = core.Metrics{
		Frames:        []core.FrameInfo{},
		MinFrameTime:  0,
		MaxFrameTime:  0,
		AvgFrameTime:  0,
		DroppedFrames: 0,
	}
}

// SetPollError sets the error returned by Poll.
func (d *Driver) SetPollError(err error) { d.pollError = err }

// SetPresentError sets the error returned by Present.
func (d *Driver) SetPresentError(err error) { d.presentError = err }

// SetInitError sets the error returned by Init.
func (d *Driver) SetInitError(err error) { d.initError = err }

// SetCursorError sets the error returned by SetCursor.
func (d *Driver) SetCursorError(err error) { d.cursorError = err }

// SetClipError sets the error returned by clipboard operations.
func (d *Driver) SetClipError(err error) { d.clipError = err }

// SetMetrics sets the metrics returned by Diagnostics.
func (d *Driver) SetMetrics(m core.Metrics) { d.metrics = m }

// LastCursor returns the last cursor shape set via SetCursor.
func (d *Driver) LastCursor() core.CursorShape { return d.cursor }

// ClipData returns the last clipboard data written.
func (d *Driver) ClipData() string { return d.clipData }

// ImageCount returns the number of images created.
func (d *Driver) ImageCount() int { return len(d.images) }

// SetCapability enables or disables a named capability.
// When disabled, the corresponding operation returns ErrUnsupported
// or a documented unsupported behavior.
func (d *Driver) SetCapability(name string, supported bool) {
	if d.capabilities == nil {
		d.capabilities = make(map[string]bool)
	}
	d.capabilities[name] = supported
}

// HasCapability reports whether a named capability is enabled.
// Unknown capability names return false.
func (d *Driver) HasCapability(name string) bool {
	if d.capabilities == nil {
		return false
	}
	return d.capabilities[name]
}

// noopTarget is a Target that does nothing.
type noopTarget struct{}

func (noopTarget) HandleEvent(core.Event) {}

// NodeIdentity returns an empty string — noop targets have no render identity.
func (noopTarget) NodeIdentity() string { return "" }

// fakeClipboard implements core.Clipboard using in-memory storage.
type fakeClipboard struct {
	driver *Driver
}

func (fc *fakeClipboard) Read(mime string) (string, error) {
	fc.driver.clipRead = true
	return fc.driver.clipData, fc.driver.clipError
}

func (fc *fakeClipboard) Write(mime, data string) error {
	fc.driver.clipWrite = true
	fc.driver.clipData = data
	return fc.driver.clipError
}

// unsupportedClipboard implements core.Clipboard and always returns
// ErrUnsupported. Used when CapClipboard is disabled.
type unsupportedClipboard struct{}

func (uc *unsupportedClipboard) Read(mime string) (string, error) {
	return "", ErrUnsupported
}

func (uc *unsupportedClipboard) Write(mime, data string) error {
	return ErrUnsupported
}

// fakeImage implements core.ImageRef.
type fakeImage struct {
	width    int
	height   int
	released bool
}

func (fi *fakeImage) Size() (width, height int) { return fi.width, fi.height }

func (fi *fakeImage) Release() { fi.released = true }

// keyNameFromRune maps a printable rune to a key-name string.
// Non-printable runes return "Unknown".
func keyNameFromRune(r rune) string {
	if r >= 0x20 && r <= 0x7E {
		return string(r)
	}
	return "Unknown"
}
