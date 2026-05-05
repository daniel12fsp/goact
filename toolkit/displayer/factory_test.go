package display

import (
	"context"
	"errors"
	"os"
	"testing"
)

// stubBackend is a minimal DisplayBackend used in tests.
type stubBackend struct {
	name string
}

func (s *stubBackend) Init(_ *DisplayConfig) error                 { return nil }
func (s *stubBackend) CreateBar(_ BarOptions) (BarSurface, error)  { return nil, errors.New("not implemented") }
func (s *stubBackend) CreateTrayWindow(_ BarOptions) (BarSurface, error) { return nil, errors.New("not implemented") }
func (s *stubBackend) ProcessEvents(_ context.Context) error           { return nil }
func (s *stubBackend) ProcessTrayEvents() error                    { return nil }
func (s *stubBackend) Close() error                                { return nil }
func (s *stubBackend) Name() string                                { return s.name }
func (s *stubBackend) SetClickHandler(_ func(interface{}) error)   {}
func (s *stubBackend) SetKeyHandler(_ func(uint32) error)          {}

func init() {
	RegisterBackend(DisplayX11, func() (DisplayBackend, error) {
		return &stubBackend{name: "x11"}, nil
	})
	RegisterBackend(DisplayPNG, func() (DisplayBackend, error) {
		return &stubBackend{name: "png"}, nil
	})
}

func TestNewDisplayBackend_X11(t *testing.T) {
	backend, err := NewDisplayBackend(DisplayX11)
	if err != nil {
		t.Fatalf("NewDisplayBackend(x11) error = %v", err)
	}
	if backend == nil {
		t.Fatal("NewDisplayBackend(x11) returned nil")
	}
	if backend.Name() != "x11" {
		t.Errorf("Name() = %q, want %q", backend.Name(), "x11")
	}
	if err := backend.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

func TestNewDisplayBackend_PNG(t *testing.T) {
	backend, err := NewDisplayBackend(DisplayPNG)
	if err != nil {
		t.Fatalf("NewDisplayBackend(png) error = %v", err)
	}
	if backend == nil {
		t.Fatal("NewDisplayBackend(png) returned nil")
	}
	if backend.Name() != "png" {
		t.Errorf("Name() = %q, want %q", backend.Name(), "png")
	}
	if err := backend.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

func TestNewDisplayBackend_Invalid(t *testing.T) {
	_, err := NewDisplayBackend("invalid")
	if err == nil {
		t.Fatal("NewDisplayBackend(invalid) expected error")
	}
}

func TestNewDisplayBackend_Auto(t *testing.T) {
	if err := os.Unsetenv("DISPLAY"); err != nil {
		t.Fatalf("unsetenv: %v", err)
	}
	_, err := NewDisplayBackend(DisplayAuto)
	if err == nil {
		t.Fatal("NewDisplayBackend(auto) without DISPLAY should fail")
	}
}
