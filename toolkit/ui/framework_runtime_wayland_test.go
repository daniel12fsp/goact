package ui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	display "toolkit/displayer"
	"toolkit/dsl"
	"toolkit/render"
	"toolkit/ui/components"
)

type waylandRuntimeProvider struct {
	geometryProvider
	root dsl.Element
}

func (p *waylandRuntimeProvider) RuntimeRoot() dsl.Element { return p.root }

type waylandRuntimeBackend struct {
	testBackend
	name      string
	config    display.Config
	options   display.BarOptions
	surface   display.BarSurface
	initErr   error
	createErr error
	process   func(context.Context) error
}

func (b *waylandRuntimeBackend) Name() string { return b.name }
func (b *waylandRuntimeBackend) Init(config *display.Config) error {
	b.config = *config
	return b.initErr
}
func (b *waylandRuntimeBackend) CreateBar(options display.BarOptions) (display.BarSurface, error) {
	b.options = options
	return b.surface, b.createErr
}
func (b *waylandRuntimeBackend) ProcessEvents(ctx context.Context) error {
	if b.process != nil {
		return b.process(ctx)
	}
	return b.testBackend.ProcessEvents(ctx)
}

type waylandRuntimeSurface struct {
	testSurface
	width, height      int
	sizes, positions   int
	imageSize          image.Point
	updateErr, showErr error
}

func (s *waylandRuntimeSurface) GetWidth() int             { return s.width }
func (s *waylandRuntimeSurface) GetHeight() int            { return s.height }
func (s *waylandRuntimeSurface) GetScreenSize() (int, int) { return 1920, 1080 }
func (s *waylandRuntimeSurface) SetSize(w, h int) error {
	s.sizes++
	s.width, s.height = w, h
	return nil
}
func (s *waylandRuntimeSurface) SetPosition(int, int) error {
	s.positions++
	return nil
}
func (s *waylandRuntimeSurface) Show() error { return s.showErr }
func (s *waylandRuntimeSurface) Update(img image.Image, _ []render.ClickRegion, _ func(int, int) error, _ func(int, int, string)) error {
	s.imageSize = img.Bounds().Size()
	return s.updateErr
}

type waylandRuntimeRenderer struct{ testCanvasRenderer }

func (waylandRuntimeRenderer) Image(_ []*components.RenderTree, w, h int, _, _ *components.RenderColor, _ []components.LayoutUnit) (*image.RGBA, []render.ClickRegion, error) {
	return image.NewRGBA(image.Rect(0, 0, w, h)), nil, nil
}

func newWaylandTestRuntime(t *testing.T, provider RuntimeProvider, backend *waylandRuntimeBackend) *FrameworkRuntime {
	t.Helper()
	rt, err := NewFrameworkRuntime(provider, FrameworkDeps{
		Backend: backend, FontManager: &testFontManager{}, CanvasRender: waylandRuntimeRenderer{},
	})
	if err != nil {
		t.Fatalf("create runtime: %v", err)
	}
	t.Cleanup(func() {
		if err := rt.Close(); err != nil {
			t.Errorf("close runtime: %v", err)
		}
	})
	return rt
}

func TestWaylandRuntimeBackendIdentityAndInitialWidth(t *testing.T) {
	for _, tc := range []struct {
		name, backend, target, wantType string
		monitorWidth, wantWidth         int
	}{
		{name: "native default", backend: "wayland", wantType: "wayland", wantWidth: 100},
		{name: "native overrides stale target", backend: "wayland", target: "x11", wantType: "wayland", wantWidth: 100},
		{name: "native skips auto detection", backend: "wayland", target: "auto", wantType: "wayland", wantWidth: 100},
		{name: "monitor width passed through", backend: "wayland", wantType: "wayland", monitorWidth: 200, wantWidth: 200},
		{name: "legacy mock default", backend: "test", wantType: "x11"},
		{name: "legacy PNG target", backend: "png", target: "png", wantType: "png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			provider := &waylandRuntimeProvider{root: dsl.Window(map[string]any{
				"windowRole": "normal", "width": 100, "height": 800,
				"backendTarget": tc.target, "monitorWidth": tc.monitorWidth,
			})}
			backend := &waylandRuntimeBackend{name: tc.backend, surface: &waylandRuntimeSurface{width: 100, height: 800}}
			rt := newWaylandTestRuntime(t, provider, backend)
			if backend.config.Type != tc.wantType || rt.backendType != tc.wantType {
				t.Fatalf("backend type = %q/%q, want %q", backend.config.Type, rt.backendType, tc.wantType)
			}
			if backend.options.Width != tc.wantWidth || backend.options.Height != 800 || backend.options.WindowRole != display.WindowRoleNormal {
				t.Fatalf("unexpected initial options: %+v", backend.options)
			}
		})
	}
}

func TestWaylandRuntimeBarKeepsCompositorSelectedWidth(t *testing.T) {
	backend := &waylandRuntimeBackend{name: "wayland", surface: &waylandRuntimeSurface{width: 320, height: 40}}
	provider := &waylandRuntimeProvider{root: dsl.Window(map[string]any{"width": 100})}
	newWaylandTestRuntime(t, provider, backend)
	if backend.options.Width != 0 || backend.options.WindowRole != display.WindowRoleBar {
		t.Fatalf("bar options = %+v; want compositor-selected width", backend.options)
	}
}

