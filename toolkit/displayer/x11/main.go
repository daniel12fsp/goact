package x11

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	display "toolkit/displayer"
	"toolkit/log"
	"toolkit/render"
)

// Re-exported types and constants from the displayer package for discoverability.

// Position is an alias for display.Position.
type Position = display.Position

// BarOptions is an alias for display.BarOptions.
type BarOptions = display.BarOptions

// Config is an alias for display.Config.
type Config = display.Config

// BarSurface is an alias for display.BarSurface.
type BarSurface = display.BarSurface

// ClickPoint is an alias for display.ClickPoint.
type ClickPoint = display.ClickPoint

// TrayConfig is an alias for display.TrayConfig.
type TrayConfig = display.TrayConfig

// Bar position constants.
const (
	PositionTop    = display.PositionTop
	PositionBottom = display.PositionBottom
	PositionLeft   = display.PositionLeft
	PositionRight  = display.PositionRight

	DisplayAuto = display.DisplayAuto
	DisplayX11  = display.DisplayX11
)

func x11BackendConstructor() display.Backend {
	return newBackend()
}

// barSurface implements BarSurface for X11 displays.
type barSurface struct {
	conn       x11conn
	window     xproto.Window
	screen     *xproto.ScreenInfo
	width      int
	height     int
	backend    *backend
	appearance *transparentSurface
	x, y       int
	tooltip    *barSurface
}

const (
	eventRetryDelay       = 50 * time.Millisecond
	keySymLeft            = 65361
	keySymRight           = 65363
	keySymShiftArrowLeft  = 0x11000001
	keySymShiftArrowRight = 0x11000002
)

func isTerminalX11EventError(err error) bool {
	if err == nil {
		return false
	}

	lower := strings.ToLower(err.Error())
	terminalPatterns := []string{
		"use of closed network connection",
		"connection reset",
		"broken pipe",
		"bad file descriptor",
	}
	for _, pattern := range terminalPatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}

	return false
}

// newBarSurface creates a new X11 bar surface.
func newBarSurface(conn x11conn, window xproto.Window, screen *xproto.ScreenInfo, width, height int, backend *backend) *barSurface {
	return &barSurface{
		conn:    conn,
		window:  window,
		screen:  screen,
		width:   width,
		height:  height,
		backend: backend,
	}
}

// SetSize updates the bar surface dimensions.
func (s *barSurface) SetSize(width, height int) error {
	s.width = width
	s.height = height
	if s.conn != nil && s.window != 0 {
		s.conn.ConfigureWindow(s.window,
			xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
			[]uint32{safeIntToUint32(width), safeIntToUint32(height)})
	}
	return nil
}

// SetPosition updates the bar surface position.
func (s *barSurface) SetPosition(x, y int) error {
	s.x, s.y = x, y
	if s.conn != nil && s.window != 0 {
		s.conn.ConfigureWindow(s.window,
			xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{safeIntToUint32(x), safeIntToUint32(y)})
	}
	return nil
}

// Show makes the bar surface visible.
func (s *barSurface) Show() error {
	if s.conn != nil && s.window != 0 {
		s.conn.MapWindow(s.window)
		s.conn.ConfigureWindow(s.window, xproto.ConfigWindowStackMode, []uint32{uint32(xproto.StackModeAbove)})
	}
	return nil
}

// Hide makes the bar surface invisible.
func (s *barSurface) Hide() error {
	if s.tooltip != nil {
		if err := s.tooltip.Hide(); err != nil {
			return tooltipError("hide", err)
		}
	}
	if s.conn != nil && s.window != 0 {
		s.conn.UnmapWindow(s.window)
	}
	return nil
}

// Invalidate is a no-op for X11 surfaces.
func (s *barSurface) Invalidate() error {
	return nil
}

// Close destroys the bar window.
func (s *barSurface) Close() error {
	if s.tooltip != nil {
		if err := s.tooltip.Close(); err != nil {
			log.Error("toolkit/displayer/x11: close tooltip", "error", err)
		}
		s.tooltip = nil
	}
	s.releaseAppearance()
	if s.conn != nil && s.window != 0 {
		s.conn.DestroyWindow(s.window)
	}
	return nil
}

