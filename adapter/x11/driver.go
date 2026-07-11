//go:build !nox11

package x11

import (
	"math"
	"sync"
	"time"
	"toolkit/ferror"

	xgb "github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/randr"
	"github.com/BurntSushi/xgb/xinerama"
	"github.com/BurntSushi/xgb/xproto"

	adapter "toolkit/adapter/headless"
	"toolkit/adapter/keysym"
	"toolkit/core"
	"toolkit/layout"
)

// driverEventBufferSize is the maximum number of queued events in the
// driver's event ring buffer.
const driverEventBufferSize = 256

// DefaultPlatformName is the interactive platform selected when no
// alternate launch mode (--headless) is supplied. Command wiring
// uses this as the default driver path.
const DefaultPlatformName = "x11"

// Driver implements core.Driver using an X11 connection via XGB.
//
// The driver manages the full X11 lifecycle: display connection,
// window creation, event polling, presentation flush, and cleanup.
//
// Bar windows are positioned at the bottom-left of the primary screen.
// Sample windows are centred on the primary screen.
//
// This is the normal runnable build path. Compile with -tags nox11 to
// use the stub driver instead.
type Driver struct {
	mu sync.Mutex

	window *X11Window

	// Configuration.
	cfg       core.WindowConfig
	placement core.WindowPlacement

	// Injected seams for testability.
	seams Seams

	// Clipboard adapter using X11 selection protocol.
	clipboard core.Clipboard

	// Keyboard mapping + dead‑key compositor.
	keymap *keysym.Keymap

	// Event buffer for poll-then-dispatch pattern.
	events []core.Event

	// Lifecycle state.
	initialized bool
	closed      bool

	// Event polling.
	eventCh chan xgb.Event
	stopCh  chan struct{}
	pollWg  sync.WaitGroup

	// Override-redirect popup focus state. Captured in Init so Close can
	// restore keyboard focus to the previously focused window. hasPrevFocus is
	// only set for override-redirect popups that successfully stole focus.
	prevFocus    xproto.Window
	prevRevertTo byte
	hasPrevFocus bool

	// Diagnostics counters.
	presentCount  int
	lastFrameTime time.Time
}

// NewDriver creates a new X11 driver (default interactive platform).
//
// Command wiring selects this driver when LaunchConfig.Mode is empty
// (i.e. no --headless flag). The driver connects to the X display
// server, creates a window, polls input events, and manages the
// window lifecycle.
//
// Compile with -tags nox11 to select the stub driver instead.
func NewDriver() *Driver {
	return &Driver{
		placement: core.PlaceCentered,
		seams:     DefaultSeams(),
		eventCh:   make(chan xgb.Event, driverEventBufferSize),
		stopCh:    make(chan struct{}),
		events:    make([]core.Event, 0, 32),
		clipboard: NewClipboard(DefaultClipboardSeams(), defaultClipboardTimeout),
	}
}

// NewDriverWithSeams creates a driver with injectable seams for testing.
func NewDriverWithSeams(s Seams) *Driver {
	d := NewDriver()
	d.seams = s
	return d
}

// SetPlacement sets the window placement strategy before Init.
func (d *Driver) SetPlacement(p core.WindowPlacement) {
	d.mu.Lock()
	d.placement = p
	d.mu.Unlock()
}

func isFloatingPlacement(p core.WindowPlacement) bool {
	return p == core.PlaceFloatingCentered || p == core.PlaceFloatingBottomRight
}

// isOverrideRedirectPlacement reports whether the placement must create an
// override-redirect (WM-unmanaged) window pinned to its exact pixel position.
// Applies to all floating popups (datepicker bottom-right; notification list
// and searchtower launcher centered). Tiling WMs (i3, sway) reposition managed
// floating windows and ignore the requested geometry; override-redirect
// guarantees the position from ComputePosition is honored exactly. It does
// NOT change any popup's coordinates.
func isOverrideRedirectPlacement(p core.WindowPlacement) bool {
	return p == core.PlaceFloatingBottomRight || p == core.PlaceFloatingCentered
}

// applyFloatingAttributes sets the pre-Map window attributes for floating
// placements. Managed floating windows advertise their window type to the WM;
// override-redirect popups set override-redirect instead so the WM never
// manages or repositions them (required under tiling WMs like i3). On
// override-redirect failure the window is closed and a wrapped error returned.
func applyFloatingAttributes(w *X11Window, placement core.WindowPlacement) error {
	if isOverrideRedirectPlacement(placement) {
		if err := w.SetOverrideRedirect(); err != nil {
			if cerr := w.Close(); cerr != nil {
				return ferror.Errorf("x11", "Init", "override_redirect, close_also_failed", err)
			}
			return ferror.Errorf("x11", "Init", "override_redirect", err)
		}
		return nil
	}
	if isFloatingPlacement(placement) {
		w.SetFloating()
	}
	return nil
}

// capturePopupFocus steals keyboard focus to an override-redirect popup and
// records the previous focus for Close to restore. Override-redirect windows
// are never focused by the WM, so this is required for keyboard nav (arrows,
// Escape) in the datepicker. No-op for non-popup placements.
func (d *Driver) capturePopupFocus(w *X11Window, placement core.WindowPlacement) {
	if !isOverrideRedirectPlacement(placement) {
		return
	}
	prev, revert, err := w.TakeInputFocus()
	if err != nil {
		core.EmitError("x11 popup focus", err)
		return
	}
	d.prevFocus = prev
	d.prevRevertTo = revert
	d.hasPrevFocus = true
}

