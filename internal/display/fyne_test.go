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

func TestFyneBarSurfaceImplementsBarSurfaceInterface(t *testing.T) {
	var _ BarSurface = (*FyneBarSurface)(nil)
}