// Update renders an image to the bar surface and sets click regions.
func (s *barSurface) Update(img image.Image, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	if s.conn == nil || s.window == 0 {
		return errors.New("not initialized")
	}

	if img == nil {
		return nil
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if width <= 0 || height <= 0 {
		return nil
	}

	rgba, shapeErr := s.prepareImage(img)
	if shapeErr != nil {
		return shapeErr
	}
	log.Debug("x11: Update rendering", "width", width, "height", height)

	gc, err := s.createGC()
	if err != nil {
		return err
	}
	defer s.conn.FreeGC(gc)

	depth := s.imageDepth()
	bitsPerPixel, scanlinePad := x11PixmapFormatForDepth(s.conn, depth)
	pixData := imageToZPixmapWithFormat(rgba, depth, bitsPerPixel, scanlinePad)

	if err := s.putImageChunks(gc, depth, pixData, width, height, bitsPerPixel, scanlinePad); err != nil {
		return err
	}

	s.conn.Sync()

	if s.backend != nil {
		s.backend.setRegions(regions)
		s.backend.mu.Lock()
		s.backend.hoverHandler = hoverHandler
		s.backend.mu.Unlock()
	}

	log.Debug("x11: Update complete with image")
	return nil
}

// GetWidth returns the bar surface width.
func (s *barSurface) GetWidth() int {
	return s.width
}

func (s *barSurface) GetHeight() int {
	return s.height
}

// x11WindowHandle bundles the X11 window with its connection so the
// traybar can issue requests on the same connection as the bar.
type x11WindowHandle struct {
	window      xproto.Window
	conn        x11conn
	eventHookFn func(func(xgb.Event) bool)
}

func (h x11WindowHandle) X11Window() xproto.Window { return h.window }
func (h x11WindowHandle) Conn() x11conn            { return h.conn }
func (h x11WindowHandle) X11Conn() *xgb.Conn {
	if c, ok := h.conn.(*realX11Conn); ok {
		return c.conn
	}
	return nil
}
func (h x11WindowHandle) RegisterTrayEventHandler(handler func(xgb.Event) bool) {
	if h.eventHookFn == nil {
		return
	}
	h.eventHookFn(handler)
}

func (s *barSurface) GetWindow() any {
	return x11WindowHandle{
		window:      s.window,
		conn:        s.conn,
		eventHookFn: s.backend.SetEventHook,
	}
}

func (s *barSurface) GetScreenSize() (int, int) {
	if s.screen == nil {
		return 0, 0
	}
	return int(s.screen.WidthInPixels), int(s.screen.HeightInPixels)
}

func convertToRGBA(src image.Image) *image.RGBA {
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dst.Set(x, y, src.At(x, y))
		}
	}

	return dst
}

func x11PixmapFormatForDepth(conn x11conn, depth uint8) (uint8, uint8) {
	if conn == nil {
		return 32, 32
	}

	setup := conn.SetupInfo()
	for _, f := range setup.PixmapFormats {
		if f.Depth == depth {
			bitsPerPixel := f.BitsPerPixel
			scanlinePad := f.ScanlinePad
			if bitsPerPixel == 0 {
				bitsPerPixel = 32
			}
			if scanlinePad == 0 {
				scanlinePad = 32
			}
			return bitsPerPixel, scanlinePad
		}
	}

	return 32, 32
}

func imageToZPixmapWithFormat(rgba *image.RGBA, depth, bitsPerPixel, scanlinePad uint8) []byte {
	bounds := rgba.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil
	}

	paddedRowBytes := zPixmapRowStride(width, bitsPerPixel, scanlinePad)
	bytesPerPixel := int((bitsPerPixel + 7) / 8)
	if bytesPerPixel <= 0 {
		bytesPerPixel = 4
	}

	data := make([]byte, paddedRowBytes*height)

	for y := 0; y < height; y++ {
		rowStart := y * paddedRowBytes
		for x := 0; x < width; x++ {
			pixelStart := rowStart + x*bytesPerPixel
			c := rgba.RGBAAt(x, y)
			data[pixelStart+0] = c.B
			if bytesPerPixel > 1 {
				data[pixelStart+1] = c.G
			}
			if bytesPerPixel > 2 {
				data[pixelStart+2] = c.R
			}
			if bytesPerPixel > 3 {
				if depth == 32 {
					data[pixelStart+3] = c.A
				} else {
					data[pixelStart+3] = 0
				}
			}
		}
	}

	return data
}

func zPixmapRowStride(width int, bitsPerPixel, scanlinePad uint8) int {
	if width <= 0 {
		return 0
	}

	bytesPerPixel := int((bitsPerPixel + 7) / 8)
	if bytesPerPixel <= 0 {
		bytesPerPixel = 4
	}

	padBytes := int((scanlinePad + 7) / 8)
	if padBytes <= 0 {
		padBytes = 4
	}

	rawRowBytes := width * bytesPerPixel
	paddedRowBytes := rawRowBytes
	remainder := paddedRowBytes % padBytes
	if remainder != 0 {
		paddedRowBytes += padBytes - remainder
	}

	return paddedRowBytes
}

func maxPutImageRows(conn x11conn, rowStride int) int {
	if rowStride <= 0 {
		return 1
	}

	const putImageHeaderBytes = 24
	maxRequestBytes := 262140
	if conn != nil {
		setup := conn.SetupInfo()
		if setup != nil && setup.MaximumRequestLength > 0 {
			maxRequestBytes = int(setup.MaximumRequestLength) * 4
		}
	}

	payloadLimit := maxRequestBytes - putImageHeaderBytes
	if payloadLimit < rowStride {
		return 1
	}

	rows := payloadLimit / rowStride
	if rows <= 0 {
		return 1
	}
	return rows
}

func (s *barSurface) createGC() (xproto.Gcontext, error) {
	gc, err := s.conn.NewGcontextID()
	if err != nil {
		log.Error("x11: failed to create gc", "error", err)
		return 0, err
	}
	if err := s.conn.CreateGCChecked(gc, xproto.Drawable(s.window), 0, nil); err != nil {
		log.Error("x11: failed to create gc", "error", err)
		return 0, err
	}
	return gc, nil
}

