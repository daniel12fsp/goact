//go:build unit

package display

import (
	"testing"
)

func TestFyneBackendImplementsDisplayBackend(t *testing.T) {
	var _ DisplayBackend = (*FyneBackend)(nil)
}

func TestFyneBackendName(t *testing.T) {
	backend := NewFyneBackend()
	if backend.Name() != "fyne" {
		t.Errorf("expected name 'fyne', got %q", backend.Name())
	}
}

func TestFyneBackendInit(t *testing.T) {
	backend := NewFyneBackend()
	cfg := &DisplayConfig{
		Type:     "fyne",
		Position: PositionTop,
		Height:   30,
	}
	err := backend.Init(cfg)
	if err != nil {
		t.Errorf("Init failed: %v", err)
	}
}

func TestFyneBackendCreateBar(t *testing.T) {
	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{Height: 30, Position: PositionTop})

	opts := BarOptions{
		Position: PositionTop,
		Height:   30,
		Width:    1920,
	}
	surface, err := backend.CreateBar(opts)
	if err != nil {
		t.Fatalf("CreateBar failed: %v", err)
	}
	if surface == nil {
		t.Fatal("expected non-nil BarSurface")
	}
}

func TestFyneBackendProcessEvents(t *testing.T) {
	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{})
	err := backend.ProcessEvents()
	if err != nil {
		t.Errorf("ProcessEvents failed: %v", err)
	}
}

func TestFyneBackendClose(t *testing.T) {
	backend := NewFyneBackend()
	_ = backend.Init(&DisplayConfig{})
	err := backend.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}
