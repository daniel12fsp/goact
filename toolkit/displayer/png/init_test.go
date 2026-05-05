package png

import (
	"testing"

	display "toolkit/displayer"
)

// TestInit_BackendRegistered verifies that importing the png package
// (triggering its init()) registers the PNG backend factory so that
// NewDisplayBackend("png") finds it.
func TestInit_BackendRegistered(t *testing.T) {
	backend, err := display.NewDisplayBackend(display.DisplayPNG)
	if err != nil {
		t.Fatalf("NewDisplayBackend(png) returned error (factory not registered?): %v", err)
	}
	if backend == nil {
		t.Fatal("NewDisplayBackend(png) returned nil backend")
	}
	if err := backend.Close(); err != nil {
		t.Errorf("Close() returned error: %v", err)
	}
}