func (s *barSurface) putImageChunks(gc xproto.Gcontext, depth byte, pixData []byte, width, height int, bitsPerPixel, scanlinePad uint8) error {
	rowStride := zPixmapRowStride(width, bitsPerPixel, scanlinePad)
	maxRows := maxPutImageRows(s.conn, rowStride)
	for y := 0; y < height; y += maxRows {
		chunkRows := maxRows
		if remaining := height - y; remaining < chunkRows {
			chunkRows = remaining
		}
		start := y * rowStride
		chunk := pixData[start : start+chunkRows*rowStride]
		if err := s.conn.PutImageChecked(xproto.ImageFormatZPixmap, xproto.Drawable(s.window), gc,
			safeIntToUint16(width), safeIntToUint16(chunkRows), 0, safeIntToInt16(y), 0, depth, chunk); err != nil {
			log.Error("x11: failed to put image", "error", err, "depth", depth, "bits_per_pixel", bitsPerPixel, "scanline_pad", scanlinePad, "row_stride", rowStride, "chunk_rows", chunkRows)
			return err
		}
	}
	return nil
}

type backend struct {
	config        *Config
	conn          x11conn
	screen        *xproto.ScreenInfo
	minKeycode    xproto.Keycode
	maxKeycode    xproto.Keycode
	keysymsPerKey uint8
	keysyms       []xproto.Keysym
	barWindow     xproto.Window
	barWidth      int
	barHeight     int
	closed        bool
	surface       *barSurface
	regions       []render.ClickRegion
	clickHandler  func(interface{}) error
	hoverHandler  func(int, int, string)
	popupHandler  func(int, int, int)
	popupBounds   image.Rectangle
	keyHandler    func(uint32) error
	defaultCursor xproto.Cursor
	pointerCursor xproto.Cursor
	pointerActive bool
	previousFocus xproto.Window
	havePrevFocus bool
	mu            sync.RWMutex
	eventHook     func(xgb.Event) bool
}

const (
	x11CursorGlyphHand2   = 60
	x11CursorGlyphLeftPtr = 68
)

func newBackend() *backend {
	return &backend{}
}

// newX11BackendWithConn creates a backend with a pre-configured connection (for testing).
func newX11BackendWithConn(c x11conn) *backend {
	return &backend{conn: c}
}

func (b *backend) Name() string {
	return "x11"
}

func (b *backend) Init(cfg *display.Config) error {
	b.config = cfg

	// Use pre-configured connection if set (for testing), otherwise create real one.
	if b.conn == nil {
		conn, err := connectX11("")
		if err != nil {
			return fmt.Errorf("toolkit/displayer/x11: connect: %w", err)
		}
		b.conn = newRealX11Conn(conn)
	}

	setup := b.conn.SetupInfo()
	if len(setup.Roots) == 0 {
		return errors.New("no X11 screens available")
	}
	b.screen = &setup.Roots[0]
	b.minKeycode = setup.MinKeycode
	b.maxKeycode = setup.MaxKeycode
	b.refreshKeyboardMapping()

	b.barHeight = cfg.Height
	if b.barHeight <= 0 {
		b.barHeight = 30
	}

	return nil
}

func (b *backend) CreateBar(opts display.BarOptions) (display.BarSurface, error) {
	x, y, width, height := barGeometryForPosition(b.screen, opts)
	b.barWidth = width
	b.barHeight = height

	bgColor := b.screen.BlackPixel
	if opts.Background != 0 {
		bgColor = opts.Background
	}

	windowID, err := b.conn.NewWindowID()
	if err != nil {
		return nil, err
	}

	overrideRedirect := uint32(0)
	if opts.WindowRole == "" || opts.WindowRole == display.WindowRoleBar {
		overrideRedirect = 1
	}

	appearance, err := b.createSurfaceWindow(windowID, opts, x, y, width, height, bgColor, overrideRedirect)
	if err != nil {
		return nil, err
	}

	b.applyWindowProperties(windowID, opts, x, y, width, height)

	log.Info("x11: created bar window",
		"window", windowID,
		"monitor_id", opts.MonitorID,
		"geometry", fmt.Sprintf("%dx%d+%d+%d", width, height, x, y),
		"position", opts.Position,
		"role", opts.WindowRole,
		"screen_size", fmt.Sprintf("%dx%d", int(b.screen.WidthInPixels), int(b.screen.HeightInPixels)),
	)

	if err := b.initCursors(windowID); err != nil {
		log.Warn("x11: failed to initialize cursors", "error", err)
	}

	b.barWindow = windowID
	surface := newBarSurface(b.conn, windowID, b.screen, width, height, b)
	surface.appearance = appearance
	surface.x, surface.y = x, y
	b.surface = surface
	return surface, nil
}

func (b *backend) applyWindowProperties(window xproto.Window, opts display.BarOptions, x, y, width, height int) {
	b.applyWMName(window, opts.WindowName)
	b.applyWMPID(window)
	b.applyWMClass(window, opts.InstanceName, opts.WindowClass)
	b.applyWindowType(window, opts, x, y, width, height)
	b.applyWMNormalHints(window, x, y, width, height)
}

