package display

import (
	"sync"
)

type X11Backend struct {
	mu     sync.RWMutex
	config *DisplayConfig
	init   bool
}

func NewX11Backend() *X11Backend {
	return &X11Backend{}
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

	x.config = cfg
	x.init = true

	return nil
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

	surface := &X11BarSurface{
		backend:  x,
		height:   opts.Height,
		position: opts.Position,
		visible:  false,
	}

	return surface, nil
}

func (x *X11Backend) ProcessEvents() error {
	return ErrUnimplemented
}

func (x *X11Backend) Close() error {
	x.mu.Lock()
	defer x.mu.Unlock()

	x.init = false
	return nil
}

func (x *X11Backend) Name() string {
	return "x11"
}

type X11BarSurface struct {
	mu       sync.RWMutex
	backend  *X11Backend
	height   int
	width    int
	position Position
	visible  bool
	x, y     int
}

func (s *X11BarSurface) SetSize(width, height int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.width = width
	s.height = height

	return nil
}

func (s *X11BarSurface) SetPosition(x, y int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.x = x
	s.y = y

	return nil
}

func (s *X11BarSurface) Show() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.visible = true
	return nil
}

func (s *X11BarSurface) Hide() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.visible = false
	return nil
}

func (s *X11BarSurface) Invalidate() error {
	return nil
}

func (s *X11BarSurface) Close() error {
	return nil
}