// Init implements core.Driver.Init.
//
// It connects to the X11 display, resolves the screen geometry, positions
// the window according to placement strategy, creates the window, and
// starts the event polling goroutine.
func (d *Driver) Init(config core.WindowConfig) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.initialized {
		return ferror.Errorf("x11", "Init", "already_init", nil)
	}

	d.seams.NormalizeConfig(&config)
	d.cfg = config

	conn, screen, err := OpenX11Display("")
	if err != nil {
		return ferror.Errorf("x11", "Init", "display=default", err)
	}

	// Look up WM_DELETE_WINDOW atom for close event detection.
	if err := InitCloseAtoms(conn); err != nil {
		conn.Close()
		return ferror.Errorf("x11", "Init", "atom_lookup", err)
	}

	// Determine monitor geometry and window position. Floating popups must be
	// centered in one monitor, not in the full virtual desktop spanning all
	// monitors.
	monitor := resolveMonitorGeometry(conn, screen, config)

	placement := d.placement
	// Bar windows span the monitor width regardless of the resolved percentage
	// base (which defaults to 1920 and may not match the actual display).
	if placement == core.PlaceBarBottomLeft {
		config.Width = monitor.w
		d.cfg.Width = monitor.w
	}
	// Floating windows request ARGB visual for compositor transparency.
	if isFloatingPlacement(placement) {
		config.ARGBVisual = true
		d.cfg.ARGBVisual = true
	}
	pos := ComputePosition(monitor.w, monitor.h, config.Width, config.Height, placement)
	pos.X += monitor.x
	pos.Y += monitor.y

	w, err := NewX11Window(conn, screen, pos.X, pos.Y, config.Width, config.Height, config.Title, config.ARGBVisual)
	if err != nil {
		conn.Close()
		return ferror.Errorf("x11", "Init", "window_creation", err)
	}

	d.window = w

	// If this is a bar placement, set dock window type and strut before mapping.
	if placement == core.PlaceBarBottomLeft {
		w.SetDockType()
		w.SetStrutBottom(int32(config.Height))
	}

	// Managed floating windows advertise their type to the WM; override-redirect
	// popups bypass WM management so the computed position is honored exactly
	// (required under tiling WMs like i3). Both must be set before Map.
	if err := applyFloatingAttributes(w, placement); err != nil {
		return err
	}

	// Map (show) the window.
	if err := w.Map(); err != nil {
		if cerr := w.Close(); cerr != nil {
			return ferror.Errorf("x11", "Init", "map, close_also_failed", err)
		}
		return ferror.Errorf("x11", "Init", "map", err)
	}

	// Set compositor opacity for floating windows (~87% opaque).
	if isFloatingPlacement(placement) {
		w.SetOpacity(0xE0000000)
	}

	// Sync to ensure window creation and mapping are complete.
	if err := w.Sync(); err != nil {
		if cerr := w.Close(); cerr != nil {
			return ferror.Errorf("x11", "Init", "sync, close_also_failed", err)
		}
		return ferror.Errorf("x11", "Init", "sync", err)
	}

	// Override-redirect popups must steal keyboard focus (the WM never focuses
	// them) so the datepicker's Escape/arrow nav works; focus is restored on Close.
	d.capturePopupFocus(w, placement)

	if config.CloseOnOutsideClick {
		d.enableOutsideClickClose()
	}

	// Query the X11 keyboard mapping for keysym resolution.
	km, err := keysym.NewKeymap(conn)
	if err != nil {
		if cerr := w.Close(); cerr != nil {
			return ferror.Errorf("x11", "Init", "keymap, close_also_failed", err)
		}
		return ferror.Errorf("x11", "Init", "keymap", err)
	}
	d.keymap = km

	// Wire real X11 clipboard seams now that we have a connection and window.
	x11Clip, err := NewX11Clipboard(conn, w.Window(), defaultClipboardTimeout)
	if err != nil {
		if cerr := w.Close(); cerr != nil {
			return ferror.Errorf("x11", "Init", "clipboard, close_also_failed", err)
		}
		return ferror.Errorf("x11", "Init", "clipboard", err)
	}
	d.clipboard = x11Clip

	d.initialized = true

	// Start the event polling goroutine.
	d.startPolling()

	return nil
}

// Poll implements core.Driver.Poll.
//
// It drains the internal event buffer, converts X11 events to
// core.Event values, and returns them to the caller for pipeline routing.
// The internal event queue is cleared after draining.
func (d *Driver) Poll() ([]core.Event, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.initialized || d.closed {
		return nil, nil
	}

	// Drain pending events (non-blocking).
	drainDone := false
	for {
		select {
		case xev, ok := <-d.eventCh:
			if !ok {
				return nil, nil
			}
			d.processX11Event(xev)
		default:
			drainDone = true
		}
		if drainDone {
			break
		}
	}

	events := d.events
	d.events = d.events[:0]
	return events, nil
}

// DrawFrameBuffer implements core.FrameBufferDrawer.
func (d *Driver) DrawFrameBuffer(buf core.FrameBuffer) error {
	pb := adapter.NewPixelBuffer(buf.Width, buf.Height)
	copy(pb.Pixels, buf.Pixels)
	return d.DrawPixelBuffer(pb)
}

