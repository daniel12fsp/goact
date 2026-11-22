//go:build wayland && !x11

package wayland

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"sync"
	"testing"
	"time"

	display "toolkit/displayer"
	"toolkit/render"
)

type fakeConnection struct {
	window                *fakeSurface
	queue                 []inputEvent
	err                   error
	readyValue, destroyed bool
	bar, bottom           bool
}

func (c *fakeConnection) ready() bool          { return c.readyValue }
func (c *fakeConnection) step() error          { return c.err }
func (c *fakeConnection) events() []inputEvent { e := c.queue; c.queue = nil; return e }
func (c *fakeConnection) create(_, w, h int, bar, bottom bool, _ string) (nativeSurface, error) {
	c.bar = bar
	c.bottom = bottom
	if c.window == nil {
		return nil, c.err
	}
	c.window.w = w
	c.window.h = h
	return c.window, nil
}
func (c *fakeConnection) close() { c.destroyed = true }

type fakeSurface struct {
	w, h                                          int
	configuredValue, closedValue, destroyed, busy bool
	remaps, hides, presents                       int
	pixels                                        []byte
	input                                         []image.Rectangle
	inputErr                                      error
	err                                           error
}

func (s *fakeSurface) configured() bool { return s.configuredValue }
func (s *fakeSurface) size() (int, int) { return s.w, s.h }
func (s *fakeSurface) closed() bool     { return s.closedValue }
func (s *fakeSurface) resize(w, h int)  { s.w = w; s.h = h }
func (s *fakeSurface) hide()            { s.hides++; s.configuredValue = false }
func (s *fakeSurface) remap()           { s.remaps++; s.configuredValue = true }
func (s *fakeSurface) destroy()         { s.destroyed = true }
func (s *fakeSurface) inputRegion(regions []image.Rectangle) error {
	s.input = append([]image.Rectangle(nil), regions...)
	return s.inputErr
}
func (s *fakeSurface) present(p []byte, _, _ int) (bool, error) {
	if s.busy || s.err != nil {
		return false, s.err
	}
	s.presents++
	s.pixels = append([]byte(nil), p...)
	return true, nil
}
func TestTransparentSurfaceInputRegion(t *testing.T) {
	_, connection, surface := testBackend(t)
	surface.transparent = true
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.SetRGBA(1, 1, color.RGBA{R: 90, A: 255})
	if err := surface.Update(img, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(connection.window.input) != 1 || connection.window.input[0] != image.Rect(1, 1, 2, 2) {
		t.Fatalf("input region = %v", connection.window.input)
	}
	connection.window.inputErr = fmt.Errorf("injected input error")
	if err := surface.Update(img, nil, nil, nil); err == nil {
		t.Fatal("native input region error ignored")
	}
}

func testBackend(t *testing.T) (*backend, *fakeConnection, *surface) {
	t.Helper()
	c := &fakeConnection{readyValue: true, window: &fakeSurface{configuredValue: true}}
	b := &backend{open: func() (connection, error) { return c, nil }}
	if err := b.Init(nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := b.Close(); err != nil {
			t.Error(err)
		}
	})
	s, err := b.CreateBar(display.BarOptions{Width: 2, Height: 2, WindowRole: display.WindowRoleBar, Position: display.PositionBottom})
	if err != nil {
		t.Fatal(err)
	}
	return b, c, s.(*surface)
}
func tick(t *testing.T, b *backend) {
	t.Helper()
	calls, err := b.tick()
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		if err := call(); err != nil {
			t.Fatal(err)
		}
	}
}
func update(t *testing.T, s *surface) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(7, 9, 9, 11))
	img.SetNRGBA(7, 9, color.NRGBA{R: 255, A: 128})
	if err := s.Update(img, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
}
func TestQueuedImageBeforeShowAndLatestWins(t *testing.T) {
	b, c, s := testBackend(t)
	update(t, s)
	tick(t, b)
	if c.window.presents != 0 {
		t.Fatal("presented hidden surface")
	}
	if err := s.Show(); err != nil {
		t.Fatal(err)
	}
	c.window.busy = true
	tick(t, b)
	if !s.dirty {
		t.Fatal("lost pending image while busy")
	}
	c.window.busy = false
	tick(t, b)
	if got := binary.NativeEndian.Uint32(c.window.pixels); got != 0x80800000 {
		t.Fatalf("premultiplied ARGB: %x", got)
	}
	tick(t, b)
	if c.window.presents != 1 {
		t.Fatal("repainted clean surface")
	}
	update(t, s)
	update(t, s)
	tick(t, b)
	if c.window.presents != 2 {
		t.Fatal("updates not coalesced")
	}
}
func TestConfigureResizeHideRemap(t *testing.T) {
	b, c, s := testBackend(t)
	update(t, s)
	if err := s.Show(); err != nil {
		t.Fatal(err)
	}
	c.window.configuredValue = false
	tick(t, b)
	if c.window.presents != 0 {
		t.Fatal("buffer before configure")
	}
	c.window.configuredValue = true
	tick(t, b)
	c.window.w = 3
	c.window.h = 3
	if s.GetWidth() != 3 || s.GetHeight() != 3 {
		t.Fatal("configure dimensions")
	}
	tick(t, b)
	if len(c.window.pixels) != 36 || c.window.pixels[35] != 0 {
		t.Fatal("resize padding")
	}
	if err := s.Hide(); err != nil {
		t.Fatal(err)
	}
	tick(t, b)
	if err := s.Show(); err != nil {
		t.Fatal(err)
	}
	tick(t, b)
	if c.window.hides != 1 || c.window.remaps != 1 || c.window.presents != 3 {
		t.Fatal("remap lifecycle")
	}
	if err := s.SetSize(1, 1); err != nil {
		t.Fatal(err)
	}
	tick(t, b)
	if len(c.window.pixels) != 4 {
		t.Fatal("resize clipping")
	}
}
func TestInputCallbacksOutsideLock(t *testing.T) {
	b, c, s := testBackend(t)
	var clicks, keys, hovers int
	b.SetClickHandler(func(value interface{}) error {
		p, ok := value.(display.ClickPoint)
		if !ok || p.Button != 5 {
			return fmt.Errorf("wrong click: %v", value)
		}
		clicks++
		return s.Invalidate()
	})
	b.SetKeyHandler(func(key uint32) error {
		if key != 0x11000001 {
			return fmt.Errorf("wrong key")
		}
		keys++
		return s.Invalidate()
	})
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	err := s.Update(img, []render.ClickRegion{{Bounds: image.Rect(0, 0, 2, 2), Tooltip: "tip"}}, nil, func(_, _ int, tip string) {
		if tip != "tip" {
			t.Error(tip)
		}
		hovers++
		if err := s.Invalidate(); err != nil {
			t.Error(err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	c.queue = []inputEvent{{kind: 1, id: s.id, x: 1, y: 1}, {kind: 2, id: s.id, button: 5}, {kind: 3, id: s.id, key: 0x11000001}, {kind: 3, id: 999}}
	tick(t, b)
	if clicks != 1 || keys != 1 || hovers != 1 {
		t.Fatal(clicks, keys, hovers)
	}
	b.SetClickHandler(nil)
	s.click = func(_, _ int) error { clicks++; return nil }
	c.queue = []inputEvent{{kind: 2, id: s.id}}
	tick(t, b)
	if clicks != 2 {
		t.Fatal("surface click fallback")
	}
}
func TestConcurrentLifecycle(t *testing.T) {
	b, _, s := testBackend(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- b.ProcessEvents(ctx) }()
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				update(t, s)
				if err := s.Show(); err != nil {
					t.Error(err)
				}
				s.GetWidth()
				s.GetHeight()
			}
		}()
	}
	wg.Wait()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("dispatch not cancellable")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Show(); err == nil {
		t.Fatal("show after close")
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
}
func TestValidationAndErrors(t *testing.T) {
	b, c, s := testBackend(t)
	if b.Name() != "wayland" || s.GetWindow() != s.id {
		t.Fatal("identity")
	}
	if !errors.Is(b.Init(nil), display.ErrAlreadyInit) {
		t.Fatal("double init")
	}
	for _, opts := range []display.BarOptions{{}, {Width: -1, Height: 2}, {Width: 1, Height: 20000}, {Width: 1, Height: 1, WindowRole: display.WindowRoleBar, Position: display.PositionLeft}} {
		if _, err := b.CreateBar(opts); err == nil {
			t.Fatal("accepted invalid options")
		}
	}
	if _, err := b.CreateTrayWindow(display.BarOptions{}); !errors.Is(err, display.ErrUnimplemented) {
		t.Fatal(err)
	}
	if err := b.ProcessTrayEvents(); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPosition(1, 1); !errors.Is(err, display.ErrUnimplemented) {
		t.Fatal(err)
	}
	if err := s.SetSize(0, 1); err == nil {
		t.Fatal("invalid size")
	}
	if err := s.Update(nil, nil, nil, nil); err == nil {
		t.Fatal("nil image")
	}
	c.err = fmt.Errorf("transport failure")
	if _, err := b.tick(); err == nil {
		t.Fatal("lost transport failure")
	}
	c.err = nil
	c.window.closedValue = true
	if _, err := b.tick(); err == nil {
		t.Fatal("lost close event")
	}
}
func TestLauncherAndFailedInitialization(t *testing.T) {
	c := &fakeConnection{readyValue: true, window: &fakeSurface{configuredValue: true}}
	b := &backend{open: func() (connection, error) { return c, nil }}
	if err := b.Init(nil); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := b.Close(); err != nil {
			t.Error(err)
		}
	}()
	if _, err := b.CreateBar(display.BarOptions{Width: 640, Height: 400}); err != nil {
		t.Fatal(err)
	}
	if c.bar {
		t.Fatal("launcher received panel role")
	}
	other := &backend{open: func() (connection, error) { return nil, fmt.Errorf("connect failed") }}
	if err := other.Init(nil); err == nil {
		t.Fatal("lost connect failure")
	}
	if _, err := other.CreateBar(display.BarOptions{}); !errors.Is(err, display.ErrBackendNotInit) {
		t.Fatal(err)
	}
	if err := other.ProcessEvents(context.Background()); !errors.Is(err, display.ErrBackendNotInit) {
		t.Fatal(err)
	}
	c.err = fmt.Errorf("handshake failed")
	c.readyValue = false
	other.open = func() (connection, error) { return c, nil }
	if err := other.Init(nil); err == nil || !c.destroyed {
		t.Fatal("handshake cleanup", err)
	}
}

func TestCreateFailureCleanup(t *testing.T) {
	for _, mode := range []string{"allocation", "dispatch", "closed", "size"} {
		t.Run(mode, func(t *testing.T) {
			c := &fakeConnection{readyValue: true, window: &fakeSurface{configuredValue: true}}
			b := &backend{open: func() (connection, error) { return c, nil }}
			if err := b.Init(nil); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := b.Close(); err != nil {
					t.Error(err)
				}
			}()
			opts := display.BarOptions{Width: 1, Height: 1, WindowRole: display.WindowRoleBar}
			switch mode {
			case "allocation":
				c.window = nil
			case "dispatch":
				c.window.configuredValue = false
				c.err = fmt.Errorf("configure transport failed")
			case "closed":
				c.window.closedValue = true
			case "size":
				opts.Width = 0
			}
			if _, err := b.CreateBar(opts); err == nil {
				t.Fatal("expected create failure")
			}
			if c.window != nil && !c.window.destroyed {
				t.Fatal("native surface leaked")
			}
		})
	}
}