func (b *backend) changeProp(window xproto.Window, prop, typ xproto.Atom, format byte, data []byte) {
	dataLen := safeLenToUint32(len(data) / (int(format) / 8))
	if err := b.conn.ChangePropertyChecked(xproto.PropModeReplace, window, prop, typ, format, dataLen, data); err != nil {
		log.Warn("x11: ChangeProperty failed", "window", window, "error", err)
	}
}

func (b *backend) applyWMName(window xproto.Window, name string) {
	if name == "" {
		return
	}
	b.changeProp(window, xproto.AtomWmName, xproto.AtomString, 8, []byte(name))
}

func (b *backend) applyWMPID(window xproto.Window) {
	pidAtom, err := b.internAtom("_NET_WM_PID")
	if err != nil || pidAtom == 0 {
		return
	}
	pid := safeIntToUint32(os.Getpid())
	b.changeProp(window, pidAtom, xproto.AtomCardinal, 32, uint32ToLE(pid))
}

func (b *backend) applyWMClass(window xproto.Window, instance, class string) {
	if instance == "" && class == "" {
		return
	}
	if instance == "" {
		instance = "ui_toolkit"
	}
	if class == "" {
		class = "Bar"
	}
	classProp := append([]byte(instance), 0)
	classProp = append(classProp, []byte(class)...)
	b.changeProp(window, xproto.AtomWmClass, xproto.AtomString, 8, classProp)
}

func (b *backend) applyWindowType(window xproto.Window, opts display.BarOptions, x, y, width, height int) {
	if opts.WindowRole == "" || opts.WindowRole == display.WindowRoleBar {
		b.applyBarWindowType(window, opts, x, y, width, height)
		return
	}
	atom, err := b.internAtom("_NET_WM_WINDOW_TYPE")
	if err != nil || atom == 0 {
		return
	}
	windowTypeAtom, err := b.windowTypeAtom(opts.WindowRole)
	if err != nil || windowTypeAtom == 0 {
		return
	}
	data := uint32ToLE(uint32(windowTypeAtom))
	b.changeProp(window, atom, xproto.AtomAtom, 32, data)
}

func (b *backend) applyBarWindowType(window xproto.Window, opts display.BarOptions, x, y, width, height int) {
	atom, err := b.internAtom("_NET_WM_WINDOW_TYPE")
	if err == nil && atom != 0 {
		dockAtom, err := b.internAtom("_NET_WM_WINDOW_TYPE_DOCK")
		if err == nil && dockAtom != 0 {
			data := uint32ToLE(uint32(dockAtom))
			b.changeProp(window, atom, xproto.AtomAtom, 32, data)
		}
	}

	desktopAtom, err := b.internAtom("_NET_WM_DESKTOP")
	if err == nil && desktopAtom != 0 {
		allDesktops := uint32(0xFFFFFFFF)
		b.changeProp(window, desktopAtom, xproto.AtomCardinal, 32, uint32ToLE(allDesktops))
	}

	stateAtom, err := b.internAtom("_NET_WM_STATE")
	if err == nil && stateAtom != 0 {
		b.applyBarState(window, stateAtom, opts.Position)
	}

	b.applyBarStrut(window, opts.Position, x, y, width, height)
}

func (b *backend) applyBarState(window xproto.Window, stateAtom xproto.Atom, pos display.Position) {
	stickyAtom, stickyErr := b.internAtom("_NET_WM_STATE_STICKY")
	skipTaskbarAtom, taskErr := b.internAtom("_NET_WM_STATE_SKIP_TASKBAR")
	skipPagerAtom, pagerErr := b.internAtom("_NET_WM_STATE_SKIP_PAGER")
	aboveAtom, aboveErr := b.internAtom("_NET_WM_STATE_ABOVE")
	maximizedState := "_NET_WM_STATE_MAXIMIZED_VERT"
	if pos == PositionLeft || pos == PositionRight {
		maximizedState = "_NET_WM_STATE_MAXIMIZED_HORZ"
	}
	maximizedAtom, maxErr := b.internAtom(maximizedState)
	if stickyErr == nil && taskErr == nil && pagerErr == nil && aboveErr == nil && maxErr == nil {
		stateData := uint32SliceToLE([]uint32{uint32(stickyAtom), uint32(skipTaskbarAtom), uint32(skipPagerAtom), uint32(aboveAtom), uint32(maximizedAtom)})
		b.changeProp(window, stateAtom, xproto.AtomAtom, 32, stateData)
	}
}

func (b *backend) applyBarStrut(window xproto.Window, pos display.Position, x, y, width, height int) {
	strutAtom, err := b.internAtom("_NET_WM_STRUT")
	if err == nil && strutAtom != 0 {
		strut := computeStrut(pos, width, height, x, y)
		b.changeProp(window, strutAtom, xproto.AtomCardinal, 32, uint32SliceToLE(strut))
	}

	strutPartialAtom, err := b.internAtom("_NET_WM_STRUT_PARTIAL")
	if err == nil && strutPartialAtom != 0 {
		strutPartial := computeStrutPartial(pos, width, height, x, y)
		b.changeProp(window, strutPartialAtom, xproto.AtomCardinal, 32, uint32SliceToLE(strutPartial))
	}
}