// DrawPixelBuffer writes an RGBA pixel buffer into the visible X11 window.
// If the buffer dimensions differ from the current window size (e.g. during
// a resize), the buffer is drawn at its own dimensions — X11 will clip to
// the window boundary automatically.
func (d *Driver) DrawPixelBuffer(buf *adapter.PixelBuffer) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.initialized || d.closed || d.window == nil {
		return ferror.Errorf("x11", "DrawPixelBuffer", "not_ready", nil)
	}
	if buf == nil {
		return ferror.Errorf("x11", "DrawPixelBuffer", "nil_buf", nil)
	}
	bw, bh := buf.Width, buf.Height

	const maxChunkBytes = 240 * 1024
	rowBytes := bw * 4
	rowsPerChunk := maxChunkBytes / rowBytes
	if rowsPerChunk < 1 {
		rowsPerChunk = 1
	}

	conn := d.window.Conn()
	drawable := xproto.Drawable(d.window.Window())
	gc := d.window.GC()
	depth := d.window.Screen().RootDepth

	for y := 0; y < bh; y += rowsPerChunk {
		chunkH := rowsPerChunk
		if y+chunkH > bh {
			chunkH = bh - y
		}
		start := y * rowBytes
		end := start + chunkH*rowBytes
		data := rgbaToX11ZPixmap(buf.Pixels[start:end])
		if err := xproto.PutImageChecked(
			conn,
			xproto.ImageFormatZPixmap,
			drawable,
			gc,
			uint16(bw), uint16(chunkH),
			0, int16(y),
			0,
			depth,
			data,
		).Check(); err != nil {
			return err
		}
	}
	return nil
}

func rgbaToX11ZPixmap(rgba []byte) []byte {
	out := make([]byte, len(rgba))
	for i := 0; i+3 < len(rgba); i += 4 {
		a := uint16(rgba[i+3])
		out[i+0] = uint8(uint16(rgba[i+2]) * a / 255) // B
		out[i+1] = uint8(uint16(rgba[i+1]) * a / 255) // G
		out[i+2] = uint8(uint16(rgba[i+0]) * a / 255) // R
		out[i+3] = 0
	}
	return out
}

// Present implements core.Driver.Present.
//
// For the X11 backend, Present ensures any pending drawing requests
// have been sent to the server. XGB sends requests immediately, so
// Present acts as a sync point.
func (d *Driver) Present() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.initialized || d.closed {
		return ferror.Errorf("x11", "Present", "not_ready", nil)
	}

	// Request an input focus query as a round-trip sync.
	_, err := xproto.GetInputFocus(d.window.Conn()).Reply()
	if err != nil {
		return ferror.Errorf("x11", "Present", "sync", err)
	}

	d.presentCount++
	d.lastFrameTime = time.Now()
	return nil
}

// Size implements core.Driver.Size.
func (d *Driver) Size() (width, height int) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.window != nil {
		return d.window.Size()
	}
	return d.cfg.Width, d.cfg.Height
}

// WindowID returns the X11 window ID of the driver's window as a uintptr.
// Returns 0 if the driver is not initialized or the window is nil.
func (d *Driver) WindowID() uintptr {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.window == nil {
		return 0
	}
	return uintptr(d.window.Window())
}

// Close implements core.Driver.Close.
func (d *Driver) Close() error {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return nil
	}
	d.closed = true
	d.initialized = false
	close(d.stopCh)
	w := d.window
	d.window = nil
	restoreFocus := d.hasPrevFocus
	prevFocus := d.prevFocus
	prevRevertTo := d.prevRevertTo
	d.mu.Unlock()

	// Restore keyboard focus to the previously focused window. Override-redirect
	// popups stole focus on open; the WM does not track them, so we must hand it
	// back. Must run before w.Close() closes the X connection.
	//
	// Closing the window closes the X connection, which unblocks any pending
	// WaitForEvent call in the polling goroutine. The goroutine captures the
	// connection at start (not via d.window), so there is no race on d.window.
	var err error
	if w != nil {
		if restoreFocus {
			if ferr := w.RestoreInputFocus(prevFocus, prevRevertTo); ferr != nil {
				core.EmitError("x11 popup focus restore", ferr)
			}
		}
		err = w.Close()
	}
	d.pollWg.Wait()
	return err
}

// SetCursor implements core.Driver.SetCursor.
func (d *Driver) SetCursor(shape core.CursorShape) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.initialized || d.closed {
		return ferror.Errorf("x11", "SetCursor", "not_ready", nil)
	}

	if d.window == nil {
		return ferror.Errorf("x11", "SetCursor", "no_window", nil)
	}

	_ = d.seams.MapCursor(shape)

	// Full implementation would create an X11 cursor and set it
	// via xproto.ChangeWindowAttributes with CwCursor. For this
	// milestone, the cursor is mapped via the seam only.

	return nil
}

// Clipboard implements core.Driver.Clipboard.
func (d *Driver) Clipboard() core.Clipboard {
	return d.clipboard
}

// Chan returns the clipboard's async event channel.
// SelectionNotify events are delivered through this channel.
func (d *Driver) Chan() <-chan core.Event {
	cb, ok := d.clipboard.(Clipboard)
	if !ok {
		return nil
	}
	return cb.Chan()
}

// CreateImage implements core.Driver.CreateImage.
func (d *Driver) CreateImage(_ core.ImageData) (core.ImageRef, error) {
	return nil, ferror.Sentinel("x11", "CreateImage", "no_XRender")
}

