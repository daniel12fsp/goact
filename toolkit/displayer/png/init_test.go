package png

import (
	"testing"

	display "toolkit/displayer"
)

// TestInit_BackendRegistered verifies that importing the png package
// (triggering its init()) registers the PNG backend factory so that
// NewBackend("png") finds it.
func TestInit_BackendRegistered(t *testing.T) {
	backend, err := display.NewBackend(display.DisplayPNG)
	if err != nil {
		t.Fatalf("NewBackend(png) returned error (factory not registered?): %v", err)
	}
	if backend == nil {
		t.Fatal("NewBackend(png) returned nil backend")
	}
	if err := backend.Close(); err != nil {
		t.Errorf("Close() returned error: %v", err)
	}
}
