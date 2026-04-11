package display

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"os"
	"sync"

	"fyne.io/fyne/v2"
	"my_bar/internal/render"
)

const (
	LayerShellVersion = 4
	LayerOverlay      = "overlay"
	LayerTop          = "top"
	LayerBottom       = "bottom"
	LayerBackground   = "background"
)

const (
	AnchorTop = 1 << iota
	AnchorBottom
	AnchorLeft
	AnchorRight
)

type WaylandBackend struct {
	mu            sync.RWMutex
	config        *DisplayConfig
	init          bool
	layer         string
	exclusiveZone int

	display  interface{}
	surfaces []*WaylandBarSurface
}

type WaylandBarSurface struct {
	mu            sync.RWMutex
	backend       *WaylandBackend
	height        int
	width         int
	position      Position
	visible       bool
	anchor        int
	layer         string
	exclusiveZone int
	clickHandler  func(x, y int) error
	buffer        *image.RGBA
}

func NewWaylandBackend() *WaylandBackend {
	return &WaylandBackend{
		layer: LayerOverlay,
	}
}

func (w *WaylandBackend) Init(cfg *DisplayConfig) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.init {
		return ErrAlreadyInit
	}

	if cfg == nil {
		cfg = DefaultDisplayConfig()
	}

	w.config = cfg
	w.init = true
	w.exclusiveZone = cfg.Height

	return nil
}

func (w *WaylandBackend) CreateBar(opts BarOptions) (BarSurface, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if !w.init {
		return nil, ErrBackendNotInit
	}

	if opts.Height <= 0 {
		return nil, ErrInvalidHeight
	}

	screenWidth := 1920
	if opts.Width <= 0 {
		opts.Width = screenWidth
	}

	anchor := w.computeAnchor(opts.Position)

	surface := &WaylandBarSurface{
		backend:       w,
		height:        opts.Height,
		width:         opts.Width,
		position:      opts.Position,
		anchor:        anchor,
		layer:         w.layer,
		exclusiveZone: opts.Height,
		buffer:        image.NewRGBA(image.Rect(0, 0, opts.Width, opts.Height)),
	}

	switch opts.Position {
	case PositionTop, PositionBottom:
		surface.exclusiveZone = opts.Height
	case PositionLeft, PositionRight:
		if opts.Width > 0 {
			surface.exclusiveZone = opts.Width
		}
	}

	return surface, nil
}

func (w *WaylandBackend) computeAnchor(pos Position) int {
	switch pos {
	case PositionTop:
		return AnchorTop | AnchorLeft | AnchorRight
	case PositionBottom:
		return AnchorBottom | AnchorLeft | AnchorRight
	case PositionLeft:
		return AnchorLeft | AnchorTop | AnchorBottom
	case PositionRight:
		return AnchorRight | AnchorTop | AnchorBottom
	default:
		return AnchorTop | AnchorLeft | AnchorRight
	}
}

func (w *WaylandBackend) ProcessEvents() error {
	return ErrUnimplemented
}

func (w *WaylandBackend) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.init = false

	return nil
}

func (w *WaylandBackend) Name() string {
	return "wayland"
}

func (w *WaylandBackend) GetLayer() string {
	return w.layer
}

func (w *WaylandBackend) GetExclusiveZone() int {
	return w.exclusiveZone
}

func (s *WaylandBarSurface) SetSize(width, height int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.width = width
	s.height = height

	s.buffer = image.NewRGBA(image.Rect(0, 0, width, height))

	return nil
}

func (s *WaylandBarSurface) SetPosition(x, y int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return nil
}

func (s *WaylandBarSurface) Show() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.visible = true
	return nil
}

func (s *WaylandBarSurface) Hide() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.visible = false
	return nil
}

func (s *WaylandBarSurface) Invalidate() error {
	return nil
}

func (s *WaylandBarSurface) Close() error {
	return nil
}

func (s *WaylandBarSurface) GetAnchor() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.anchor
}

func (s *WaylandBarSurface) GetX11Connection() interface{} {
	return nil
}

func (s *WaylandBarSurface) GetLayer() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.layer
}

func (s *WaylandBarSurface) GetExclusiveZone() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.exclusiveZone
}

func (s *WaylandBarSurface) SetLayer(layer string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch layer {
	case LayerOverlay, LayerTop, LayerBottom, LayerBackground:
		s.layer = layer
		return nil
	default:
		return fmt.Errorf("invalid layer: %s", layer)
	}
}

func (s *WaylandBarSurface) SetExclusiveZone(zone int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.exclusiveZone = zone
	return nil
}

func (s *WaylandBarSurface) Update(img *image.RGBA, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.clickHandler = clickHandler

	if img == nil {
		return nil
	}

	copy(s.buffer.Pix, img.Pix)

	return nil
}

func (s *WaylandBarSurface) UpdateCanvas(objects []fyne.CanvasObject, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	return errors.New("UpdateCanvas not supported by Wayland backend, use Update")
}

func (s *WaylandBarSurface) GetWidth() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.width
}

func (s *WaylandBarSurface) GetHeight() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.height
}

func rgbaToBGRA(img *image.RGBA) []byte {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	data := make([]byte, w*h*4)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := img.RGBAAt(x, y)
			idx := (y*w + x) * 4
			if binary.LittleEndian.Uint32([]byte{1, 0, 0, 0}) == 1 {
				data[idx+0] = c.B
				data[idx+1] = c.G
				data[idx+2] = c.R
				data[idx+3] = c.A
			} else {
				data[idx+0] = c.R
				data[idx+1] = c.G
				data[idx+2] = c.B
				data[idx+3] = c.A
			}
		}
	}

	return data
}

func createShmFile(size int) (fd int, name string, err error) {
	path := "/dev/shm"

	f, err := os.CreateTemp(path, "wayland-shm-")
	if err != nil {
		return 0, "", err
	}

	name = f.Name()
	fd = int(f.Fd())

	return fd, name, nil
}
