package display

import (
	"errors"
	"image"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	"my_bar/internal/log"
	"my_bar/internal/render"
)

type X11BarSurface struct {
	conn   *xgb.Conn
	window xproto.Window
	width  int
	height int
}

func NewX11BarSurface(conn *xgb.Conn, window xproto.Window, width, height int) *X11BarSurface {
	return &X11BarSurface{
		conn:   conn,
		window: window,
		width:  width,
		height: height,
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
	log.Debug("x11: Update called", "has_image", img != nil, "width", img.Bounds().Dx(), "height", img.Bounds().Dy())
	return nil
}

func (s *X11BarSurface) GetWidth() int {
	return s.width
}

func (s *X11BarSurface) GetHeight() int {
	return s.height
}

func (s *X11BarSurface) GetWindow() any {
	return s.window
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

type X11Backend struct {
	config    *DisplayConfig
	conn      *xgb.Conn
	screen    *xproto.ScreenInfo
	barWindow xproto.Window
	barWidth  int
	barHeight int
}

func NewX11Backend() *X11Backend {
	return &X11Backend{}
}

func (b *X11Backend) Name() string {
	return "x11"
}

func (b *X11Backend) Init(cfg *DisplayConfig) error {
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

	b.barHeight = cfg.Height
	if b.barHeight <= 0 {
		b.barHeight = 30
	}

	return nil
}

func (b *X11Backend) CreateBar(opts BarOptions) (BarSurface, error) {
	width := opts.Width
	if width <= 0 {
		width = 1920
	}
	b.barWidth = width
	b.barHeight = opts.Height
	if b.barHeight <= 0 {
		b.barHeight = 30
	}

	bgColor := b.screen.BlackPixel
	if opts.Background != 0 {
		bgColor = opts.Background
	}

	windowID, err := xproto.NewWindowId(b.conn)
	if err != nil {
		return nil, err
	}

	err = xproto.CreateWindowChecked(b.conn, b.screen.RootDepth, windowID, b.screen.Root,
		0, 0, uint16(width), uint16(b.barHeight), 0,
		xproto.WindowClassInputOutput, b.screen.RootVisual,
		xproto.CwBackPixel|xproto.CwOverrideRedirect,
		[]uint32{bgColor, 1}).Check()
	if err != nil {
		return nil, err
	}

	log.Debug("x11: created bar window", "window", windowID, "width", width, "height", b.barHeight)

	b.barWindow = windowID
	return NewX11BarSurface(b.conn, windowID, width, b.barHeight), nil
}

func (b *X11Backend) CreateTrayWindow(opts BarOptions) (BarSurface, error) {
	return nil, errors.New("tray window deprecated - use traybar module")
}

func (b *X11Backend) ProcessEvents() error {
	if b.conn == nil {
		return errors.New("not initialized")
	}

	for {
		ev, err := b.conn.WaitForEvent()
		if err != nil {
			break
		}
		log.Debug("x11: event", "type", ev.String())
	}
	return nil
}

func (b *X11Backend) ProcessTrayEvents() error {
	return nil
}

func (b *X11Backend) Close() error {
	if b.barWindow != 0 {
		xproto.DestroyWindow(b.conn, b.barWindow)
	}
	if b.conn != nil {
		b.conn.Close()
	}
	return nil
}
