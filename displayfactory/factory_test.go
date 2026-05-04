package displayfactory

import (
	"os"
	"testing"

	display "ui_toolkit/displayer"
)

func TestNewDisplayBackend_X11(t *testing.T) {
	backend, err := NewDisplayBackend(display.DisplayX11)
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
	backend, err := NewDisplayBackend(display.DisplayPNG)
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
	_, err := NewDisplayBackend(display.DisplayAuto)
	if err == nil {
		t.Fatal("NewDisplayBackend(auto) without DISPLAY should fail")
	}
}
