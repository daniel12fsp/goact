package headless

import (
	"sync"
	"time"
	"toolkit/ferror"

	"toolkit/core"
)

// defaultDPI is the standard monitor DPI used when no explicit DPI is set.
const defaultDPI = 96.0

// Clipboard implements core.Clipboard using in-memory storage.
type Clipboard struct {
	mu   sync.Mutex
	data map[string]string
}

// NewClipboard creates an empty in-memory clipboard.
func NewClipboard() *Clipboard {
	return &Clipboard{
		data: make(map[string]string),
	}
}

// Read returns the clipboard contents for the given MIME type.
func (c *Clipboard) Read(mime string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.data[mime], nil
}

// Write stores data on the clipboard under the given MIME type.
func (c *Clipboard) Write(mime, data string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[mime] = data
	return nil
}

// Driver is a pure-Go headless implementation of core.Driver.
//
// Zero value is not usable; use NewDriver to construct.
type Driver struct {
	mu sync.Mutex

	// Surface dimensions in physical pixels.
	width  int
	height int

	// Window placement state. Headless does not invent monitor geometry;
	// position is valid only after Init receives explicit MonitorW/MonitorH.
	placement     core.WindowPlacement
	windowX       int
	windowY       int
	positionValid bool
	monitorX      int
	monitorY      int
	monitorW      int
	monitorH      int
	monitorValid  bool

	// DPI configuration.
	dpi DPI

	// Double buffering.
	frontBuf *PixelBuffer
	backBuf  *PixelBuffer

	// Cursor state.
	cursorShape   core.CursorShape
	cursorX       int
	cursorY       int
	cursorHistory []CursorRecord

	// Clipboard.
	clip *Clipboard

	// Event queue populated by the target HandleEvent.
	events []core.Event

	// Metrics tracking.
	frameInfos   []core.FrameInfo
	presentCount int

	// Error injection for testing.
	pollError    error
	presentError error
	initError    error
	cursorError  error
	clipError    error
}

// NewDriver creates a headless driver with the given surface dimensions
// and default DPI (96).
func NewDriver(width, height int) *Driver {
	if width <= 0 {
		width = core.DefaultWindowWidth
	}
	if height <= 0 {
		height = core.DefaultWindowHeight
	}
	return &Driver{
		width:  width,
		height: height,
		dpi: DPI{
			X: defaultDPI,
			Y: defaultDPI,
		},
		frontBuf: NewPixelBuffer(width, height),
		backBuf:  NewPixelBuffer(width, height),
		clip:     NewClipboard(),
	}
}

// Init initialises the driver with the given window config.
func (d *Driver) Init(config core.WindowConfig) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.initError != nil {
		return d.initError
	}

	config.Normalize()
	d.width = config.Width
	d.height = config.Height
	d.frontBuf = NewPixelBuffer(d.width, d.height)
	d.backBuf = NewPixelBuffer(d.width, d.height)

	d.monitorX = config.MonitorX
	d.monitorY = config.MonitorY
	d.monitorW = config.MonitorW
	d.monitorH = config.MonitorH
	d.monitorValid = config.MonitorW > 0 && config.MonitorH > 0
	d.positionValid = d.monitorValid
	if d.positionValid {
		pos := core.ComputeWindowPosition(config.MonitorW, config.MonitorH, config.Width, config.Height, d.placement)
		d.windowX = config.MonitorX + pos.X
		d.windowY = config.MonitorY + pos.Y
	} else {
		d.windowX = 0
		d.windowY = 0
	}

	return nil
}

// SetPlacement sets the window placement strategy used during Init.
func (d *Driver) SetPlacement(p core.WindowPlacement) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.placement = p
}

// Position returns the computed window origin. ok is false until Init receives
// explicit valid monitor geometry.
func (d *Driver) Position() (x, y int, ok bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.windowX, d.windowY, d.positionValid
}

