package display

import (
	"testing"
)

func TestNewDisplayBackendFyne(t *testing.T) {
	t.Run("creates fyne backend", func(t *testing.T) {
		backend, err := NewDisplayBackend("fyne")
		if err != nil {
			t.Fatalf("failed to create fyne backend: %v", err)
		}
		if backend.Name() != "fyne" {
			t.Errorf("expected 'fyne', got %q", backend.Name())
		}
	})
}
