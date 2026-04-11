package display

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"sync"

	"fyne.io/fyne/v2"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"my_bar/internal/log"
	"my_bar/internal/render"
)

type X11Backend struct {
	mu      sync.RWMutex
	config  *DisplayConfig
	conn    *xgb.Conn
	screen  *xproto.ScreenInfo
	root    xproto.Window
	init    bool
	atoms   map[string]xproto.Atom
	surface *X11BarSurface
}

type X11BarSurface struct {
	mu           sync.RWMutex
	backend      *X11Backend
	window       xproto.Window
	gc           xproto.Gcontext
	pixmap       xproto.Pixmap
	width        int
	height       int
	position     Position
	visible      bool
	buffer       *image.RGBA
	clickHandler func(x, y int) error
}

func NewX11Backend() *X11Backend {
	return &X11Backend{
		atoms: make(map[string]xproto.Atom),
	}
}

func (x *X11Backend) Init(cfg *DisplayConfig) error {
	x.mu.Lock()
	defer x.mu.Unlock()

	if x.init {
		return ErrAlreadyInit
	}

	if cfg == nil {
		cfg = DefaultDisplayConfig()
	}

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		return fmt.Errorf("failed to connect to X server: %w", err)
	}

	x.conn = conn

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		conn.Close()
		return fmt.Errorf("no screens found")
	}

	screen := setup.Roots[0]
	x.screen = &screen
	x.root = x.screen.Root

	if err := x.initAtoms(); err != nil {
		conn.Close()
		return fmt.Errorf("failed to init atoms: %w", err)
	}

	x.config = cfg
	x.init = true

	return nil
}

func (x *X11Backend) initAtoms() error {
	atomNames := []string{
		"_NET_WM_WINDOW_TYPE",
		"_NET_WM_WINDOW_TYPE_DOCK",
		"_NET_WM_STRUT",
		"_NET_WM_STRUT_PARTIAL",
		"_NET_WM_NAME",
		"UTF8_STRING",
		"WM_NAME",
	}

	for _, name := range atomNames {
		atom, err := x.internAtom(name)
		if err != nil {
			return err
		}
		x.atoms[name] = atom
	}

	return nil
}

func (x *X11Backend) internAtom(name string) (xproto.Atom, error) {
	reply, err := xproto.InternAtom(x.conn, false, uint16(len(name)), name).Reply()
	if err != nil {
		return 0, fmt.Errorf("failed to intern atom %s: %w", name, err)
	}
	return reply.Atom, nil
}

func (x *X11Backend) CreateBar(opts BarOptions) (BarSurface, error) {
	x.mu.RLock()
	defer x.mu.RUnlock()

	if !x.init {
		return nil, ErrBackendNotInit
	}

	if opts.Height <= 0 {
		return nil, ErrInvalidHeight
	}

	screenWidth := int(x.screen.WidthInPixels)
	width := opts.Width
	if width <= 0 {
		width = screenWidth
	}

	depth := x.screen.RootDepth
	visual := x.screen.RootVisual

	xtypeCb := uint32(xproto.CwBackPixel | xproto.CwEventMask)
	vals := []uint32{
		0x00000000,
		uint32(xproto.EventMaskButtonPress | xproto.EventMaskButtonRelease | xproto.EventMaskExposure | xproto.EventMaskStructureNotify),
	}

	window, err := xproto.NewWindowId(x.conn)
	if err != nil {
		return nil, fmt.Errorf("failed to generate window id: %w", err)
	}

	var winX, winY int
	switch opts.Position {
	case PositionTop:
		winY = 0
	case PositionBottom:
		winY = int(x.screen.HeightInPixels) - opts.Height
	case PositionLeft:
		winX = 0
	case PositionRight:
		winX = screenWidth - opts.Width
	}

	err = xproto.CreateWindowChecked(x.conn, depth, window, x.root,
		int16(winX), int16(winY), uint16(width), uint16(opts.Height),
		0, xproto.WindowClassInputOutput, visual, xtypeCb, vals).Check()
	if err != nil {
		return nil, fmt.Errorf("failed to create window: %w", err)
	}

	if err := x.setWindowProperties(window, width, opts.Height, opts.Position); err != nil {
		xproto.DestroyWindow(x.conn, window)
		return nil, fmt.Errorf("failed to set window properties: %w", err)
	}

	x.conn.Sync()

	gc, err := xproto.NewGcontextId(x.conn)
	if err != nil {
		xproto.DestroyWindow(x.conn, window)
		return nil, fmt.Errorf("failed to generate gc id: %w", err)
	}

	err = xproto.CreateGCChecked(x.conn, gc, xproto.Drawable(window), 0, nil).Check()
	if err != nil {
		xproto.DestroyWindow(x.conn, window)
		return nil, fmt.Errorf("failed to create gc: %w", err)
	}

	pixmap, err := xproto.NewPixmapId(x.conn)
	if err != nil {
		xproto.DestroyWindow(x.conn, window)
		return nil, fmt.Errorf("failed to generate pixmap id: %w", err)
	}

	err = xproto.CreatePixmapChecked(x.conn, depth, pixmap, xproto.Drawable(window),
		uint16(width), uint16(opts.Height)).Check()
	if err != nil {
		xproto.DestroyWindow(x.conn, window)
		return nil, fmt.Errorf("failed to create pixmap: %w", err)
	}

	surface := &X11BarSurface{
		backend:  x,
		window:   window,
		gc:       gc,
		pixmap:   pixmap,
		width:    width,
		height:   opts.Height,
		position: opts.Position,
		buffer:   image.NewRGBA(image.Rect(0, 0, width, opts.Height)),
	}

	x.surface = surface

	xproto.MapWindow(x.conn, window)
	x.conn.Sync()

	return surface, nil
}