// CaptureWindow reads back the rendered pixels of the X11 window via
// GetImage and returns them as an RGBA PixelBuffer. The returned buffer
// can be saved as PNG via renderer/headless.SavePNG.
//
// This is used by --snapshot mode to capture the X11 window contents
// after rendering one frame through the real X11 pipeline.
//
// Returns an error if the driver is not initialised, the window is nil,
// or the GetImage X11 request fails.
func (d *Driver) CaptureWindow() (*adapter.PixelBuffer, error) {
	d.mu.Lock()

	if !d.initialized || d.closed || d.window == nil {
		d.mu.Unlock()
		return nil, ferror.Errorf("x11", "CaptureWindow", "not_ready", nil)
	}

	conn := d.window.Conn()
	screen := d.window.Screen()
	w, h := d.window.Size()
	gc := d.window.GC()

	d.mu.Unlock()

	// Create a temporary pixmap and copy the window contents into it,
	// then use GetImage on the pixmap (avoids BadMatch on Xvfb).
	pid, err := xproto.NewPixmapId(conn)
	if err != nil {
		return nil, ferror.Errorf("x11", "CaptureWindow", "NewPixmapId", err)
	}
	if err := xproto.CreatePixmapChecked(conn, screen.RootDepth, pid, xproto.Drawable(screen.Root), uint16(w), uint16(h)).Check(); err != nil {
		return nil, ferror.Errorf("x11", "CaptureWindow", "CreatePixmap", err)
	}
	defer xproto.FreePixmap(conn, pid)

	// Copy window contents to pixmap (X11 CopyArea).
	if err := xproto.CopyAreaChecked(conn, xproto.Drawable(d.window.Window()), xproto.Drawable(pid), gc, 0, 0, 0, 0, uint16(w), uint16(h)).Check(); err != nil {
		return nil, ferror.Errorf("x11", "CaptureWindow", "CopyArea", err)
	}

	// Sync.
	if _, err := xproto.GetInputFocus(conn).Reply(); err != nil {
		return nil, ferror.Errorf("x11", "CaptureWindow", "sync", err)
	}

	// Read from pixmap.
	reply, err := xproto.GetImage(
		conn,
		xproto.ImageFormatZPixmap,
		xproto.Drawable(pid),
		0, 0,
		uint16(w), uint16(h),
		0xFFFFFFFF,
	).Reply()
	if err != nil {
		return nil, ferror.Errorf("x11", "CaptureWindow", "GetImage", err)
	}

	buf := adapter.NewPixelBuffer(w, h)
	getImageDataToRGBA(buf.Pixels, reply.Data, w, h, reply.Depth)
	return buf, nil
}

// RenderAndCapture renders layout.DrawOps into an offscreen pixmap and
// captures the result as an RGBA PixelBuffer. This is the core of the X11
// --snapshot path: ops are drawn via xproto primitives (PolyFillRectangle)
// into a temporary pixmap, then pixels are read back via GetImage.
//
// Using a pixmap avoids BadMatch issues with Xvfb (which does not expose
// mapped windows) and keeps the rendering offscreen.
//
// The returned PixelBuffer can be saved as PNG via renderer/headless.SavePNG.
//
// Returns an error if the driver is not ready, rendering fails, or the
// GetImage request fails.
func (d *Driver) RenderAndCapture(ops []layout.DrawOp) (*adapter.PixelBuffer, error) {
	d.mu.Lock()

	if !d.initialized || d.closed || d.window == nil {
		d.mu.Unlock()
		return nil, ferror.Errorf("x11", "RenderAndCapture", "not_ready", nil)
	}

	conn := d.window.Conn()
	screen := d.window.Screen()
	gc := d.window.GC()
	w, h := d.window.Size()

	d.mu.Unlock()

	// Create an offscreen pixmap with the same depth as the root window.
	pid, err := xproto.NewPixmapId(conn)
	if err != nil {
		return nil, ferror.Errorf("x11", "RenderAndCapture", "NewPixmapId", err)
	}
	if err := xproto.CreatePixmapChecked(conn, screen.RootDepth, pid, xproto.Drawable(screen.Root), uint16(w), uint16(h)).Check(); err != nil {
		return nil, ferror.Errorf("x11", "RenderAndCapture", "CreatePixmap", err)
	}
	defer xproto.FreePixmap(conn, pid)

	// Render each draw op as a filled rectangle into the pixmap.
	for _, op := range ops {
		switch op.Kind {
		case layout.DrawOpRect, layout.DrawOpBorder:
			x := int16(math.Round(op.Rect.X))
			y := int16(math.Round(op.Rect.Y))
			ww := uint16(math.Round(op.Rect.Width))
			hh := uint16(math.Round(op.Rect.Height))
			if ww == 0 || hh == 0 {
				continue
			}
			xproto.ChangeGC(conn, gc, xproto.GcForeground, []uint32{0x808080})
			if err := xproto.PolyFillRectangleChecked(conn, xproto.Drawable(pid), gc, []xproto.Rectangle{
				{X: x, Y: y, Width: ww, Height: hh},
			}).Check(); err != nil {
				return nil, ferror.Errorf("x11", "RenderAndCapture", "render", err)
			}
		case layout.DrawOpText, layout.DrawOpImage, layout.DrawOpClip, layout.DrawOpClipPop:
		}
	}

	// Sync to ensure X server has processed all drawing commands.
	if _, err := xproto.GetInputFocus(conn).Reply(); err != nil {
		return nil, ferror.Errorf("x11", "RenderAndCapture", "sync", err)
	}

	// Capture pixmap pixels via GetImage. Pixmaps always work with
	// GetImage (no BadMatch as with unmapped windows).
	reply, err := xproto.GetImage(
		conn,
		xproto.ImageFormatZPixmap,
		xproto.Drawable(pid),
		0, 0,
		uint16(w), uint16(h),
		0xFFFFFFFF,
	).Reply()
	if err != nil {
		return nil, ferror.Errorf("x11", "RenderAndCapture", "GetImage", err)
	}

	buf := adapter.NewPixelBuffer(w, h)
	getImageDataToRGBA(buf.Pixels, reply.Data, w, h, reply.Depth)
	return buf, nil
}

