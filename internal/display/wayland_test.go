package display

import (
	"testing"
)

func TestWaylandBackend_Init(t *testing.T) {
	backend := NewWaylandBackend()

	cfg := DefaultDisplayConfig()
	err := backend.Init(cfg)
	if err != nil {
		t.Fatalf("expected no error on init, got: %v", err)
	}

	err = backend.Init(cfg)
	if err != ErrAlreadyInit {
		t.Errorf("expected ErrAlreadyInit on second init, got: %v", err)
	}
}

func TestWaylandBackend_Init_NilConfig(t *testing.T) {
	backend := NewWaylandBackend()

	err := backend.Init(nil)
	if err != nil {
		t.Fatalf("expected no error with nil config, got: %v", err)
	}
}

func TestWaylandBackend_CreateBar_NotInit(t *testing.T) {
	backend := NewWaylandBackend()

	_, err := backend.CreateBar(BarOptions{Height: 30})
	if err != ErrBackendNotInit {
		t.Errorf("expected ErrBackendNotInit, got: %v", err)
	}
}

func TestWaylandBackend_CreateBar_InvalidHeight(t *testing.T) {
	backend := NewWaylandBackend()
	_ = backend.Init(DefaultDisplayConfig())

	_, err := backend.CreateBar(BarOptions{Height: 0})
	if err != ErrInvalidHeight {
		t.Errorf("expected ErrInvalidHeight, got: %v", err)
	}
}

func TestWaylandBackend_CreateBar_Success(t *testing.T) {
	backend := NewWaylandBackend()
	_ = backend.Init(DefaultDisplayConfig())

	surface, err := backend.CreateBar(BarOptions{
		Height:   30,
		Width:    1920,
		Position: PositionTop,
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if surface == nil {
		t.Fatal("expected surface, got nil")
	}
}

func TestWaylandBackend_Close(t *testing.T) {
	backend := NewWaylandBackend()
	_ = backend.Init(DefaultDisplayConfig())

	err := backend.Close()
	if err != nil {
		t.Fatalf("expected no error on close, got: %v", err)
	}
}

func TestWaylandBackend_Name(t *testing.T) {
	backend := NewWaylandBackend()
	if backend.Name() != "wayland" {
		t.Errorf("expected name 'wayland', got: %s", backend.Name())
	}
}

func TestWaylandBackend_ComputeAnchor(t *testing.T) {
	backend := NewWaylandBackend()

	tests := []struct {
		position Position
		expected int
	}{
		{PositionTop, AnchorTop | AnchorLeft | AnchorRight},
		{PositionBottom, AnchorBottom | AnchorLeft | AnchorRight},
		{PositionLeft, AnchorLeft | AnchorTop | AnchorBottom},
		{PositionRight, AnchorRight | AnchorTop | AnchorBottom},
	}

	for _, tt := range tests {
		result := backend.computeAnchor(tt.position)
		if result != tt.expected {
			t.Errorf("position %d: expected anchor %d, got %d", tt.position, tt.expected, result)
		}
	}
}

func TestWaylandBackend_ExclusiveZone(t *testing.T) {
	backend := NewWaylandBackend()
	cfg := &DisplayConfig{
		Type:     DisplayWayland,
		Position: PositionTop,
		Height:   35,
	}
	_ = backend.Init(cfg)

	if backend.GetExclusiveZone() != 35 {
		t.Errorf("expected exclusive zone 35, got %d", backend.GetExclusiveZone())
	}

	if backend.GetLayer() != LayerOverlay {
		t.Errorf("expected layer %s, got %s", LayerOverlay, backend.GetLayer())
	}
}

func TestWaylandBarSurface_Operations(t *testing.T) {
	backend := NewWaylandBackend()
	_ = backend.Init(DefaultDisplayConfig())

	surface, _ := backend.CreateBar(BarOptions{Height: 30})

	err := surface.SetSize(1920, 30)
	if err != nil {
		t.Errorf("SetSize failed: %v", err)
	}

	err = surface.SetPosition(0, 0)
	if err != nil {
		t.Errorf("SetPosition failed: %v", err)
	}

	err = surface.Show()
	if err != nil {
		t.Errorf("Show failed: %v", err)
	}

	err = surface.Hide()
	if err != nil {
		t.Errorf("Hide failed: %v", err)
	}

	err = surface.Invalidate()
	if err != nil {
		t.Errorf("Invalidate failed: %v", err)
	}

	err = surface.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

func TestWaylandBarSurface_LayerOperations(t *testing.T) {
	backend := NewWaylandBackend()
	_ = backend.Init(DefaultDisplayConfig())

	surface, _ := backend.CreateBar(BarOptions{Height: 30})

	ws := surface.(*WaylandBarSurface)

	err := ws.SetLayer(LayerTop)
	if err != nil {
		t.Errorf("SetLayer(Top) failed: %v", err)
	}

	if ws.GetLayer() != LayerTop {
		t.Errorf("expected layer %s, got %s", LayerTop, ws.GetLayer())
	}

	err = ws.SetLayer("invalid")
	if err == nil {
		t.Error("expected error for invalid layer")
	}
}

func TestWaylandBarSurface_ExclusiveZone(t *testing.T) {
	backend := NewWaylandBackend()
	_ = backend.Init(DefaultDisplayConfig())

	surface, _ := backend.CreateBar(BarOptions{Height: 30})

	ws := surface.(*WaylandBarSurface)

	err := ws.SetExclusiveZone(50)
	if err != nil {
		t.Errorf("SetExclusiveZone failed: %v", err)
	}

	if ws.GetExclusiveZone() != 50 {
		t.Errorf("expected exclusive zone 50, got %d", ws.GetExclusiveZone())
	}
}

func TestWaylandBarSurface_Anchor(t *testing.T) {
	backend := NewWaylandBackend()
	_ = backend.Init(DefaultDisplayConfig())

	surface, _ := backend.CreateBar(BarOptions{
		Height:   30,
		Position: PositionBottom,
	})

	ws := surface.(*WaylandBarSurface)

	expectedAnchor := AnchorBottom | AnchorLeft | AnchorRight
	if ws.GetAnchor() != expectedAnchor {
		t.Errorf("expected anchor %d, got %d", expectedAnchor, ws.GetAnchor())
	}
}