func (x *X11Backend) setWindowProperties(window xproto.Window, width, height int, position Position) error {
	log.Debug("x11: setting window properties", "window", window, "width", width, "height", height, "position", position)

	// Set window class and name
	if atomWMName, ok := x.atoms["WM_NAME"]; ok {
		log.Debug("x11: setting WM_NAME")
		xproto.ChangeProperty(x.conn, xproto.PropModeReplace, window,
			atomWMName, xproto.AtomString, 8, uint32(len("my_bar")), []byte("my_bar"))
	}

	if atomNetWMName, ok := x.atoms["_NET_WM_NAME"]; ok {
		if atomUTF8String, ok := x.atoms["UTF8_STRING"]; ok {
			log.Debug("x11: setting _NET_WM_NAME")
			xproto.ChangeProperty(x.conn, xproto.PropModeReplace, window,
				atomNetWMName, atomUTF8String, 8, uint32(len("my_bar")), []byte("my_bar"))
		}
	}

	// Set WM_CLASS (instance name and class name)
	// Format: "instance\0class\0"
	log.Debug("x11: setting WM_CLASS")
	classData := []byte("my_bar\x00my_bar\x00")
	xproto.ChangeProperty(x.conn, xproto.PropModeReplace, window,
		xproto.AtomWmClass, xproto.AtomString, 8, uint32(len(classData)), classData)

	// Set window type to DOCK (must be before mapping)
	if atomDock, ok := x.atoms["_NET_WM_WINDOW_TYPE_DOCK"]; ok {
		if atomWindowType, ok := x.atoms["_NET_WM_WINDOW_TYPE"]; ok {
			log.Debug("x11: setting _NET_WM_WINDOW_TYPE to DOCK", "dock_atom", atomDock, "window_type_atom", atomWindowType)
			data := uint32ToBytes([]uint32{uint32(atomDock)})
			xproto.ChangeProperty(x.conn, xproto.PropModeReplace, window,
				atomWindowType, xproto.AtomAtom, 32, 1, data)
		} else {
			log.Debug("x11: _NET_WM_WINDOW_TYPE atom not found")
		}
	} else {
		log.Debug("x11: _NET_WM_WINDOW_TYPE_DOCK atom not found")
	}

	strut := [12]uint32{}
	strutPartial := [12]uint32{}

	screenWidth := int(x.screen.WidthInPixels)

	switch position {
	case PositionTop:
		strut[2] = uint32(height)
		strut[8] = 0
		strut[9] = uint32(screenWidth)
		strutPartial[2] = uint32(height)
		strutPartial[8] = 0
		strutPartial[9] = uint32(screenWidth)
	case PositionBottom:
		strut[3] = uint32(height)
		strut[10] = 0
		strut[11] = uint32(screenWidth)
		strutPartial[3] = uint32(height)
		strutPartial[10] = 0
		strutPartial[11] = uint32(screenWidth)
	}

	if atomStrut, ok := x.atoms["_NET_WM_STRUT"]; ok {
		data := uint32ToBytes(strut[:4])
		xproto.ChangeProperty(x.conn, xproto.PropModeReplace, window,
			atomStrut, xproto.AtomCardinal, 32, 4, data)
	}

	if atomStrutPartial, ok := x.atoms["_NET_WM_STRUT_PARTIAL"]; ok {
		data := uint32ToBytes(strutPartial[:])
		xproto.ChangeProperty(x.conn, xproto.PropModeReplace, window,
			atomStrutPartial, xproto.AtomCardinal, 32, 12, data)
	}

	return nil
}