// getImageDataToRGBA converts raw X11 GetImage pixel data (BGR/BGRA,
// little-endian TrueColor format) into RGBA. The output buffer must be
// exactly width * height * 4 bytes.
//
// X11 ZPixmap format on little-endian TrueColor stores each pixel as a
// 32-bit word where:
//   - byte 0 = Blue
//   - byte 1 = Green
//   - byte 2 = Red
//   - byte 3 = Alpha (depth 32) or unused/padding (depth 24)
//
// For depth 24, alpha is set to 255.
func getImageDataToRGBA(out, raw []byte, width, height int, depth byte) {
	stride := width * 4
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			srcIdx := y*stride + x*4
			dstIdx := (y*width + x) * 4

			out[dstIdx+0] = raw[srcIdx+2] // R
			out[dstIdx+1] = raw[srcIdx+1] // G
			out[dstIdx+2] = raw[srcIdx+0] // B

			if depth >= 32 {
				out[dstIdx+3] = raw[srcIdx+3] // A
			} else {
				out[dstIdx+3] = 255 // fully opaque
			}
		}
	}
}

// Diagnostics implements core.Driver.Diagnostics.
func (d *Driver) Diagnostics() core.Metrics {
	d.mu.Lock()
	defer d.mu.Unlock()
	return core.Metrics{}
}

// startPolling launches a goroutine that reads X11 events from the
// connection and pushes them into the event channel.
//
// The connection is captured once at start so the goroutine never
// accesses d.window, avoiding a data race with Close which nils
// d.window and closes the window/connection.
//
// Must be called with d.mu held.
func (d *Driver) startPolling() {
	conn := d.window.Conn()
	clip := d.clipboard

	d.pollWg.Add(1)
	go func() {
		defer d.pollWg.Done()
		for {
			select {
			case <-d.stopCh:
				return
			default:
			}

			ev, err := conn.WaitForEvent()
			if err != nil {
				return
			}
			if ev == nil {
				continue
			}
			if routeClipboardXEventAsync(clip, ev) {
				continue
			}

			select {
			case d.eventCh <- ev:
			default:
			}
		}
	}()
}

// processX11Event converts an X11 event to a core.Event with typed
// payload and adds it to the event queue. Handles close events
// (WM_DELETE_WINDOW) by emitting a core.EventClose. Routes selection
// events to the clipboard adapter.
//
// Must be called with d.mu held.
func routeClipboardXEventAsync(clip core.Clipboard, xev xgb.Event) bool {
	cb, ok := clip.(Clipboard)
	if !ok {
		return false
	}
	switch ev := xev.(type) {
	case xproto.SelectionNotifyEvent:
		cb.HandleSelectionNotifyEvent(ev)
		return true
	case xproto.SelectionClearEvent:
		cb.HandleSelectionClearEvent(ev)
		return true
	default:
		return false
	}
}

func routeClipboardXEvent(clip core.Clipboard, xev xgb.Event) bool {
	if routeClipboardXEventAsync(clip, xev) {
		return true
	}
	cb, ok := clip.(Clipboard)
	if !ok {
		return false
	}
	if ev, ok := xev.(xproto.SelectionRequestEvent); ok {
		cb.HandleSelectionRequestEvent(ev)
		return true
	}
	return false
}

func pointerButtonMaskDown(mask uint16) bool {
	const buttons = uint16(xproto.KeyButMaskButton1 |
		xproto.KeyButMaskButton2 |
		xproto.KeyButMaskButton3 |
		xproto.KeyButMaskButton4 |
		xproto.KeyButMaskButton5)
	return mask&buttons != 0
}

func pointInsideWindow(rootX, rootY, windowX, windowY, width, height int) bool {
	return rootX >= windowX && rootY >= windowY && rootX < windowX+width && rootY < windowY+height
}

func isPointerX11Event(eventType int) bool {
	switch eventType {
	case ButtonPress, ButtonRelease, MotionNotify, EnterNotify, LeaveNotify:
		return true
	default:
		return false
	}
}

func (d *Driver) localizePointerX11Event(evt *X11Event) {
	if evt == nil || !isPointerX11Event(evt.Type) {
		return
	}
	bounds, err := d.windowRootBounds()
	if err != nil {
		core.EmitError("x11 pointer localize", err)
		return
	}
	if !bounds.ok {
		return
	}
	rootX := int(evt.RootX)
	rootY := int(evt.RootY)
	if !pointInsideWindow(rootX, rootY, bounds.x, bounds.y, bounds.width, bounds.height) {
		return
	}
	evt.EventX = int16(rootX - bounds.x)
	evt.EventY = int16(rootY - bounds.y)
}

func (d *Driver) enableOutsideClickClose() {
	if d.window == nil {
		return
	}
	conn := d.window.Conn()
	screen := d.window.Screen()
	if conn == nil || screen == nil {
		return
	}

	modifiers := []uint16{0, xproto.ModMaskLock, xproto.ModMask2, xproto.ModMaskLock | xproto.ModMask2}
	for _, mod := range modifiers {
		if err := xproto.GrabButtonChecked(
			conn,
			true,
			screen.Root,
			uint16(xproto.EventMaskButtonPress),
			xproto.GrabModeAsync,
			xproto.GrabModeAsync,
			xproto.WindowNone,
			xproto.CursorNone,
			xproto.ButtonIndexAny,
			mod,
		).Check(); err != nil {
			core.EmitError("x11 outside click grab", ferror.ErrorfWith("x11", "EnableOutsideClickClose", err, "modifier=%d", mod))
		}
	}
}