func (b *backend) applyWMNormalHints(window xproto.Window, x, y, width, height int) {
	hints := make([]byte, 72)
	binary.LittleEndian.PutUint32(hints[0:4], uint32(0x4|0x8|0x10|0x20|0x100))
	binary.LittleEndian.PutUint32(hints[4:8], safeIntToUint32(x))
	binary.LittleEndian.PutUint32(hints[8:12], safeIntToUint32(y))
	binary.LittleEndian.PutUint32(hints[12:16], safeIntToUint32(width))
	binary.LittleEndian.PutUint32(hints[16:20], safeIntToUint32(height))
	binary.LittleEndian.PutUint32(hints[20:24], safeIntToUint32(width))
	binary.LittleEndian.PutUint32(hints[24:28], safeIntToUint32(height))
	binary.LittleEndian.PutUint32(hints[28:32], safeIntToUint32(width))
	binary.LittleEndian.PutUint32(hints[32:36], safeIntToUint32(height))
	binary.LittleEndian.PutUint32(hints[60:64], safeIntToUint32(width))
	binary.LittleEndian.PutUint32(hints[64:68], safeIntToUint32(height))
	b.changeProp(window, xproto.AtomWmNormalHints, xproto.AtomWmSizeHints, 32, hints)
}

func computeStrut(pos display.Position, barW, barH, x, y int) []uint32 {
	s := computeStrutPartial(pos, barW, barH, x, y)
	return s[:4]
}

func computeStrutPartial(pos display.Position, barW, barH, x, y int) []uint32 {
	left := uint32(0)
	right := uint32(0)
	top := uint32(0)
	bottom := uint32(0)
	leftStartY := uint32(0)
	leftEndY := uint32(0)
	rightStartY := uint32(0)
	rightEndY := uint32(0)
	topStartX := uint32(0)
	topEndX := uint32(0)
	bottomStartX := uint32(0)
	bottomEndX := uint32(0)

	switch pos {
	case PositionTop:
		top = safeIntToUint32(barH)
		topStartX = safeIntToUint32(x)
		topEndX = safeIntToUint32(x + barW - 1)
	case PositionBottom:
		bottom = safeIntToUint32(barH)
		bottomStartX = safeIntToUint32(x)
		bottomEndX = safeIntToUint32(x + barW - 1)
	case PositionLeft:
		left = safeIntToUint32(barW)
		leftStartY = safeIntToUint32(y)
		leftEndY = safeIntToUint32(y + barH - 1)
	case PositionRight:
		right = safeIntToUint32(barW)
		rightStartY = safeIntToUint32(y)
		rightEndY = safeIntToUint32(y + barH - 1)
	}

	return []uint32{
		left, right, top, bottom,
		leftStartY, leftEndY, rightStartY, rightEndY,
		topStartX, topEndX, bottomStartX, bottomEndX,
	}
}

func uint32ToLE(v uint32) []byte {
	b := make([]byte, 4)
	b[0] = byte(v)
	b[1] = byte(v >> 8)
	b[2] = byte(v >> 16)
	b[3] = byte(v >> 24)
	return b
}

func uint32SliceToLE(values []uint32) []byte {
	b := make([]byte, 4*len(values))
	for i, v := range values {
		o := i * 4
		b[o] = byte(v)
		b[o+1] = byte(v >> 8)
		b[o+2] = byte(v >> 16)
		b[o+3] = byte(v >> 24)
	}
	return b
}

func (b *backend) internAtom(name string) (xproto.Atom, error) {
	return b.conn.InternAtom(true, name)
}

func (b *backend) windowTypeAtom(role display.WindowRole) (xproto.Atom, error) {
	var atomName string
	switch role {
	case display.WindowRoleNormal:
		atomName = "_NET_WM_WINDOW_TYPE_NORMAL"
	case display.WindowRoleDialog:
		atomName = "_NET_WM_WINDOW_TYPE_DIALOG"
	case display.WindowRoleUtility:
		atomName = "_NET_WM_WINDOW_TYPE_UTILITY"
	default:
		atomName = "_NET_WM_WINDOW_TYPE_NORMAL"
	}
	return b.internAtom(atomName)
}

func barGeometryForPosition(screen *xproto.ScreenInfo, opts BarOptions) (x, y, width, height int) {
	thickness := opts.Height
	if thickness <= 0 {
		thickness = 30
	}

	screenW := 1920
	screenH := 1080
	if screen != nil {
		if screen.WidthInPixels > 0 {
			screenW = int(screen.WidthInPixels)
		}
		if screen.HeightInPixels > 0 {
			screenH = int(screen.HeightInPixels)
		}
	}

	monX := opts.MonitorX
	monY := opts.MonitorY
	monW := opts.Width
	if monW <= 0 {
		monW = screenW
	}

	if opts.Position == PositionLeft || opts.Position == PositionRight {
		width = thickness
		height = screenH
		x = monX
		if opts.Position == PositionRight {
			x = monX + monW - width
		}
		y = monY
		return x, y, width, height
	}

	width = monW
	height = thickness
	x = monX
	y = monY
	if opts.Position == PositionBottom {
		y = monY + screenH - height
	}
	return x, y, width, height
}

