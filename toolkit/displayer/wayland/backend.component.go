//go:build wayland && !x11

// Package wayland implements a native layer-shell/wl_shm display backend.
package wayland

import (
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"sync"
	"time"

	display "toolkit/displayer"
	"toolkit/log"
	"toolkit/render"
)

const handshakeTimeout = 3 * time.Second

type backend struct {
	mu       sync.Mutex
	conn     connection
	open     func() (connection, error)
	surfaces map[int]*surface
	nextID   int
	running  bool
	click    func(interface{}) error
	key      func(uint32) error
}

type surface struct {
	backend                     *backend
	native                      nativeSurface
	id, width, height           int
	visible, unmapped, dirty    bool
	transparent                 bool
	pixels                      []byte
	imageWidth, imageHeight     int
	presentWidth, presentHeight int
	regions                     []render.ClickRegion
	click                       func(int, int) error
	hover                       func(int, int, string)
	tooltip                     *surface
	popup                       *surface
	popupHandler                func(int, int, int)
	popupBounds                 image.Rectangle
	popupBottom                 bool
	popupOverlay                bool
}

// NewBackend returns an uninitialized backend without connecting to a display.
func NewBackend() display.Backend { return &backend{open: openConnection} }

func report(err error) error {
	if err != nil {
		log.Error("toolkit/displayer/wayland", "error", err)
	}
	return err
}
func failure(message string) error {
	return report(fmt.Errorf("toolkit/displayer/wayland: %s", message))
}
func (b *backend) Name() string { return "wayland" }
func (b *backend) Init(_ *display.Config) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn != nil || b.running {
		return report(fmt.Errorf("toolkit/displayer/wayland: %w", display.ErrAlreadyInit))
	}
	c, err := b.open()
	if err != nil {
		return report(err)
	}
	if err = waitFor(c, c.ready); err != nil {
		c.close()
		return report(err)
	}
	b.conn = c
	b.surfaces = make(map[int]*surface)
	return nil
}
func waitFor(c connection, ready func() bool) error {
	deadline := time.Now().Add(handshakeTimeout)
	for !ready() {
		if time.Now().After(deadline) {
			return fmt.Errorf("toolkit/displayer/wayland: configure/registry handshake timed out (layer-shell compositor required)")
		}
		if err := c.step(); err != nil {
			return err
		}
	}
	return nil
}
func validSize(w, h int) bool {
	return w > 0 && h > 0 && w <= 16384 && h <= 16384 && int64(w)*int64(h)*4 <= 256*1024*1024
}
func validateOptions(opts display.BarOptions) error {
	bar := opts.WindowRole == display.WindowRoleBar
	if opts.Height <= 0 || opts.Width < 0 || (opts.Width == 0 && !bar) {
		return failure("invalid surface dimensions")
	}
	if !validSize(max(opts.Width, 1), opts.Height) {
		return failure("surface dimensions exceed SHM limit")
	}
	if bar && opts.Position != display.PositionTop && opts.Position != display.PositionBottom {
		return report(fmt.Errorf("toolkit/displayer/wayland: %w", display.ErrInvalidPosition))
	}
	return nil
}
func (b *backend) CreateBar(opts display.BarOptions) (display.BarSurface, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn == nil {
		return nil, report(fmt.Errorf("toolkit/displayer/wayland: %w", display.ErrBackendNotInit))
	}
	if err := validateOptions(opts); err != nil {
		return nil, err
	}
	bar := opts.WindowRole == display.WindowRoleBar
	b.nextID++
	n, err := b.conn.create(b.nextID, opts.Width, opts.Height, bar, opts.Position == display.PositionBottom, opts.MonitorID)
	if err != nil {
		return nil, report(err)
	}
	if n == nil {
		return nil, failure("create native layer surface failed")
	}
	if err := waitFor(b.conn, func() bool { return n.configured() || n.closed() }); err != nil {
		n.destroy()
		return nil, report(err)
	}
	if n.closed() {
		n.destroy()
		return nil, failure("compositor closed layer surface during configure")
	}
	w, h := n.size()
	if !validSize(w, h) {
		n.destroy()
		return nil, failure("compositor configured invalid surface size")
	}
	s := &surface{backend: b, native: n, id: b.nextID, width: w, height: h, transparent: opts.Transparent}
	b.surfaces[s.id] = s
	log.Info("wayland: created surface", "monitor_id", opts.MonitorID, "width", w, "height", h)
	return s, nil
}
func (b *backend) CreateTrayWindow(_ display.BarOptions) (display.BarSurface, error) {
	return nil, report(fmt.Errorf("toolkit/displayer/wayland: XEmbed tray windows: %w", display.ErrUnimplemented))
}
func (b *backend) ProcessTrayEvents() error { return nil }
func (b *backend) SetClickHandler(h func(interface{}) error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.click = h
}
func (b *backend) SetKeyHandler(h func(uint32) error) { b.mu.Lock(); defer b.mu.Unlock(); b.key = h }
func (b *backend) ProcessEvents(ctx context.Context) error {
	b.mu.Lock()
	if b.conn == nil {
		b.mu.Unlock()
		return report(fmt.Errorf("toolkit/displayer/wayland: %w", display.ErrBackendNotInit))
	}
	if b.running {
		b.mu.Unlock()
		return failure("event processing already running")
	}
	b.running = true
	b.mu.Unlock()
	defer func() { b.mu.Lock(); b.running = false; b.mu.Unlock() }()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		callbacks, err := b.tick()
		if err != nil {
			return report(err)
		}
		// Never hold the native connection lock across application callbacks.
		for _, callback := range callbacks {
			if err := callback(); err != nil {
				return report(fmt.Errorf("toolkit/displayer/wayland: input callback: %w", err))
			}
		}
	}
}
func (b *backend) tick() ([]func() error, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.conn == nil {
		return nil, fmt.Errorf("toolkit/displayer/wayland: connection closed")
	}
	if err := b.conn.step(); err != nil {
		return nil, err
	}
	for _, s := range b.surfaces {
		if s.native.closed() {
			return nil, fmt.Errorf("toolkit/displayer/wayland: compositor closed surface %d", s.id)
		}
		if err := s.present(); err != nil {
			return nil, err
		}
	}
	var callbacks []func() error
	for _, event := range b.conn.events() {
		if s := b.surfaces[event.id]; s != nil {
			callbacks = append(callbacks, s.callbacks(event)...)
		}
	}
	return callbacks, nil
}
func (b *backend) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, s := range b.surfaces {
		s.native.destroy()
		s.native = nil
		s.tooltip = nil
		s.popup = nil
	}
	b.surfaces = nil
	if b.conn != nil {
		b.conn.close()
		b.conn = nil
	}
	return nil
}
func (s *surface) callbacks(e inputEvent) []func() error {
	if callback := s.popupCallback(e); callback != nil {
		return []func() error{callback}
	}
	var result []func() error
	switch e.kind {
	case 1:
		if h := s.hover; h != nil {
			tooltip := s.tooltipAt(e.x, e.y)
			result = append(result, func() error { h(e.x, e.y, tooltip); return nil })
		}
	case 2:
		if h := s.backend.click; h != nil {
			result = append(result, func() error { return h(display.ClickPoint{X: e.x, Y: e.y, Button: e.button}) })
		} else if h := s.click; h != nil {
			result = append(result, func() error { return h(e.x, e.y) })
		}
	case 3:
		if h := s.backend.key; h != nil {
			result = append(result, func() error { return h(e.key) })
		}
	}
	return result
}
func (s *surface) alive() error {
	if s.native == nil || s.backend.conn == nil {
		return failure("surface closed")
	}
	return nil
}
func (s *surface) SetSize(w, h int) error {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if err := s.alive(); err != nil {
		return err
	}
	if !validSize(w, h) {
		return failure("invalid surface size")
	}
	s.native.resize(w, h)
	s.width = w
	s.height = h
	s.dirty = true
	return nil
}
func (s *surface) SetPosition(_, _ int) error {
	return report(fmt.Errorf("toolkit/displayer/wayland: absolute positioning is compositor controlled: %w", display.ErrUnimplemented))
}
func (s *surface) Show() error {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if err := s.alive(); err != nil {
		return err
	}
	if s.unmapped {
		s.native.remap()
		s.unmapped = false
	}
	s.visible = true
	s.dirty = true
	return nil
}
func (s *surface) Hide() error {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if err := s.alive(); err != nil {
		return err
	}
	if !s.unmapped {
		s.native.hide()
		s.unmapped = true
	}
	s.visible = false
	s.hideTooltip()
	s.closePopup()
	return nil
}
func (s *surface) Invalidate() error {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if err := s.alive(); err != nil {
		return err
	}
	s.dirty = true
	return nil
}
func (s *surface) Close() error {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	s.closePopup()
	if s.tooltip != nil {
		s.tooltip.native.destroy()
		delete(s.backend.surfaces, s.tooltip.id)
		s.tooltip = nil
	}
	if s.native != nil {
		s.native.destroy()
		s.native = nil
		delete(s.backend.surfaces, s.id)
	}
	return nil
}
func (s *surface) GetWidth() int {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if s.native != nil {
		s.width, s.height = s.native.size()
	}
	return s.width
}
func (s *surface) GetHeight() int {
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	if s.native != nil {
		s.width, s.height = s.native.size()
	}
	return s.height
}