type windowRootBounds struct {
	x      int
	y      int
	width  int
	height int
	ok     bool
}

func (d *Driver) windowRootBounds() (windowRootBounds, error) {
	if d.window == nil {
		return windowRootBounds{}, nil
	}
	conn := d.window.Conn()
	screen := d.window.Screen()
	if conn == nil || screen == nil {
		return windowRootBounds{}, nil
	}

	origin, err := xproto.TranslateCoordinates(conn, d.window.Window(), screen.Root, 0, 0).Reply()
	if err != nil {
		return windowRootBounds{}, ferror.Errorf("x11", "CloseOnOutsideClick", "TranslateCoordinates", err)
	}
	if origin == nil || !origin.SameScreen {
		return windowRootBounds{}, nil
	}

	width, height := d.window.Size()
	return windowRootBounds{x: int(origin.DstX), y: int(origin.DstY), width: width, height: height, ok: true}, nil
}

func (d *Driver) closeOnOutsideRootPoint(rootX, rootY int16) (bool, error) {
	if !d.cfg.CloseOnOutsideClick {
		return false, nil
	}
	bounds, err := d.windowRootBounds()
	if err != nil || !bounds.ok {
		return false, err
	}
	return !pointInsideWindow(int(rootX), int(rootY), bounds.x, bounds.y, bounds.width, bounds.height), nil
}

func (d *Driver) closeOnOutsidePointerFocusOut() (bool, error) {
	if !d.cfg.CloseOnOutsideClick || d.window == nil {
		return false, nil
	}
	conn := d.window.Conn()
	screen := d.window.Screen()
	if conn == nil || screen == nil {
		return false, nil
	}

	pointer, err := xproto.QueryPointer(conn, screen.Root).Reply()
	if err != nil {
		return false, ferror.Errorf("x11", "CloseOnOutsideClick", "QueryPointer", err)
	}
	if pointer == nil || !pointer.SameScreen || !pointerButtonMaskDown(pointer.Mask) {
		return false, nil
	}

	return d.closeOnOutsideRootPoint(pointer.RootX, pointer.RootY)
}

func (d *Driver) processX11Event(xev xgb.Event) {
	if cm, ok := xev.(xproto.ClientMessageEvent); ok {
		if isDeleteWindowEvent(cm) {
			d.events = append(d.events, core.Event{
				Type: core.EventClose,
			})
			return
		}
		return
	}

	// Route selection events to clipboard.
	if routeClipboardXEvent(d.clipboard, xev) {
		return
	}

	if bp, ok := xev.(xproto.ButtonPressEvent); ok && d.cfg.CloseOnOutsideClick {
		closeWindow, err := d.closeOnOutsideRootPoint(bp.RootX, bp.RootY)
		if err != nil {
			core.EmitError("x11 outside click close", err)
		} else if closeWindow {
			d.events = append(d.events, core.Event{Type: core.EventClose})
			return
		}
	}

	if _, ok := xev.(xproto.FocusOutEvent); ok && d.cfg.CloseOnOutsideClick {
		closeWindow, err := d.closeOnOutsidePointerFocusOut()
		if err != nil {
			core.EmitError("x11 outside click close", err)
		} else if closeWindow {
			d.events = append(d.events, core.Event{Type: core.EventClose})
			return
		}
	}

	x11Ev := xgbEventToX11Event(xev)
	if x11Ev == nil {
		return
	}

	if x11Ev.Type == ConfigureNotify && d.window != nil {
		d.window.setSize(x11Ev.Width, x11Ev.Height)
		d.cfg.Width = x11Ev.Width
		d.cfg.Height = x11Ev.Height
	}

	// MappingNotify: keyboard layout changed; refresh the keymap.
	if x11Ev.Type == MappingNotify && d.keymap != nil {
		km, err := keysym.NewKeymap(d.window.Conn())
		if err == nil {
			d.keymap = km
		}
		return
	}

	d.localizePointerX11Event(x11Ev)
	ne := d.seams.NormalizeEvent(*x11Ev)

	// FocusOut: reset dead‑key compositor state.
	if ne.EventType == core.EventBlur && d.keymap != nil {
		d.keymap.ResetDead()
	}

	e := core.Event{
		Type: ne.EventType,
		Data: d.normalizeToTyped(ne),
	}
	d.events = append(d.events, e)
}

// normalizeToTyped converts a NormalizedEvent into a typed core event
// payload (PointerEventData or KeyEventData). Non-pointer/non-key events
// return the NormalizedEvent as-is for backwards consumption.
// QueueEvent enqueues an automation/test event for the next Poll cycle.
func (d *Driver) QueueEvent(evt core.Event) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.events = append(d.events, evt)
}

func (d *Driver) normalizeToTyped(ne NormalizedEvent) core.EventPayload {
	switch ne.EventType {
	case core.EventClick, core.EventPointer, core.EventScroll:
		return core.PointerEventData{
			X:       float64(ne.X),
			Y:       float64(ne.Y),
			Button:  int(ne.Button),
			Buttons: ne.Buttons,
			Source:  "x11",
		}
	case core.EventKeyDown, core.EventKeyUp:
		r, k := d.keymapLookup(ne.Keycode, ne.State)
		return core.KeyEventData{
			Rune: r,
			Key:  k,
			Code: ne.Keycode,
			// Modifiers: populated by pipeline updateModifiers.
			Source: "x11",
		}
	default:
		return ne
	}
}

