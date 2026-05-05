package x11

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	display "ui_toolkit/displayer"
	"ui_toolkit/log"
	"ui_toolkit/render"
)

type Position = display.Position
type BarOptions = display.BarOptions
type DisplayConfig = display.DisplayConfig
type BarSurface = display.BarSurface
type ClickPoint = display.ClickPoint
type TrayConfig = display.TrayConfig

const (
	PositionTop    = display.PositionTop
	PositionBottom = display.PositionBottom
	PositionLeft   = display.PositionLeft
	PositionRight  = display.PositionRight

	DisplayAuto = display.DisplayAuto
	DisplayX11  = display.DisplayX11
)

func x11BackendConstructor() display.DisplayBackend {
	return NewX11Backend()
}

type X11BarSurface struct {
	conn    *xgb.Conn
	window  xproto.Window
	screen  *xproto.ScreenInfo
	width   int
	height  int
	backend *X11Backend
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

func NewX11BarSurface(conn *xgb.Conn, window xproto.Window, screen *xproto.ScreenInfo, width, height int, backend *X11Backend) *X11BarSurface {
	return &X11BarSurface{
		conn:    conn,
		window:  window,
		screen:  screen,
		width:   width,
		height:  height,
		backend: backend,
	}
}

func (s *X11BarSurface) SetSize(width, height int) error {
	s.width = width
	s.height = height
	if s.conn != nil && s.window != 0 {
		xproto.ConfigureWindow(s.conn, s.window,
			xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
			[]uint32{uint32(width), uint32(height)})
	}
	return nil
}

func (s *X11BarSurface) SetPosition(x, y int) error {
	if s.conn != nil && s.window != 0 {
		xproto.ConfigureWindow(s.conn, s.window,
			xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{uint32(x), uint32(y)})
	}
	return nil
}

func (s *X11BarSurface) Show() error {
	if s.conn != nil && s.window != 0 {
		xproto.MapWindow(s.conn, s.window)
		xproto.ConfigureWindow(s.conn, s.window, xproto.ConfigWindowStackMode, []uint32{uint32(xproto.StackModeAbove)})
	}
	return nil
}

func (s *X11BarSurface) Hide() error {
	if s.conn != nil && s.window != 0 {
		xproto.UnmapWindow(s.conn, s.window)
	}
	return nil
}

func (s *X11BarSurface) Invalidate() error {
	return nil
}

func (s *X11BarSurface) Close() error {
	if s.conn != nil && s.window != 0 {
		xproto.DestroyWindow(s.conn, s.window)
	}
	return nil
}

func (s *X11BarSurface) Update(img image.Image, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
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

	rgba, ok := img.(*image.RGBA)
	if !ok {
		rgba = convertToRGBA(img)
	}

	log.Debug("x11: Update rendering", "width", width, "height", height)

	gc, err := xproto.NewGcontextId(s.conn)
	if err != nil {
		log.Error("x11: failed to create gc", "error", err)
		return err
	}
	defer xproto.FreeGC(s.conn, gc)

	err = xproto.CreateGCChecked(s.conn, gc, xproto.Drawable(s.window), 0, nil).Check()
	if err != nil {
		log.Error("x11: failed to create gc", "error", err)
		return err
	}

	depth := s.screen.RootDepth
	bitsPerPixel, scanlinePad := x11PixmapFormatForDepth(s.conn, depth)
	pixData := imageToZPixmapWithFormat(rgba, depth, bitsPerPixel, scanlinePad)

	rowStride := zPixmapRowStride(width, bitsPerPixel, scanlinePad)
	maxRows := maxPutImageRows(s.conn, rowStride)
	for y := 0; y < height; y += maxRows {
		chunkRows := maxRows
		remaining := height - y
		if remaining < chunkRows {
			chunkRows = remaining
		}

		start := y * rowStride
		end := start + chunkRows*rowStride
		chunk := pixData[start:end]

		err = xproto.PutImageChecked(s.conn, xproto.ImageFormatZPixmap, xproto.Drawable(s.window), gc,
			uint16(width), uint16(chunkRows), 0, int16(y), 0, byte(depth), chunk).Check()
		if err != nil {
			log.Error("x11: failed to put image", "error", err, "depth", depth, "bits_per_pixel", bitsPerPixel, "scanline_pad", scanlinePad, "row_stride", rowStride, "chunk_rows", chunkRows)
			return err
		}
	}

	s.conn.Sync()

	if s.backend != nil {
		s.backend.setRegions(regions)
	}

	log.Debug("x11: Update complete with image")
	return nil
}

func (s *X11BarSurface) GetWidth() int {
	return s.width
}

func (s *X11BarSurface) GetHeight() int {
	return s.height
}

// x11WindowHandle bundles the X11 window with its connection so the
// traybar can issue requests on the same connection as the bar.
type x11WindowHandle struct {
	window      xproto.Window
	conn        *xgb.Conn
	eventHookFn func(func(xgb.Event) bool)
}

func (h x11WindowHandle) X11Window() xproto.Window { return h.window }
func (h x11WindowHandle) X11Conn() *xgb.Conn       { return h.conn }
func (h x11WindowHandle) RegisterTrayEventHandler(handler func(xgb.Event) bool) {
	if h.eventHookFn == nil {
		return
	}
	h.eventHookFn(handler)
}

func (s *X11BarSurface) GetWindow() any {
	return x11WindowHandle{
		window:      s.window,
		conn:        s.conn,
		eventHookFn: s.backend.SetEventHook,
	}
}

func (s *X11BarSurface) GetScreenSize() (int, int) {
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

func x11PixmapFormatForDepth(conn *xgb.Conn, depth uint8) (uint8, uint8) {
	if conn == nil {
		return 32, 32
	}

	setup := xproto.Setup(conn)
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

func maxPutImageRows(conn *xgb.Conn, rowStride int) int {
	if rowStride <= 0 {
		return 1
	}

	const putImageHeaderBytes = 24
	maxRequestBytes := 262140
	if conn != nil {
		setup := xproto.Setup(conn)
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

type X11Backend struct {
	config        *DisplayConfig
	conn          *xgb.Conn
	screen        *xproto.ScreenInfo
	minKeycode    xproto.Keycode
	maxKeycode    xproto.Keycode
	keysymsPerKey uint8
	keysyms       []xproto.Keysym
	barWindow     xproto.Window
	barWidth      int
	barHeight     int
	closed        bool
	surface       *X11BarSurface
	regions       []render.ClickRegion
	clickHandler  func(interface{}) error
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

func NewX11Backend() *X11Backend {
	return &X11Backend{}
}

func (b *X11Backend) Name() string {
	return "x11"
}

func (b *X11Backend) Init(cfg *display.DisplayConfig) error {
	b.config = cfg

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		return err
	}
	b.conn = conn

	setup := xproto.Setup(conn)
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

func (b *X11Backend) CreateBar(opts display.BarOptions) (display.BarSurface, error) {
	x, y, width, height := barGeometryForPosition(b.screen, opts)
	b.barWidth = width
	b.barHeight = height

	bgColor := b.screen.BlackPixel
	if opts.Background != 0 {
		bgColor = opts.Background
	}

	windowID, err := xproto.NewWindowId(b.conn)
	if err != nil {
		return nil, err
	}

	overrideRedirect := uint32(0)
	if opts.WindowRole == "" || opts.WindowRole == display.WindowRoleBar {
		overrideRedirect = 1
	}

	err = xproto.CreateWindowChecked(b.conn, b.screen.RootDepth, windowID, b.screen.Root,
		int16(x), int16(y), uint16(width), uint16(height), 0,
		xproto.WindowClassInputOutput, b.screen.RootVisual,
		xproto.CwBackPixel|xproto.CwOverrideRedirect|xproto.CwEventMask,
		[]uint32{bgColor, overrideRedirect, xproto.EventMaskButtonPress | xproto.EventMaskButtonRelease | xproto.EventMaskPointerMotion | xproto.EventMaskKeyPress}).Check()
	if err != nil {
		return nil, err
	}

	if err := b.applyWindowProperties(windowID, opts, x, y, width, height); err != nil {
		log.Warn("x11: failed to apply window properties", "error", err)
	}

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
	surface := NewX11BarSurface(b.conn, windowID, b.screen, width, height, b)
	b.surface = surface
	return surface, nil
}

func (b *X11Backend) applyWindowProperties(window xproto.Window, opts display.BarOptions, x, y, width, height int) error {
	if opts.WindowName != "" {
		name := opts.WindowName
		_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
			xproto.AtomWmName, xproto.AtomString, 8, uint32(len(name)), []byte(name))
	}

	pidAtom, err := b.internAtom("_NET_WM_PID")
	if err == nil && pidAtom != 0 {
		pid := uint32(os.Getpid())
		_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
			pidAtom, xproto.AtomCardinal, 32, 1, uint32ToLE(pid))
	}

	if opts.InstanceName != "" || opts.WindowClass != "" {
		instance := opts.InstanceName
		class := opts.WindowClass
		if instance == "" {
			instance = "my_bar"
		}
		if class == "" {
			class = "Bar"
		}
		classProp := append([]byte(instance), 0)
		classProp = append(classProp, []byte(class)...)
		_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
			xproto.AtomWmClass, xproto.AtomString, 8, uint32(len(classProp)), classProp)
	}

	if opts.WindowRole != "" && opts.WindowRole != display.WindowRoleBar {
		atom, err := b.internAtom("_NET_WM_WINDOW_TYPE")
		if err == nil && atom != 0 {
			windowTypeAtom, err := b.windowTypeAtom(opts.WindowRole)
			if err == nil && windowTypeAtom != 0 {
				data := uint32ToLE(uint32(windowTypeAtom))
				_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
					atom, xproto.AtomAtom, 32, 1, data)
			}
		}
	} else if opts.WindowRole == display.WindowRoleBar {
		atom, err := b.internAtom("_NET_WM_WINDOW_TYPE")
		if err == nil && atom != 0 {
			dockAtom, err := b.internAtom("_NET_WM_WINDOW_TYPE_DOCK")
			if err == nil && dockAtom != 0 {
				data := uint32ToLE(uint32(dockAtom))
				_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
					atom, xproto.AtomAtom, 32, 1, data)
			}
		}

		desktopAtom, err := b.internAtom("_NET_WM_DESKTOP")
		if err == nil && desktopAtom != 0 {
			allDesktops := uint32(0xFFFFFFFF)
			_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
				desktopAtom, xproto.AtomCardinal, 32, 1, uint32ToLE(allDesktops))
		}

		stateAtom, err := b.internAtom("_NET_WM_STATE")
		if err == nil && stateAtom != 0 {
			stickyAtom, stickyErr := b.internAtom("_NET_WM_STATE_STICKY")
			skipTaskbarAtom, taskErr := b.internAtom("_NET_WM_STATE_SKIP_TASKBAR")
			skipPagerAtom, pagerErr := b.internAtom("_NET_WM_STATE_SKIP_PAGER")
			aboveAtom, aboveErr := b.internAtom("_NET_WM_STATE_ABOVE")
			maximizedState := "_NET_WM_STATE_MAXIMIZED_VERT"
			if opts.Position == PositionLeft || opts.Position == PositionRight {
				maximizedState = "_NET_WM_STATE_MAXIMIZED_HORZ"
			}
			maximizedAtom, maxErr := b.internAtom(maximizedState)
			if stickyErr == nil && taskErr == nil && pagerErr == nil && aboveErr == nil && maxErr == nil {
				stateData := uint32SliceToLE([]uint32{uint32(stickyAtom), uint32(skipTaskbarAtom), uint32(skipPagerAtom), uint32(aboveAtom), uint32(maximizedAtom)})
				_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
					stateAtom, xproto.AtomAtom, 32, 5, stateData)
			}
		}

		strutAtom, err := b.internAtom("_NET_WM_STRUT")
		if err == nil && strutAtom != 0 {
			strut := computeStrut(opts.Position, width, height, x, y)
			_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
				strutAtom, xproto.AtomCardinal, 32, 4, uint32SliceToLE(strut))
		}

		strutPartialAtom, err := b.internAtom("_NET_WM_STRUT_PARTIAL")
		if err == nil && strutPartialAtom != 0 {
			strutPartial := computeStrutPartial(opts.Position, width, height, x, y)
			_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
				strutPartialAtom, xproto.AtomCardinal, 32, 12, uint32SliceToLE(strutPartial))
		}
	}

	hints := make([]byte, 72)
	binary.LittleEndian.PutUint32(hints[0:4], uint32(0x4|0x8|0x10|0x20|0x100))
	binary.LittleEndian.PutUint32(hints[4:8], uint32(x))
	binary.LittleEndian.PutUint32(hints[8:12], uint32(y))
	binary.LittleEndian.PutUint32(hints[12:16], uint32(width))
	binary.LittleEndian.PutUint32(hints[16:20], uint32(height))
	binary.LittleEndian.PutUint32(hints[20:24], uint32(width))
	binary.LittleEndian.PutUint32(hints[24:28], uint32(height))
	binary.LittleEndian.PutUint32(hints[28:32], uint32(width))
	binary.LittleEndian.PutUint32(hints[32:36], uint32(height))
	binary.LittleEndian.PutUint32(hints[60:64], uint32(width))
	binary.LittleEndian.PutUint32(hints[64:68], uint32(height))
	_ = xproto.ChangePropertyChecked(b.conn, xproto.PropModeReplace, window,
		xproto.AtomWmNormalHints, xproto.AtomWmSizeHints, 32, 18, hints)

	return nil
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
		top = uint32(barH)
		topStartX = uint32(x)
		topEndX = uint32(x + barW - 1)
	case PositionBottom:
		bottom = uint32(barH)
		bottomStartX = uint32(x)
		bottomEndX = uint32(x + barW - 1)
	case PositionLeft:
		left = uint32(barW)
		leftStartY = uint32(y)
		leftEndY = uint32(y + barH - 1)
	case PositionRight:
		right = uint32(barW)
		rightStartY = uint32(y)
		rightEndY = uint32(y + barH - 1)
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