func uint32ToBytes(vals []uint32) []byte {
	buf := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.LittleEndian.PutUint32(buf[i*4:], v)
	}
	return buf
}

func (x *X11Backend) ProcessEvents() error {
	for {
		ev, err := x.conn.WaitForEvent()
		if err != nil {
			return fmt.Errorf("event error: %w", err)
		}

		if ev == nil {
			continue
		}

		switch e := ev.(type) {
		case xproto.ButtonPressEvent:
			if x.surface != nil {
				x.surface.mu.RLock()
				handler := x.surface.clickHandler
				x.surface.mu.RUnlock()
				if handler != nil {
					handler(int(e.EventX), int(e.EventY))
				}
			}
		case xproto.ClientMessageEvent:
		case xproto.DestroyNotifyEvent:
			return nil
		case xproto.ExposeEvent:
		}
	}
}

func (x *X11Backend) Close() error {
	x.mu.Lock()
	defer x.mu.Unlock()

	if x.conn != nil {
		x.conn.Close()
	}

	x.init = false
	return nil
}

func (x *X11Backend) Name() string {
	return "x11"
}

func (s *X11BarSurface) SetSize(width, height int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.width = width
	s.height = height

	s.buffer = image.NewRGBA(image.Rect(0, 0, width, height))

	if s.pixmap != 0 {
		xproto.FreePixmap(s.backend.conn, s.pixmap)
	}

	pixmap, err := xproto.NewPixmapId(s.backend.conn)
	if err != nil {
		return fmt.Errorf("failed to generate pixmap id: %w", err)
	}

	depth := s.backend.screen.RootDepth
	err = xproto.CreatePixmapChecked(s.backend.conn, depth, pixmap,
		xproto.Drawable(s.window), uint16(width), uint16(height)).Check()
	if err != nil {
		return fmt.Errorf("failed to create pixmap: %w", err)
	}

	s.pixmap = pixmap

	return nil
}

func (s *X11BarSurface) SetPosition(x, y int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	xproto.ConfigureWindow(s.backend.conn, s.window,
		xproto.ConfigWindowX|xproto.ConfigWindowY,
		[]uint32{uint32(x), uint32(y)})

	return nil
}

func (s *X11BarSurface) Show() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.visible = true
	xproto.MapWindow(s.backend.conn, s.window)
	return nil
}

func (s *X11BarSurface) Hide() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.visible = false
	xproto.UnmapWindow(s.backend.conn, s.window)
	return nil
}

func (s *X11BarSurface) Invalidate() error {
	return nil
}

func (s *X11BarSurface) Close() error {
	if s.pixmap != 0 {
		xproto.FreePixmap(s.backend.conn, s.pixmap)
	}
	if s.gc != 0 {
		xproto.FreeGC(s.backend.conn, s.gc)
	}
	if s.window != 0 {
		xproto.DestroyWindow(s.backend.conn, s.window)
	}
	return nil
}

func (s *X11BarSurface) Update(img *image.RGBA, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.clickHandler = clickHandler

	if img == nil {
		return nil
	}

	err := s.drawImage(img)
	if err != nil {
		return err
	}

	return nil
}

func (s *X11BarSurface) UpdateCanvas(objects []fyne.CanvasObject, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	return errors.New("UpdateCanvas not supported by X11 backend, use Update")
}

func (s *X11BarSurface) drawImage(img *image.RGBA) error {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()

	data := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.RGBAAt(x, y)
			idx := (y*w + x) * 4
			data[idx+0] = c.B
			data[idx+1] = c.G
			data[idx+2] = c.R
			data[idx+3] = c.A
		}
	}

	xproto.PutImageChecked(s.backend.conn, xproto.ImageFormatZPixmap,
		xproto.Drawable(s.pixmap), s.gc, uint16(w), uint16(h),
		0, 0, 0, s.backend.screen.RootDepth, data).Check()

	xproto.CopyArea(s.backend.conn, xproto.Drawable(s.pixmap),
		xproto.Drawable(s.window), s.gc, 0, 0, 0, 0, uint16(w), uint16(h))

	s.backend.conn.Sync()

	return nil
}

func (s *X11BarSurface) GetWidth() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.width
}

func (s *X11BarSurface) GetHeight() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.height
}

func (s *X11BarSurface) GetWindow() any {
	return s.window
}

func (s *X11BarSurface) GetX11Connection() interface{} {
	return s.backend.conn
}