// isDeleteWindowEvent checks whether a ClientMessage event is a
// WM_DELETE_WINDOW close request.
func isDeleteWindowEvent(ev xproto.ClientMessageEvent) bool {
	delWin := AtomDeleteWindow
	if delWin == 0 {
		return false
	}
	if ev.Type == delWin {
		return true
	}
	if len(ev.Data.Data32) > 0 && ev.Data.Data32[0] == uint32(delWin) {
		return true
	}
	return false
}

// keymapLookup resolves a keycode+state to (rune, keyName) using the
// driver's Keymap. Falls back to the static US‑QWERTY Lookup when no
// Keymap is available.
func (d *Driver) keymapLookup(keycode uint, state uint16) (rune, string) {
	if d.keymap != nil {
		return d.keymap.Lookup(keycode, state)
	}
	return keysym.Lookup(keycode, state)
}

// xgbEventToX11Event converts an xgb.Event to an X11Event for
// normalisation. Returns nil for unknown/unhandled event types.
func xgbEventToX11Event(ev xgb.Event) *X11Event {
	switch e := ev.(type) {
	case xproto.MappingNotifyEvent:
		return &X11Event{
			Type: MappingNotify,
		}

	case xproto.KeyPressEvent:
		return &X11Event{
			Type:    KeyPress,
			Window:  uint(e.Event),
			Detail:  int(e.Detail),
			Keycode: uint(e.Detail),
			State:   e.State,
			EventX:  e.EventX,
			EventY:  e.EventY,
		}

	case xproto.KeyReleaseEvent:
		return &X11Event{
			Type:    KeyRelease,
			Window:  uint(e.Event),
			Detail:  int(e.Detail),
			Keycode: uint(e.Detail),
			State:   e.State,
			EventX:  e.EventX,
			EventY:  e.EventY,
		}

	case xproto.ButtonPressEvent:
		return &X11Event{
			Type:   ButtonPress,
			Window: uint(e.Event),
			Detail: int(e.Detail),
			RootX:  e.RootX,
			RootY:  e.RootY,
			EventX: e.EventX,
			EventY: e.EventY,
			State:  e.State,
			Button: uint8(e.Detail),
		}

	case xproto.ButtonReleaseEvent:
		return &X11Event{
			Type:   ButtonRelease,
			Window: uint(e.Event),
			Detail: int(e.Detail),
			RootX:  e.RootX,
			RootY:  e.RootY,
			EventX: e.EventX,
			EventY: e.EventY,
			State:  e.State,
			Button: uint8(e.Detail),
		}

	case xproto.MotionNotifyEvent:
		return &X11Event{
			Type:   MotionNotify,
			Window: uint(e.Event),
			RootX:  e.RootX,
			RootY:  e.RootY,
			EventX: e.EventX,
			EventY: e.EventY,
			State:  e.State,
		}

	case xproto.EnterNotifyEvent:
		return &X11Event{
			Type:   EnterNotify,
			Window: uint(e.Event),
			Detail: int(e.Detail),
			EventX: e.EventX,
			EventY: e.EventY,
		}

	case xproto.LeaveNotifyEvent:
		return &X11Event{
			Type:   LeaveNotify,
			Window: uint(e.Event),
			Detail: int(e.Detail),
			EventX: e.EventX,
			EventY: e.EventY,
		}

	case xproto.FocusInEvent:
		return &X11Event{
			Type:   FocusIn,
			Window: uint(e.Event),
			Detail: int(e.Detail),
		}

	case xproto.FocusOutEvent:
		return &X11Event{
			Type:   FocusOut,
			Window: uint(e.Event),
			Detail: int(e.Detail),
		}

	case xproto.ExposeEvent:
		return &X11Event{
			Type:   Expose,
			Window: uint(e.Window),
			Width:  int(e.Width),
			Height: int(e.Height),
		}

	case xproto.DestroyNotifyEvent:
		return &X11Event{
			Type:   DestroyNotify,
			Window: uint(e.Window),
		}

	case xproto.ConfigureNotifyEvent:
		return &X11Event{
			Type:   ConfigureNotify,
			Window: uint(e.Window),
			Width:  int(e.Width),
			Height: int(e.Height),
			EventX: e.X,
			EventY: e.Y,
		}

	case xproto.MapNotifyEvent:
		return &X11Event{
			Type:   MapNotify,
			Window: uint(e.Window),
		}

	case xproto.UnmapNotifyEvent:
		return &X11Event{
			Type:   UnmapNotify,
			Window: uint(e.Window),
		}

	default:
		return nil
	}
}

type monitorGeometry struct {
	x int
	y int
	w int
	h int
}

// resolveMonitorGeometry returns the monitor area used for window positioning.
// Explicit WindowConfig monitor geometry wins. Otherwise RandR/Xinerama monitor
// geometry is used so popups center inside one physical monitor instead of the
// full virtual desktop. The screen/workarea query is only a last fallback.
func resolveMonitorGeometry(conn *xgb.Conn, screen *xproto.ScreenInfo, config core.WindowConfig) monitorGeometry {
	if config.MonitorW > 0 && config.MonitorH > 0 {
		return monitorGeometry{x: config.MonitorX, y: config.MonitorY, w: config.MonitorW, h: config.MonitorH}
	}

	fallback := fallbackMonitorGeometry(conn, screen)
	randrMonitors, primaryIdx := randrMonitorGeometries(conn, screen)
	xineramaMonitors := xineramaMonitorGeometries(conn)
	monitors := randrMonitors
	if len(xineramaMonitors) > 1 && len(randrMonitors) <= 1 {
		monitors = xineramaMonitors
		primaryIdx = -1
	}
	if len(monitors) == 0 {
		return fallback
	}
	activeX, activeY, activeOK := queryActiveWindowCenter(conn, screen)
	px, py, pointerOK := queryRootPointer(conn, screen)
	return chooseMonitorGeometry(monitors, activeX, activeY, activeOK, px, py, pointerOK, primaryIdx, fallback)
}

