package display

import (
	"context"
	"errors"
	"os"
	"testing"
)

// stubBackend is a minimal Backend used in tests.
type stubBackend struct {
	name string
}

func (s *stubBackend) Init(_ *Config) error                 { return nil }
func (s *stubBackend) CreateBar(_ BarOptions) (BarSurface, error)  { return nil, errors.New("not implemented") }
func (s *stubBackend) CreateTrayWindow(_ BarOptions) (BarSurface, error) { return nil, errors.New("not implemented") }
func (s *stubBackend) ProcessEvents(_ context.Context) error           { return nil }
func (s *stubBackend) ProcessTrayEvents() error                    { return nil }
func (s *stubBackend) Close() error                                { return nil }
func (s *stubBackend) Name() string                                { return s.name }
func (s *stubBackend) SetClickHandler(_ func(interface{}) error)   {}
func (s *stubBackend) SetKeyHandler(_ func(uint32) error)          {}

func init() {
	RegisterBackend(DisplayX11, func() (Backend, error) {
		return &stubBackend{name: "x11"}, nil
	})
	RegisterBackend(DisplayPNG, func() (Backend, error) {
		return &stubBackend{name: "png"}, nil
	})
}

func TestNewBackend_X11(t *testing.T) {
	backend, err := NewBackend(DisplayX11)
	if err != nil {
		t.Fatalf("NewBackend(x11) error = %v", err)
	}
	if backend == nil {
		t.Fatal("NewBackend(x11) returned nil")
	}
	if backend.Name() != "x11" {
		t.Errorf("Name() = %q, want %q", backend.Name(), "x11")
	}
	if err := backend.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

func TestNewBackend_PNG(t *testing.T) {
	backend, err := NewBackend(DisplayPNG)
	if err != nil {
		t.Fatalf("NewBackend(png) error = %v", err)
	}
	if backend == nil {
		t.Fatal("NewBackend(png) returned nil")
	}
	if backend.Name() != "png" {
		t.Errorf("Name() = %q, want %q", backend.Name(), "png")
	}
	if err := backend.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}
}

func TestNewBackend_Invalid(t *testing.T) {
	_, err := NewBackend("invalid")
	if err == nil {
		t.Fatal("NewBackend(invalid) expected error")
	}
}

func TestNewBackend_Auto(t *testing.T) {
	if err := os.Unsetenv("DISPLAY"); err != nil {
		t.Fatalf("unsetenv: %v", err)
	}
	_, err := NewBackend(DisplayAuto)
	if err == nil {
		t.Fatal("NewBackend(auto) without DISPLAY should fail")
	}
}
