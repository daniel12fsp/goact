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