func (b *backend) initCursors(window xproto.Window) error {
	if b.conn == nil || window == 0 {
		return nil
	}

	fontID, err := b.conn.NewFontID()
	if err != nil {
		return err
	}

	fontName := "cursor"
	if err := b.conn.OpenFontChecked(fontID, fontName); err != nil {
		return err
	}
	defer b.conn.CloseFont(fontID)

	defaultCursor, err := b.conn.NewCursorID()
	if err != nil {
		return err
	}

	pointerCursor, err := b.conn.NewCursorID()
	if err != nil {
		b.conn.FreeCursor(defaultCursor)
		return err
	}

	if err := b.conn.CreateGlyphCursorChecked(
		defaultCursor,
		fontID,
		fontID,
		x11CursorGlyphLeftPtr,
		x11CursorGlyphLeftPtr+1,
		0,
		0,
		0,
		65535,
		65535,
		65535,
	); err != nil {
		b.conn.FreeCursor(defaultCursor)
		b.conn.FreeCursor(pointerCursor)
		return err
	}

	if err := b.conn.CreateGlyphCursorChecked(
		pointerCursor,
		fontID,
		fontID,
		x11CursorGlyphHand2,
		x11CursorGlyphHand2+1,
		0,
		0,
		0,
		65535,
		65535,
		65535,
	); err != nil {
		b.conn.FreeCursor(defaultCursor)
		b.conn.FreeCursor(pointerCursor)
		return err
	}

	b.mu.Lock()
	b.defaultCursor = defaultCursor
	b.pointerCursor = pointerCursor
	b.pointerActive = false
	b.mu.Unlock()

	return b.setWindowCursor(defaultCursor)
}

func (b *backend) setWindowCursor(cursor xproto.Cursor) error {
	if b.conn == nil || b.barWindow == 0 || cursor == 0 {
		return nil
	}
	return b.conn.ChangeWindowAttributesChecked(
		b.barWindow,
		xproto.CwCursor,
		[]uint32{uint32(cursor)},
	)
}

func defaultBarWidth(screen *xproto.ScreenInfo, requestedWidth int) int {
	if requestedWidth > 0 {
		return requestedWidth
	}
	if screen != nil && screen.WidthInPixels > 0 {
		return int(screen.WidthInPixels)
	}
	return 1920
}

func (b *backend) SetClickHandler(handler func(interface{}) error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.clickHandler = handler
}

func (b *backend) SetKeyHandler(handler func(uint32) error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.keyHandler = handler
}

func (b *backend) SetEventHook(handler func(xgb.Event) bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.eventHook = handler
}

func (b *backend) getRegions() []render.ClickRegion {
	b.mu.RLock()
	defer b.mu.RUnlock()
	regions := make([]render.ClickRegion, len(b.regions))
	copy(regions, b.regions)
	return regions
}

func (b *backend) setRegions(regions []render.ClickRegion) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.regions = make([]render.ClickRegion, len(regions))
	copy(b.regions, regions)
}

func (b *backend) CreateTrayWindow(opts BarOptions) (BarSurface, error) {
	return nil, errors.New("tray window deprecated - use traybar module")
}

func (b *backend) ProcessEvents(ctx context.Context) error {
	if b.conn == nil {
		return errors.New("not initialized")
	}

	eventChan, errChan, stop := b.startEventReader()
	defer close(stop)

	return b.eventLoop(ctx, eventChan, errChan)
}

func (b *backend) eventLoop(ctx context.Context, eventChan <-chan interface{}, errChan <-chan error) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-errChan:
			if err != nil {
				return fmt.Errorf("x11 event loop ended: %w", err)
			}
		case ev, ok := <-eventChan:
			if !ok {
				return nil
			}
			if xev, ok := ev.(xgb.Event); ok && xev != nil {
				if b.dispatchEvent(xev) {
					continue
				}
			}
		}
	}
}

func (b *backend) startEventReader() (<-chan interface{}, <-chan error, chan<- struct{}) {
	eventChan := make(chan interface{}, 64)
	errChan := make(chan error, 1)
	stop := make(chan struct{})
	go func() {
		defer close(eventChan)
		consecutiveErrors := 0
		for {
			select {
			case <-stop:
				return
			default:
				if more, skip := readXEvent(b.conn, eventChan, errChan); !more {
					return
				} else if skip {
					consecutiveErrors++
					time.Sleep(eventRetryDelay)
					continue
				}
				consecutiveErrors = 0
			}
		}
	}()
	return eventChan, errChan, stop
}

func readXEvent(conn Conn, eventChan chan<- interface{}, errChan chan<- error) (more, skip bool) {
	ev, err := conn.WaitForEvent()
	if err != nil {
		if isTerminalX11EventError(err) {
			select {
			case errChan <- err:
			default:
			}
			return false, false
		}
		return true, true
	}
	select {
	case eventChan <- ev:
		return true, false
	default:
		return true, false
	}
}

