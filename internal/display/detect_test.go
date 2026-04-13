package display

import (
	"testing"
)

func TestNewDisplayBackendX11(t *testing.T) {
	t.Run("creates x11 backend", func(t *testing.T) {
		backend, err := NewDisplayBackend("x11")
		if err != nil {
			t.Fatalf("failed to create x11 backend: %v", err)
		}
		if backend.Name() != "x11" {
			t.Errorf("expected 'x11', got %q", backend.Name())
		}
	})
}