// GetWindow returns an opaque backend-local identifier, never a native pointer or XID.
func (s *surface) GetWindow() any { return s.id }
func (s *surface) Update(img image.Image, regions []render.ClickRegion, click func(int, int) error, hover func(int, int, string)) error {
	if img == nil {
		return failure("nil image")
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if !validSize(w, h) {
		return failure("invalid image dimensions")
	}
	pixels := imagePixels(img)
	s.backend.mu.Lock()
	defer s.backend.mu.Unlock()
	return s.updateImage(img, pixels, regions, click, hover)
}

func imagePixels(img image.Image) []byte {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	pixels := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			binary.NativeEndian.PutUint32(pixels[(y*w+x)*4:], (a>>8)<<24|(r>>8)<<16|(g>>8)<<8|b>>8)
		}
	}
	return pixels
}

// updateImage requires the connection lock.
func (s *surface) updateImage(img image.Image, pixels []byte, regions []render.ClickRegion, click func(int, int) error, hover func(int, int, string)) error {
	if err := s.alive(); err != nil {
		return err
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if s.transparent {
		if err := s.native.inputRegion(render.AlphaRegions(img, 128)); err != nil {
			return report(err)
		}
	}
	s.pixels = pixels
	s.imageWidth = w
	s.imageHeight = h
	s.dirty = true
	s.regions = append([]render.ClickRegion(nil), regions...)
	s.click = click
	s.hover = hover
	return nil
}
func (s *surface) shouldPresent(w, h int) bool {
	if w != s.presentWidth || h != s.presentHeight {
		s.dirty = true
	}
	return s.visible && s.dirty && len(s.pixels) != 0 && s.native.configured()
}
func (s *surface) present() error {
	w, h := s.native.size()
	if !s.shouldPresent(w, h) {
		return nil
	}
	if !validSize(w, h) {
		return fmt.Errorf("toolkit/displayer/wayland: invalid configured size")
	}
	pixels := s.pixels
	// A resize can precede the application's next layout; clip/pad the old image.
	if w != s.imageWidth || h != s.imageHeight {
		pixels = make([]byte, w*h*4)
		for y := 0; y < min(h, s.imageHeight); y++ {
			copy(pixels[y*w*4:(y*w+min(w, s.imageWidth))*4], s.pixels[y*s.imageWidth*4:(y*s.imageWidth+min(w, s.imageWidth))*4])
		}
	}
	shown, err := s.native.present(pixels, w, h)
	if err != nil {
		return err
	}
	if shown {
		s.dirty = false
		s.presentWidth, s.presentHeight = w, h
	}
	s.width = w
	s.height = h
	return nil
}
