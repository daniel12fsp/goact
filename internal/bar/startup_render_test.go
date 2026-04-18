package bar

import (
	"context"
	"image"
	"testing"

	"my_bar/internal/config"
	"my_bar/internal/display"
	"my_bar/internal/bar_components"
	"my_bar/internal/registry"
	"my_bar/internal/render"
)

type startupOrderSurface struct {
	order []string
}

func (s *startupOrderSurface) SetSize(width, height int) error { return nil }
func (s *startupOrderSurface) SetPosition(x, y int) error      { return nil }
func (s *startupOrderSurface) Show() error {
	s.order = append(s.order, "show")
	return nil
}
func (s *startupOrderSurface) Hide() error       { return nil }
func (s *startupOrderSurface) Invalidate() error { return nil }
func (s *startupOrderSurface) Close() error      { return nil }
func (s *startupOrderSurface) Update(img image.Image, regions []render.ClickRegion, clickHandler func(x, y int) error, hoverHandler func(x, y int, tooltip string)) error {
	s.order = append(s.order, "update")
	return nil
}
func (s *startupOrderSurface) GetWidth() int  { return 1920 }
func (s *startupOrderSurface) GetHeight() int { return 30 }
func (s *startupOrderSurface) GetWindow() any { return uint32(42) }

type startupOrderBackend struct {
	surface *startupOrderSurface
}

func (b *startupOrderBackend) Init(cfg *display.DisplayConfig) error { return nil }
func (b *startupOrderBackend) CreateBar(opts display.BarOptions) (display.BarSurface, error) {
	return b.surface, nil
}
func (b *startupOrderBackend) CreateTrayWindow(opts display.BarOptions) (display.BarSurface, error) {
	return nil, nil
}
func (b *startupOrderBackend) ProcessEvents(ctx context.Context) error { return nil }
func (b *startupOrderBackend) ProcessTrayEvents() error                { return nil }
func (b *startupOrderBackend) Close() error                            { return nil }
func (b *startupOrderBackend) Name() string                            { return "startup-mock" }
func (b *startupOrderBackend) SetClickHandler(handler func(interface{}) error) {
}

type startupOrderModule struct{}

func (m *startupOrderModule) Name() string { return "startup_order_module" }
func (m *startupOrderModule) Capabilities() []module.Capability {
	return nil
}
func (m *startupOrderModule) Render(ctx context.Context) (*module.RenderTree, error) {
	return &module.RenderTree{Root: &module.Node{Type: module.NodeText, Text: "ok", ModuleName: m.Name()}}, nil
}
func (m *startupOrderModule) Start(ctx context.Context, host module.ModuleHost) error { return nil }
func (m *startupOrderModule) Stop() error                                             { return nil }
func (m *startupOrderModule) SetPosition(x int)                                       {}
func (m *startupOrderModule) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	_ = ctx
	_ = ev
	return false
}

func TestStart_RendersBeforeShow(t *testing.T) {
	registry.Register("startup_order_module", func() module.Module {
		return &startupOrderModule{}
	})

	surface := &startupOrderSurface{}
	backend := &startupOrderBackend{surface: surface}

	originalFactory := newDisplayBackend
	newDisplayBackend = func(displayType string) (display.DisplayBackend, error) {
		return backend, nil
	}
	defer func() {
		newDisplayBackend = originalFactory
	}()

	cfg := &config.Config{
		Bar: config.BarConfig{
			Display:  display.DisplayX11,
			Position: "top",
			Height:   30,
		},
		Theme: config.DefaultThemeConfig(),
		Security: config.SecurityConfig{
			MaxUpdateHz: 1,
		},
		Modules: config.ModulesConfig{
			Order: []string{"startup_order_module"},
		},
	}

	b := New(cfg, false, false)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := b.Start(ctx); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer b.Stop()

	updateIdx := -1
	showIdx := -1
	for i, entry := range surface.order {
		if entry == "update" && updateIdx == -1 {
			updateIdx = i
		}
		if entry == "show" && showIdx == -1 {
			showIdx = i
		}
	}

	if updateIdx == -1 {
		t.Fatalf("expected update call before show, calls=%v", surface.order)
	}
	if showIdx == -1 {
		t.Fatalf("expected show call, calls=%v", surface.order)
	}
	if showIdx < updateIdx {
		t.Fatalf("expected update before show, calls=%v", surface.order)
	}
}