func fallbackMonitorGeometry(conn *xgb.Conn, screen *xproto.ScreenInfo) monitorGeometry {
	sw, sh, err := GetPrimaryScreenGeometry(conn, screen)
	if err != nil || sw <= 0 {
		sw = 1920
	}
	if err != nil || sh <= 0 {
		sh = 1080
	}
	return monitorGeometry{w: sw, h: sh}
}

func randrMonitorGeometries(conn *xgb.Conn, screen *xproto.ScreenInfo) ([]monitorGeometry, int) {
	if conn == nil || screen == nil {
		return nil, -1
	}
	if err := randr.Init(conn); err != nil {
		return nil, -1
	}
	resources, err := randr.GetScreenResources(conn, screen.Root).Reply()
	if err != nil {
		return nil, -1
	}
	primaryOutput := randr.Output(0)
	if primary, err := randr.GetOutputPrimary(conn, screen.Root).Reply(); err == nil && primary != nil {
		primaryOutput = primary.Output
	}

	monitors := make([]monitorGeometry, 0, len(resources.Outputs))
	primaryIdx := -1
	for _, output := range resources.Outputs {
		info, err := randr.GetOutputInfo(conn, output, 0).Reply()
		if err != nil || info == nil || info.Connection != randr.ConnectionConnected || info.Crtc == 0 {
			continue
		}
		crtcInfo, err := randr.GetCrtcInfo(conn, info.Crtc, 0).Reply()
		if err != nil || crtcInfo == nil || crtcInfo.Width == 0 || crtcInfo.Height == 0 {
			continue
		}
		if output == primaryOutput {
			primaryIdx = len(monitors)
		}
		monitors = append(monitors, monitorGeometry{
			x: int(crtcInfo.X),
			y: int(crtcInfo.Y),
			w: int(crtcInfo.Width),
			h: int(crtcInfo.Height),
		})
	}
	return monitors, primaryIdx
}

func xineramaMonitorGeometries(conn *xgb.Conn) []monitorGeometry {
	if conn == nil {
		return nil
	}
	if err := xinerama.Init(conn); err != nil {
		return nil
	}
	reply, err := xinerama.QueryScreens(conn).Reply()
	if err != nil || reply == nil {
		return nil
	}
	monitors := make([]monitorGeometry, 0, len(reply.ScreenInfo))
	for _, info := range reply.ScreenInfo {
		if info.Width == 0 || info.Height == 0 {
			continue
		}
		monitors = append(monitors, monitorGeometry{
			x: int(info.XOrg),
			y: int(info.YOrg),
			w: int(info.Width),
			h: int(info.Height),
		})
	}
	return monitors
}

func queryActiveWindowCenter(conn *xgb.Conn, screen *xproto.ScreenInfo) (int, int, bool) {
	if conn == nil || screen == nil {
		return 0, 0, false
	}
	activeAtom, err := xproto.InternAtom(conn, false, 18, "_NET_ACTIVE_WINDOW").Reply()
	if err != nil || activeAtom == nil {
		return 0, 0, false
	}
	prop, err := xproto.GetProperty(conn, false, screen.Root, activeAtom.Atom, xproto.AtomWindow, 0, 1).Reply()
	if err != nil || prop == nil || prop.Format != 32 || len(prop.Value) < 4 {
		return 0, 0, false
	}
	win := xproto.Window(xgb.Get32(prop.Value[:4]))
	if win == 0 {
		return 0, 0, false
	}
	geo, err := xproto.GetGeometry(conn, xproto.Drawable(win)).Reply()
	if err != nil || geo == nil || geo.Width == 0 || geo.Height == 0 {
		return 0, 0, false
	}
	origin, err := xproto.TranslateCoordinates(conn, win, screen.Root, 0, 0).Reply()
	if err != nil || origin == nil {
		return 0, 0, false
	}
	return int(origin.DstX) + int(geo.Width)/2, int(origin.DstY) + int(geo.Height)/2, true
}

func queryRootPointer(conn *xgb.Conn, screen *xproto.ScreenInfo) (int, int, bool) {
	if conn == nil || screen == nil {
		return 0, 0, false
	}
	reply, err := xproto.QueryPointer(conn, screen.Root).Reply()
	if err != nil || reply == nil {
		return 0, 0, false
	}
	return int(reply.RootX), int(reply.RootY), true
}

func chooseMonitorGeometry(monitors []monitorGeometry, activeX, activeY int, activeOK bool, pointerX, pointerY int, pointerOK bool, primaryIdx int, fallback monitorGeometry) monitorGeometry {
	if len(monitors) == 0 {
		return fallback
	}
	if activeOK {
		for _, mon := range monitors {
			if pointInMonitor(activeX, activeY, mon) {
				return mon
			}
		}
	}
	if pointerOK {
		for _, mon := range monitors {
			if pointInMonitor(pointerX, pointerY, mon) {
				return mon
			}
		}
	}
	if primaryIdx >= 0 && primaryIdx < len(monitors) {
		return monitors[primaryIdx]
	}
	return monitors[0]
}

func pointInMonitor(x, y int, mon monitorGeometry) bool {
	return x >= mon.x && y >= mon.y && x < mon.x+mon.w && y < mon.y+mon.h
}
