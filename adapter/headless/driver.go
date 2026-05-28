package headless

import (
	"fmt"
	"sync"
	"time"

	"toolkit/core"
)

// defaultDPI is the standard monitor DPI used when no explicit DPI is set.
const defaultDPI = 96.0

// PixelBuffer represents an offscreen RGBA pixel surface.
// Each pixel is 4 bytes: R, G, B, A.
type PixelBuffer struct {
	Width  int
	Height int
	Pixels []byte
}

// NewPixelBuffer creates an RGBA pixel buffer of the given dimensions.
// All pixels are initialised to transparent black (0, 0, 0, 0).
func NewPixelBuffer(width, height int) *PixelBuffer {
	if width <= 0 {
		width = 1
	}
	if height <= 0 {
		height = 1
	}
	return &PixelBuffer{
		Width:  width,
		Height: height,
		Pixels: make([]byte, width*height*4),
	}
}

// Copy returns a deep copy of the pixel buffer.
func (pb *PixelBuffer) Copy() *PixelBuffer {
	if pb == nil {
		return nil
	}
	pixels := make([]byte, len(pb.Pixels))
	copy(pixels, pb.Pixels)
	return &PixelBuffer{
		Width:  pb.Width,
		Height: pb.Height,
		Pixels: pixels,
	}
}

// CursorRecord captures a cursor state change at a point in time.
type CursorRecord struct {
	Time  time.Time
	Shape core.CursorShape
	X, Y  int
}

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

// Snapshot captures the full state of the headless driver for test assertions.
type Snapshot struct {
	Width        int               `json:"width"`
	Height       int               `json:"height"`
	DPI          DPI               `json:"dpi"`
	CursorShape  core.CursorShape  `json:"cursorShape"`
	CursorX      int               `json:"cursorX"`
	CursorY      int               `json:"cursorY"`
	CursorRecord []CursorRecord    `json:"cursorRecord,omitempty"`
	ClipData     map[string]string `json:"clipData,omitempty"`
	FrameCount   int               `json:"frameCount"`
	Metrics      core.Metrics      `json:"metrics"`
	PresentCount int               `json:"presentCount"`
}

// DPI stores horizontal and vertical dots-per-inch values.
type DPI struct {
	X float64
	Y float64
}

// headlessTarget implements core.Target by collecting events in a queue.
type headlessTarget struct {
	driver *Driver
}

func (t *headlessTarget) HandleEvent(evt core.Event) {
	t.driver.mu.Lock()
	defer t.driver.mu.Unlock()
	t.driver.events = append(t.driver.events, evt)
}

// Driver is a pure-Go headless implementation of core.Driver.
//
// Zero value is not usable; use NewDriver to construct.
type Driver struct {
	mu sync.Mutex

	// Surface dimensions in physical pixels.
	width  int
	height int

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

// Init initialises the driver with the given window config and returns
// a headless target that queues events for later retrieval.
func (d *Driver) Init(config core.WindowConfig) (core.Target, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.initError != nil {
		return nil, d.initError
	}

	config.Normalize()
	d.width = config.Width
	d.height = config.Height
	d.frontBuf = NewPixelBuffer(d.width, d.height)
	d.backBuf = NewPixelBuffer(d.width, d.height)

	target := &headlessTarget{driver: d}
	return target, nil
}

// Poll is a no-op for the headless driver. Events can be injected via
// QueueEvent and are consumed by Poll.
func (d *Driver) Poll() error {
	d.mu.Lock()
	err := d.pollError
	d.mu.Unlock()
	return err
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
		return nil, fmt.Errorf("headless: invalid image data: %dx%d format=%d len(pixels)=%d",
			data.Width, data.Height, data.Format, len(data.Pixels))
	}
	return &headlessImage{
		width:  data.Width,
		height: data.Height,
		pixels: append([]byte(nil), data.Pixels...),
	}, nil
}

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

// Snapshot captures the entire driver state for deterministic assertions.
func (d *Driver) Snapshot() Snapshot {
	d.mu.Lock()
	defer d.mu.Unlock()

	clipData := make(map[string]string, len(d.clip.data))
	for k, v := range d.clip.data {
		clipData[k] = v
	}

	history := make([]CursorRecord, len(d.cursorHistory))
	copy(history, d.cursorHistory)

	return Snapshot{
		Width:        d.width,
		Height:       d.height,
		DPI:          d.dpi,
		CursorShape:  d.cursorShape,
		CursorX:      d.cursorX,
		CursorY:      d.cursorY,
		CursorRecord: history,
		ClipData:     clipData,
		FrameCount:   len(d.frameInfos),
		Metrics:      core.MetricsFromFrames(d.frameInfos),
		PresentCount: d.presentCount,
	}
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

// Reset clears all driver state back to defaults.
func (d *Driver) Reset() {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.width = core.DefaultWindowWidth
	d.height = core.DefaultWindowHeight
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

// compile-time interface checks.
var (
	_ core.Driver       = (*Driver)(nil)
	_ core.RasterTarget = (*Driver)(nil)
	_ core.Clipboard    = (*Clipboard)(nil)
	_ core.ImageRef     = (*headlessImage)(nil)
	_ core.Target       = (*headlessTarget)(nil)
)
