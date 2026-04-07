package display

import (
	"errors"
	"sync"
)

const (
	LayerOverlay    = "overlay"
	LayerTop        = "top"
	LayerBottom     = "bottom"
	LayerBackground = "background"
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
	display       interface{}
	surfaces      []*WaylandBarSurface
	init          bool
	layer         string
	anchor        int
	exclusiveZone int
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
	w.exclusiveZone = cfg.Height
	w.init = true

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

	anchor := w.computeAnchor(opts.Position)

	surface := &WaylandBarSurface{
		backend:       w,
		height:        opts.Height,
		width:         opts.Width,
		position:      opts.Position,
		anchor:        anchor,
		layer:         w.layer,
		exclusiveZone: opts.Height,
	}

	switch opts.Position {
	case PositionTop, PositionBottom:
		surface.exclusiveZone = opts.Height
	case PositionLeft, PositionRight:
		if opts.Width > 0 {
			surface.exclusiveZone = opts.Width
		}
	}

	w.surfaces = append(w.surfaces, surface)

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

	w.surfaces = nil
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

type WaylandBarSurface struct {
	mu            sync.RWMutex
	backend       *WaylandBackend
	height        int
	width         int
	position      Position
	visible       bool
	x, y          int
	anchor        int
	layer         string
	exclusiveZone int
}

func (s *WaylandBarSurface) SetSize(width, height int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.width = width
	s.height = height

	return nil
}

func (s *WaylandBarSurface) SetPosition(x, y int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.x = x
	s.y = y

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
		return errors.New("invalid layer: " + layer)
	}
}

func (s *WaylandBarSurface) SetExclusiveZone(zone int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.exclusiveZone = zone
	return nil
}