func (b *backend) dispatchEvent(ev xgb.Event) bool {
	b.mu.RLock()
	hook := b.eventHook
	b.mu.RUnlock()
	if hook != nil && hook(ev) {
		return true
	}
	switch e := ev.(type) {
	case xproto.ButtonPressEvent:
		b.dispatchButton(e)
	case xproto.MotionNotifyEvent:
		if e.Event == b.barWindow {
			b.handleMotionNotify(int(e.EventX), int(e.EventY))
		}
	case xproto.LeaveNotifyEvent:
		if e.Event == b.barWindow {
			b.notifyHover(-1, -1)
		}
	case xproto.KeyPressEvent:
		keySym := b.keySymForKeycode(e.Detail, e.State)
		if keySym != 0 {
			b.handleKeyPress(keySym)
		}
	}
	return false
}

func (b *backend) refreshKeyboardMapping() {
	if b.conn == nil || b.maxKeycode < b.minKeycode {
		return
	}

	count := byte(b.maxKeycode - b.minKeycode + 1)
	reply, err := b.conn.GetKeyboardMappingReply(b.minKeycode, count)
	if err != nil {
		log.Warn("x11: failed to load keyboard mapping", "error", err)
		return
	}

	b.keysymsPerKey = reply.KeysymsPerKeycode
	b.keysyms = append([]xproto.Keysym(nil), reply.Keysyms...)
}

func (b *backend) keySymForKeycode(code xproto.Keycode, state uint16) uint32 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	base, index := b.keysymIndex(code, state)
	if base < 0 {
		return 0
	}

	resolved := b.resolveKeysymAt(base, index)
	if resolved == 0 {
		return 0
	}

	if state&uint16(xproto.KeyButMaskShift) != 0 {
		if shifted := b.resolveShiftArrow(resolved); shifted != 0 {
			return shifted
		}
	}

	if state&uint16(xproto.KeyButMaskControl) != 0 {
		if ctrlCode, ok := controlCodeForKeycode(b.keysyms, base, int(b.keysymsPerKey)); ok {
			return ctrlCode
		}
	}

	return resolved
}

func (b *backend) keysymIndex(code xproto.Keycode, state uint16) (base, index int) {
	if code < b.minKeycode || code > b.maxKeycode || b.keysymsPerKey == 0 {
		return -1, 0
	}
	keyIdx := int(code - b.minKeycode)
	base = keyIdx * int(b.keysymsPerKey)
	if base < 0 || base >= len(b.keysyms) {
		return -1, 0
	}
	column := 0
	if state&uint16(xproto.KeyButMaskShift) != 0 {
		column = 1
	}
	index = base + column
	if index >= len(b.keysyms) {
		index = base
	}
	return base, index
}

func (b *backend) resolveKeysymAt(base, index int) uint32 {
	keySym := b.keysyms[index]
	if keySym == 0 {
		keySym = b.keysyms[base]
		if keySym == 0 && base+1 < len(b.keysyms) {
			keySym = b.keysyms[base+1]
		}
	}
	return uint32(keySym)
}

func (b *backend) resolveShiftArrow(sym uint32) uint32 {
	switch sym {
	case keySymLeft:
		return keySymShiftArrowLeft
	case keySymRight:
		return keySymShiftArrowRight
	}
	return 0
}

func controlCodeForKeycode(keysyms []xproto.Keysym, base, count int) (uint32, bool) {
	if count <= 0 || base < 0 || base >= len(keysyms) {
		return 0, false
	}

	end := base + count
	if end > len(keysyms) {
		end = len(keysyms)
	}

	for i := base; i < end; i++ {
		if ctrlCode, ok := controlCodeForKeysym(uint32(keysyms[i])); ok {
			return ctrlCode, true
		}
	}

	return 0, false
}

func controlCodeForKeysym(keySym uint32) (uint32, bool) {
	if keySym >= 'A' && keySym <= 'Z' {
		return keySym - 'A' + 1, true
	}
	if keySym >= 'a' && keySym <= 'z' {
		return keySym - 'a' + 1, true
	}
	return 0, false
}

func (b *backend) clickableRegionHit(x, y int, regions []render.ClickRegion) bool {
	return b.clickableRegionAt(x, y, regions) != nil
}

func (b *backend) clickableRegionAt(x, y int, regions []render.ClickRegion) *render.ClickRegion {
	point := image.Pt(x, y)
	for i := len(regions) - 1; i >= 0; i-- {
		region := regions[i]
		if point.In(region.Bounds) && region.Interactive {
			return &region
		}
	}
	return nil
}

func (b *backend) handleMotionNotify(x, y int) {
	b.notifyHover(x, y)
	b.mu.RLock()
	regions := make([]render.ClickRegion, len(b.regions))
	copy(regions, b.regions)
	currentPointer := b.pointerActive
	b.mu.RUnlock()

	hit := b.clickableRegionHit(x, y, regions)
	if hit == currentPointer {
		return
	}

	b.mu.Lock()
	b.pointerActive = hit
	cursor := b.defaultCursor
	if hit {
		cursor = b.pointerCursor
	}
	b.mu.Unlock()

	if err := b.setWindowCursor(cursor); err != nil {
		log.Warn("x11: failed to change cursor", "error", err)
	}
}