// MonitorGeometry returns the explicit monitor geometry passed to Init. ok is
// false when no valid monitor dimensions were provided.
func (d *Driver) MonitorGeometry() (x, y, w, h int, ok bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.monitorX, d.monitorY, d.monitorW, d.monitorH, d.monitorValid
}

// Poll drains the event queue and returns all queued events.
// Events queued via QueueEvent are returned and the internal queue is cleared.
func (d *Driver) Poll() ([]core.Event, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	events := d.events
	d.events = nil

	err := d.pollError
	d.pollError = nil // consume one-shot error
	return events, err
}

// Present swaps the front and back buffers and records a frame.
func (d *Driver) Present() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.presentError != nil {
		return d.presentError
	}

	// Swap buffers: back becomes front.
	d.frontBuf, d.backBuf = d.backBuf, d.frontBuf

	// Record frame metrics.
	now := time.Now()
	d.presentCount++
	fi := core.FrameInfo{
		Start: now,
		End:   now,
		Total: 0,
	}
	d.frameInfos = append(d.frameInfos, fi)

	return nil
}

// Size returns the surface dimensions in physical pixels.
func (d *Driver) Size() (width, height int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.width, d.height
}

// Close is a no-op for the headless driver. It clears internal state.
func (d *Driver) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.frontBuf = nil
	d.backBuf = nil
	d.events = nil
	d.frameInfos = nil
	d.presentCount = 0
	d.cursorHistory = nil
	return nil
}

// SetCursor records the cursor shape and records it in the history.
func (d *Driver) SetCursor(shape core.CursorShape) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.cursorError != nil {
		return d.cursorError
	}

	d.cursorShape = shape
	d.cursorHistory = append(d.cursorHistory, CursorRecord{
		Time:  time.Now(),
		Shape: shape,
		X:     d.cursorX,
		Y:     d.cursorY,
	})
	return nil
}

// Clipboard returns the in-memory clipboard.
func (d *Driver) Clipboard() core.Clipboard {
	return d.clip
}

// CreateImage creates an in-memory image reference from the given pixel data.
func (d *Driver) CreateImage(data core.ImageData) (core.ImageRef, error) {
	if !data.Valid() {
		return nil, ferror.ErrorfWith("headless", "CreateImage", nil, "w=%d h=%d fmt=%d len=%d",
			data.Width, data.Height, data.Format, len(data.Pixels))
	}
	return &headlessImage{
		width:  data.Width,
		height: data.Height,
		pixels: append([]byte(nil), data.Pixels...),
	}, nil
}

// Chan returns nil — headless driver has no async event source.
func (d *Driver) Chan() <-chan core.Event { return nil }

// Diagnostics returns cumulative frame performance metrics.
func (d *Driver) Diagnostics() core.Metrics {
	d.mu.Lock()
	defer d.mu.Unlock()
	return core.MetricsFromFrames(d.frameInfos)
}

// SetDPI sets the horizontal and vertical DPI values.
func (d *Driver) SetDPI(x, y float64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.dpi = DPI{X: x, Y: y}
}

// SetCursorPosition sets the logical cursor position.
func (d *Driver) SetCursorPosition(x, y int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cursorX = x
	d.cursorY = y
}

// QueueEvent enqueues an event for the next Poll cycle.
func (d *Driver) QueueEvent(evt core.Event) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.events = append(d.events, evt)
}

// RecordedEvents returns and clears the event queue.
func (d *Driver) RecordedEvents() []core.Event {
	d.mu.Lock()
	defer d.mu.Unlock()
	evts := d.events
	d.events = nil
	return evts
}

// FrontBuffer returns a copy of the current front buffer.
func (d *Driver) FrontBuffer() *PixelBuffer {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.frontBuf.Copy()
}

// BackBuffer returns a copy of the current back buffer.
func (d *Driver) BackBuffer() *PixelBuffer {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.backBuf.Copy()
}

// CursorShape returns the current cursor shape.
func (d *Driver) CursorShape() core.CursorShape {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.cursorShape
}

// CursorPosition returns the current cursor position.
func (d *Driver) CursorPosition() (x, y int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.cursorX, d.cursorY
}

