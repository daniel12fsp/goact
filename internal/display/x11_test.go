package display

import (
	"testing"
)

func TestX11Backend_Init(t *testing.T) {
	backend := NewX11Backend()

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

func TestX11Backend_Init_NilConfig(t *testing.T) {
	backend := NewX11Backend()

	err := backend.Init(nil)
	if err != nil {
		t.Fatalf("expected no error with nil config, got: %v", err)
	}
}

func TestX11Backend_CreateBar_NotInit(t *testing.T) {
	backend := NewX11Backend()

	_, err := backend.CreateBar(BarOptions{Height: 30})
	if err != ErrBackendNotInit {
		t.Errorf("expected ErrBackendNotInit, got: %v", err)
	}
}

func TestX11Backend_CreateBar_InvalidHeight(t *testing.T) {
	backend := NewX11Backend()
	_ = backend.Init(DefaultDisplayConfig())

	_, err := backend.CreateBar(BarOptions{Height: 0})
	if err != ErrInvalidHeight {
		t.Errorf("expected ErrInvalidHeight, got: %v", err)
	}

	_, err = backend.CreateBar(BarOptions{Height: -10})
	if err != ErrInvalidHeight {
		t.Errorf("expected ErrInvalidHeight, got: %v", err)
	}
}

func TestX11Backend_CreateBar_Success(t *testing.T) {
	backend := NewX11Backend()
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

func TestX11Backend_Close(t *testing.T) {
	backend := NewX11Backend()
	_ = backend.Init(DefaultDisplayConfig())

	err := backend.Close()
	if err != nil {
		t.Fatalf("expected no error on close, got: %v", err)
	}
}

func TestX11Backend_Name(t *testing.T) {
	backend := NewX11Backend()
	if backend.Name() != "x11" {
		t.Errorf("expected name 'x11', got: %s", backend.Name())
	}
}

func TestX11BarSurface_Operations(t *testing.T) {
	backend := NewX11Backend()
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