func TestWaylandRuntimeConfiguredGeometryAndResize(t *testing.T) {
	provider := &waylandRuntimeProvider{
		geometryProvider: geometryProvider{w: 100, h: 800, center: true},
		root:             dsl.Window(map[string]any{"windowRole": "normal", "monitorWidth": 100, "height": 800}),
	}
	surface := &waylandRuntimeSurface{width: 120, height: 600}
	backend := &waylandRuntimeBackend{name: "wayland", surface: surface}
	rt := newWaylandTestRuntime(t, provider, backend)
	for _, size := range []image.Point{image.Pt(120, 600), image.Pt(160, 640)} {
		// Simulate a completed compositor configure between frames.
		surface.width, surface.height = size.X, size.Y
		if err := rt.RenderFrame(context.Background()); err != nil {
			t.Fatalf("render frame: %v", err)
		}
		if surface.imageSize != size {
			t.Fatalf("frame size = %v, want configured %v", surface.imageSize, size)
		}
		img, err := rt.CaptureScreenshot(context.Background())
		if err != nil {
			t.Fatalf("capture screenshot: %v", err)
		}
		if img.Bounds().Size() != size {
			t.Fatalf("screenshot size = %v, want configured %v", img.Bounds().Size(), size)
		}
	}
	if surface.sizes != 0 || surface.positions != 0 {
		t.Fatalf("Wayland geometry setters called: size=%d position=%d", surface.sizes, surface.positions)
	}
}

func TestWaylandRuntimeLegacyGeometryUnchanged(t *testing.T) {
	for _, name := range []string{"x11", "png"} {
		t.Run(name, func(t *testing.T) {
			provider := &waylandRuntimeProvider{
				geometryProvider: geometryProvider{w: 100, h: 80, center: true},
				root:             dsl.Window(map[string]any{"backendTarget": name}),
			}
			surface := &waylandRuntimeSurface{width: 120, height: 60}
			rt := newWaylandTestRuntime(t, provider, &waylandRuntimeBackend{name: name, surface: surface})
			if err := rt.RenderFrame(context.Background()); err != nil {
				t.Fatal(err)
			}
			if surface.sizes != 1 || surface.positions != 1 || surface.imageSize != image.Pt(100, 80) {
				t.Fatalf("legacy geometry changed: %+v", surface)
			}
		})
	}
}

func TestWaylandRuntimeDisplayErrors(t *testing.T) {
	for _, operation := range []string{"initialize display backend", "create bar surface", "update surface", "show surface", "process display events"} {
		t.Run(operation, func(t *testing.T) {
			cause := fmt.Errorf("compositor closed or disconnected")
			surface := &waylandRuntimeSurface{width: 100, height: 30}
			backend := &waylandRuntimeBackend{name: "wayland", surface: surface}
			setWaylandRuntimeDisplayError(backend, surface, operation, cause)
			rt, err := NewFrameworkRuntime(&waylandRuntimeProvider{root: dsl.Window(nil)}, FrameworkDeps{
				Backend: backend, FontManager: &testFontManager{}, CanvasRender: waylandRuntimeRenderer{},
			})
			if err == nil {
				t.Cleanup(func() {
					if err := rt.Close(); err != nil {
						t.Errorf("close runtime: %v", err)
					}
				})
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				err = rt.Run(ctx)
			}
			if !errors.Is(err, cause) || !strings.Contains(err.Error(), "toolkit/ui: "+operation) {
				t.Fatalf("error = %v, want contextual wrapped %v", err, cause)
			}
		})
	}
}

func setWaylandRuntimeDisplayError(backend *waylandRuntimeBackend, surface *waylandRuntimeSurface, operation string, cause error) {
	switch operation {
	case "initialize display backend":
		backend.initErr = cause
	case "create bar surface":
		backend.createErr = cause
	case "update surface":
		surface.updateErr = cause
	case "show surface":
		surface.showErr = cause
	case "process display events":
		backend.process = func(context.Context) error { return cause }
	}
}

func TestWaylandRuntimeRenderFailureCancelsEventProcessing(t *testing.T) {
	stopped := make(chan struct{})
	backend := &waylandRuntimeBackend{
		name:    "wayland",
		surface: &waylandRuntimeSurface{width: 100, height: 30, updateErr: fmt.Errorf("surface closed")},
		process: func(ctx context.Context) error {
			<-ctx.Done()
			close(stopped)
			return ctx.Err()
		},
	}
	rt := newWaylandTestRuntime(t, &waylandRuntimeProvider{root: dsl.Window(nil)}, backend)
	rt.requestRender()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := rt.runEventLoop(ctx); err == nil || !strings.Contains(err.Error(), "update surface") {
		t.Fatalf("event loop error = %v, want surface error", err)
	}
	select {
	case <-stopped:
	case <-ctx.Done():
		t.Fatal("event processor was not canceled after render failure")
	}
}