func (b *backend) handleButtonPress(x, y, button int) {
	b.mu.RLock()
	clickHandler := b.clickHandler
	regions := make([]render.ClickRegion, len(b.regions))
	copy(regions, b.regions)
	b.mu.RUnlock()

	if clickHandler == nil {
		log.Debug("x11: handleButtonPress, clickHandler is nil")
		return
	}

	region := b.clickableRegionAt(x, y, regions)
	if region == nil {
		log.Debug("x11: no clickable region matched", "x", x, "y", y)
		b.releaseKeyboardFocus()
		if err := clickHandler(ClickPoint{X: x, Y: y, Button: button}); err != nil {
			log.Error("x11: click handler error", "error", err)
		}
		return
	}

	if shouldFocusKeyboardForRegion(region) {
		b.focusWindowForKeyboard()
	} else {
		b.releaseKeyboardFocus()
	}

	if err := clickHandler(ClickPoint{X: x, Y: y, Button: button}); err != nil {
		log.Error("x11: click handler error", "error", err)
	}
}

func shouldFocusKeyboardForRegion(region *render.ClickRegion) bool {
	if region == nil {
		return false
	}
	return strings.HasPrefix(region.EventPayload, "input:")
}

func (b *backend) focusWindowForKeyboard() {
	b.mu.RLock()
	conn := b.conn
	window := b.barWindow
	b.mu.RUnlock()

	if conn == nil || window == 0 {
		return
	}

	b.capturePreviousFocus(conn, window)

	if err := conn.SetInputFocusChecked(xproto.InputFocusPointerRoot, window, xproto.TimeCurrentTime); err != nil {
		log.Debug("x11: failed to set input focus", "error", err)
	}
}

func (b *backend) capturePreviousFocus(conn x11conn, barWindow xproto.Window) {
	if conn == nil || barWindow == 0 {
		return
	}

	reply, err := conn.GetInputFocusReply()
	if err != nil {
		return
	}

	focus := reply.Focus
	if !isRestorableFocusWindow(focus, barWindow) {
		return
	}

	b.mu.Lock()
	b.previousFocus = focus
	b.havePrevFocus = true
	b.mu.Unlock()
}

func isRestorableFocusWindow(focus, barWindow xproto.Window) bool {
	if focus == 0 || focus == barWindow {
		return false
	}
	if focus == xproto.Window(xproto.InputFocusPointerRoot) || focus == xproto.Window(xproto.InputFocusNone) {
		return false
	}
	return true
}

func (b *backend) handleKeyPress(keySym uint32) {
	b.mu.RLock()
	keyHandler := b.keyHandler
	b.mu.RUnlock()

	if keyHandler == nil {
		return
	}

	if err := keyHandler(keySym); err != nil {
		log.Error("x11: key handler error", "error", err)
	}
}

func (b *backend) ProcessTrayEvents() error {
	return nil
}

func (b *backend) Close() error {
	if b.closed {
		return nil
	}
	b.closed = true

	b.releaseKeyboardFocus()
	if b.surface != nil {
		b.surface.releaseAppearance()
	}

	if b.barWindow != 0 && b.conn != nil {
		b.conn.DestroyWindow(b.barWindow)
	}
	if b.defaultCursor != 0 && b.conn != nil {
		b.conn.FreeCursor(b.defaultCursor)
	}
	if b.pointerCursor != 0 && b.conn != nil {
		b.conn.FreeCursor(b.pointerCursor)
	}
	if b.conn != nil {
		b.conn.Close()
	}
	return nil
}

func (b *backend) releaseKeyboardFocus() {
	b.mu.RLock()
	conn := b.conn
	screen := b.screen
	prev := b.previousFocus
	hasPrev := b.havePrevFocus
	b.mu.RUnlock()

	if conn == nil || screen == nil {
		return
	}

	released := false
	if hasPrev && prev != 0 {
		if err := conn.SetInputFocusChecked(xproto.InputFocusPointerRoot, prev, xproto.TimeCurrentTime); err == nil {
			released = true
		}
	}

	if !released {
		if err := conn.SetInputFocusChecked(xproto.InputFocusPointerRoot, screen.Root, xproto.TimeCurrentTime); err != nil {
			log.Debug("x11: failed to release input focus", "error", err)
		}
	}

	// Clear saved previous focus so repeated releases don't re-attempt.
	b.mu.Lock()
	b.havePrevFocus = false
	b.previousFocus = 0
	b.mu.Unlock()
}

// safe conversion helpers for gosec G115

func safeLenToUint32(v int) uint32 {
	if v < 0 {
		return 0
	}
	return uint32(v)
}

func safeIntToUint32(v int) uint32 {
	if v < 0 {
		return 0
	}
	return uint32(v)
}

func safeIntToUint16(v int) uint16 {
	if v < 0 {
		return 0
	}
	if v > math.MaxUint16 {
		return math.MaxUint16
	}
	return uint16(v)
}

func safeLenToUint16(v int) uint16 {
	if v < 0 {
		return 0
	}
	return uint16(v)
}

func safeIntToInt16(v int) int16 {
	if v < math.MinInt16 {
		return math.MinInt16
	}
	if v > math.MaxInt16 {
		return math.MaxInt16
	}
	return int16(v)
}