// CursorHistory returns a copy of the cursor change history.
func (d *Driver) CursorHistory() []CursorRecord {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp := make([]CursorRecord, len(d.cursorHistory))
	copy(cp, d.cursorHistory)
	return cp
}

// PresentCount returns the number of Present calls.
func (d *Driver) PresentCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.presentCount
}

// DPI returns the current DPI values.
func (d *Driver) DPI() DPI {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.dpi
}

// SetPollError sets the error returned by the next Poll call.
func (d *Driver) SetPollError(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pollError = err
}

// SetPresentError sets the error returned by the next Present call.
func (d *Driver) SetPresentError(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.presentError = err
}

// SetInitError sets the error returned by Init.
func (d *Driver) SetInitError(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.initError = err
}

// SetCursorError sets the error returned by SetCursor.
func (d *Driver) SetCursorError(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.cursorError = err
}

// SetClipError sets the error returned by clipboard operations.
func (d *Driver) SetClipError(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.clipError = err
}

// WriteBackBuffer writes the given RGBA pixel data into the back buffer.
// The pixel slice must be exactly width * height * 4 bytes.
// This lets external code fill the back buffer before Present, enabling
// snapshot capture through the standard driver lifecycle.
func (d *Driver) WriteBackBuffer(pixels []byte) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	expected := d.width * d.height * 4
	if len(pixels) != expected {
		return ferror.ErrorfWith("headless", "WriteBackBuffer", nil, "expected=%d got=%d", expected, len(pixels))
	}

	d.backBuf = NewPixelBuffer(d.width, d.height)
	copy(d.backBuf.Pixels, pixels)
	return nil
}

// Reset clears all driver state back to defaults.
func (d *Driver) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.width = core.DefaultWindowWidth
	d.height = core.DefaultWindowHeight
	d.placement = core.PlaceCentered
	d.windowX = 0
	d.windowY = 0
	d.positionValid = false
	d.monitorX = 0
	d.monitorY = 0
	d.monitorW = 0
	d.monitorH = 0
	d.monitorValid = false
	d.dpi = DPI{X: defaultDPI, Y: defaultDPI}
	d.frontBuf = NewPixelBuffer(d.width, d.height)
	d.backBuf = NewPixelBuffer(d.width, d.height)
	d.cursorShape = 0
	d.cursorX = 0
	d.cursorY = 0
	d.cursorHistory = nil
	d.clip = NewClipboard()
	d.events = nil
	d.frameInfos = nil
	d.presentCount = 0
	d.pollError = nil
	d.presentError = nil
	d.initError = nil
	d.cursorError = nil
	d.clipError = nil
}

// headlessImage implements core.ImageRef using in-memory pixel data.
type headlessImage struct {
	width    int
	height   int
	pixels   []byte
	released bool
}

func (img *headlessImage) Size() (width, height int) {
	return img.width, img.height
}

func (img *headlessImage) Release() {
	img.released = true
	img.pixels = nil
}

// Image returns a copy of the front (presented) buffer pixel data.
// This implements core.RasterTarget.
func (d *Driver) Image() (width, height int, pixels []byte) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.frontBuf == nil {
		return 0, 0, nil
	}
	cp := make([]byte, len(d.frontBuf.Pixels))
	copy(cp, d.frontBuf.Pixels)
	return d.frontBuf.Width, d.frontBuf.Height, cp
}

// DrawFrameBuffer implements core.FrameBufferDrawer.
func (d *Driver) DrawFrameBuffer(buf core.FrameBuffer) error {
	return d.WriteBackBuffer(buf.Pixels)
}

// compile-time interface checks.
var (
	_ core.Driver            = (*Driver)(nil)
	_ core.RasterTarget      = (*Driver)(nil)
	_ core.FrameBufferDrawer = (*Driver)(nil)
	_ core.Clipboard         = (*Clipboard)(nil)
	_ core.ImageRef          = (*headlessImage)(nil)
)