func TestDispatchAndPresentationFailures(t *testing.T) {
	b, c, s := testBackend(t)
	b.running = true
	if err := b.ProcessEvents(context.Background()); err == nil {
		t.Fatal("second dispatch allowed")
	}
	b.running = false
	c.err = fmt.Errorf("dispatch failed")
	if err := b.ProcessEvents(context.Background()); err == nil {
		t.Fatal("lost dispatch error")
	}
	c.err = nil
	b.SetKeyHandler(func(uint32) error { return fmt.Errorf("handler failed") })
	c.queue = []inputEvent{{kind: 3, id: s.id, key: 'a'}}
	if err := b.ProcessEvents(context.Background()); err == nil {
		t.Fatal("lost callback error")
	}
	update(t, s)
	if err := s.Show(); err != nil {
		t.Fatal(err)
	}
	c.window.err = fmt.Errorf("presentation failed")
	if _, err := b.tick(); err == nil {
		t.Fatal("lost presentation failure")
	}
	c.window.err = nil
	c.window.w = 0
	if _, err := b.tick(); err == nil {
		t.Fatal("accepted invalid configure")
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := b.tick(); err == nil {
		t.Fatal("dispatch after close")
	}
	for _, call := range []func() error{s.Hide, s.Invalidate, func() error { return s.SetSize(1, 1) }, func() error { return s.Update(image.NewRGBA(image.Rect(0, 0, 1, 1)), nil, nil, nil) }} {
		if err := call(); err == nil {
			t.Fatal("mutation after close")
		}
	}
	if err := s.Update(image.NewRGBA(image.Rectangle{}), nil, nil, nil); err == nil {
		t.Fatal("empty image accepted")
	}
}