func (b *X11Backend) internAtom(name string) (xproto.Atom, error) {
	reply, err := xproto.InternAtom(b.conn, true, uint16(len(name)), name).Reply()
	if err != nil {
		return 0, err
	}
	return reply.Atom, nil
}

func (b *X11Backend) windowTypeAtom(role display.WindowRole) (xproto.Atom, error) {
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

func (b *X11Backend) initCursors(window xproto.Window) error {
	if b.conn == nil || window == 0 {
		return nil
	}

	fontID, err := xproto.NewFontId(b.conn)
	if err != nil {
		return err
	}

	fontName := "cursor"
	if err := xproto.OpenFontChecked(b.conn, fontID, uint16(len(fontName)), fontName).Check(); err != nil {
		return err
	}
	defer xproto.CloseFont(b.conn, fontID)

	defaultCursor, err := xproto.NewCursorId(b.conn)
	if err != nil {
		return err
	}

	pointerCursor, err := xproto.NewCursorId(b.conn)
	if err != nil {
		xproto.FreeCursor(b.conn, defaultCursor)
		return err
	}

	if err := xproto.CreateGlyphCursorChecked(
		b.conn,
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
	).Check(); err != nil {
		xproto.FreeCursor(b.conn, defaultCursor)
		xproto.FreeCursor(b.conn, pointerCursor)
		return err
	}

	if err := xproto.CreateGlyphCursorChecked(
		b.conn,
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
	).Check(); err != nil {
		xproto.FreeCursor(b.conn, defaultCursor)
		xproto.FreeCursor(b.conn, pointerCursor)
		return err
	}

	b.mu.Lock()
	b.defaultCursor = defaultCursor
	b.pointerCursor = pointerCursor
	b.pointerActive = false
	b.mu.Unlock()

	return b.setWindowCursor(defaultCursor)
}

func (b *X11Backend) setWindowCursor(cursor xproto.Cursor) error {
	if b.conn == nil || b.barWindow == 0 || cursor == 0 {
		return nil
	}
	return xproto.ChangeWindowAttributesChecked(
		b.conn,
		b.barWindow,
		xproto.CwCursor,
		[]uint32{uint32(cursor)},
	).Check()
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

func (b *X11Backend) SetClickHandler(handler func(interface{}) error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.clickHandler = handler
}

func (b *X11Backend) SetKeyHandler(handler func(uint32) error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.keyHandler = handler
}

func (b *X11Backend) SetEventHook(handler func(xgb.Event) bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.eventHook = handler
}

func (b *X11Backend) getRegions() []render.ClickRegion {
	b.mu.RLock()
	defer b.mu.RUnlock()
	regions := make([]render.ClickRegion, len(b.regions))
	copy(regions, b.regions)
	return regions
}

func (b *X11Backend) setRegions(regions []render.ClickRegion) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.regions = make([]render.ClickRegion, len(regions))
	copy(b.regions, regions)
}

func (b *X11Backend) CreateTrayWindow(opts BarOptions) (BarSurface, error) {
	return nil, errors.New("tray window deprecated - use traybar module")
}

func (b *X11Backend) ProcessEvents(ctx context.Context) error {
	if b.conn == nil {
		return errors.New("not initialized")
	}

	eventChan := make(chan interface{}, 64)
	errChan := make(chan error, 1)
	stopGoroutine := make(chan struct{})
	doneGoroutine := make(chan struct{})
	var closeOnce sync.Once
	go func() {
		defer close(doneGoroutine)
		defer closeOnce.Do(func() { close(eventChan) })
		consecutiveErrors := 0
		for {
			select {
			case <-stopGoroutine:
				return
			default:
				ev, err := b.conn.WaitForEvent()
				if err != nil {
					if isTerminalX11EventError(err) {
						select {
						case errChan <- err:
						default:
						}
						return
					}

					consecutiveErrors++
					if consecutiveErrors == 1 || consecutiveErrors%20 == 0 {
						log.Warn("x11: transient event read error", "error", err, "consecutive_errors", consecutiveErrors)
					}
					time.Sleep(eventRetryDelay)
					continue
				}

				consecutiveErrors = 0
				select {
				case eventChan <- ev:
				case <-stopGoroutine:
					return
				}
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			close(stopGoroutine)
			select {
			case <-doneGoroutine:
			case <-time.After(500 * time.Millisecond):
			}
			return ctx.Err()
		case err := <-errChan:
			if err != nil {
				return fmt.Errorf("x11 event loop ended: %w", err)
			}
		case ev, ok := <-eventChan:
			if !ok {
				select {
				case err := <-errChan:
					if err != nil {
						return fmt.Errorf("x11 event loop ended: %w", err)
					}
				default:
				}
				return nil
			}
			xev, ok := ev.(xgb.Event)
			if !ok || xev == nil {
				continue
			}

			b.mu.RLock()
			hook := b.eventHook
			b.mu.RUnlock()
			if hook != nil && hook(xev) {
				continue
			}

			switch e := ev.(type) {
			case xproto.ButtonPressEvent:
				b.handleButtonPress(int(e.EventX), int(e.EventY), int(e.Detail))
			case xproto.MotionNotifyEvent:
				b.handleMotionNotify(int(e.EventX), int(e.EventY))
			case xproto.KeyPressEvent:
				keySym := b.keySymForKeycode(e.Detail, e.State)
				if keySym != 0 {
					b.handleKeyPress(keySym)
				}
			}
		}
	}
}

func (b *X11Backend) refreshKeyboardMapping() {
	if b.conn == nil || b.maxKeycode < b.minKeycode {
		return
	}

	count := byte(b.maxKeycode - b.minKeycode + 1)
	reply, err := xproto.GetKeyboardMapping(b.conn, b.minKeycode, count).Reply()
	if err != nil {
		log.Warn("x11: failed to load keyboard mapping", "error", err)
		return
	}

	b.keysymsPerKey = reply.KeysymsPerKeycode
	b.keysyms = append([]xproto.Keysym(nil), reply.Keysyms...)
}

func (b *X11Backend) keySymForKeycode(code xproto.Keycode, state uint16) uint32 {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if code < b.minKeycode || code > b.maxKeycode || b.keysymsPerKey == 0 {
		return 0
	}

	keyIdx := int(code - b.minKeycode)
	base := keyIdx * int(b.keysymsPerKey)
	if base < 0 || base >= len(b.keysyms) {
		return 0
	}

	column := 0
	if state&uint16(xproto.KeyButMaskShift) != 0 {
		column = 1
	}
	index := base + column
	if index >= len(b.keysyms) {
		index = base
	}

	keySym := b.keysyms[index]
	if keySym == 0 {
		keySym = b.keysyms[base]
		if keySym == 0 && base+1 < len(b.keysyms) {
			keySym = b.keysyms[base+1]
		}
	}

	resolved := uint32(keySym)
	if resolved == 0 {
		return 0
	}

	if state&uint16(xproto.KeyButMaskShift) != 0 {
		switch resolved {
		case keySymLeft:
			return keySymShiftArrowLeft
		case keySymRight:
			return keySymShiftArrowRight
		}
	}

	if state&uint16(xproto.KeyButMaskControl) != 0 {
		if ctrlCode, ok := controlCodeForKeycode(b.keysyms, base, int(b.keysymsPerKey)); ok {
			return ctrlCode
		}
	}

	return resolved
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

func (b *X11Backend) clickableRegionHit(x, y int, regions []render.ClickRegion) bool {
	return b.clickableRegionAt(x, y, regions) != nil
}

func (b *X11Backend) clickableRegionAt(x, y int, regions []render.ClickRegion) *render.ClickRegion {
	point := image.Pt(x, y)
	for i := len(regions) - 1; i >= 0; i-- {
		region := regions[i]
		if point.In(region.Bounds) && region.Interactive {
			return &region
		}
	}
	return nil
}

func (b *X11Backend) handleMotionNotify(x, y int) {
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

func (b *X11Backend) handleButtonPress(x, y, button int) {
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
		return
	}

	if shouldFocusKeyboardForRegion(region) {
		b.focusWindowForKeyboard()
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

func (b *X11Backend) focusWindowForKeyboard() {
	b.mu.RLock()
	conn := b.conn
	window := b.barWindow
	b.mu.RUnlock()

	if conn == nil || window == 0 {
		return
	}

	b.capturePreviousFocus(conn, window)

	if err := xproto.SetInputFocusChecked(conn, xproto.InputFocusPointerRoot, window, xproto.TimeCurrentTime).Check(); err != nil {
		log.Debug("x11: failed to set input focus", "error", err)
	}
}

func (b *X11Backend) capturePreviousFocus(conn *xgb.Conn, barWindow xproto.Window) {
	if conn == nil || barWindow == 0 {
		return
	}

	reply, err := xproto.GetInputFocus(conn).Reply()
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

func (b *X11Backend) handleKeyPress(keySym uint32) {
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

func (b *X11Backend) ProcessTrayEvents() error {
	return nil
}

func (b *X11Backend) Close() error {
	if b.closed {
		return nil
	}
	b.closed = true

	b.releaseKeyboardFocus()

	if b.barWindow != 0 && b.conn != nil {
		xproto.DestroyWindow(b.conn, b.barWindow)
	}
	if b.defaultCursor != 0 && b.conn != nil {
		xproto.FreeCursor(b.conn, b.defaultCursor)
	}
	if b.pointerCursor != 0 && b.conn != nil {
		xproto.FreeCursor(b.conn, b.pointerCursor)
	}
	if b.conn != nil {
		b.conn.Close()
	}
	return nil
}

func (b *X11Backend) releaseKeyboardFocus() {
	b.mu.RLock()
	conn := b.conn
	screen := b.screen
	prev := b.previousFocus
	hasPrev := b.havePrevFocus
	b.mu.RUnlock()

	if conn == nil || screen == nil {
		return
	}

	if hasPrev && prev != 0 {
		if err := xproto.SetInputFocusChecked(conn, xproto.InputFocusPointerRoot, prev, xproto.TimeCurrentTime).Check(); err == nil {
			return
		}
	}

	if err := xproto.SetInputFocusChecked(conn, xproto.InputFocusPointerRoot, screen.Root, xproto.TimeCurrentTime).Check(); err != nil {
		log.Debug("x11: failed to release input focus", "error", err)
	}
}
