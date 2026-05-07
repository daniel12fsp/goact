package x11

import (
	"testing"

	display "toolkit/displayer"
)

// TestInit_BackendRegistered verifies that importing the x11 package
// (triggering its init()) registers the X11 backend factory so that
// NewBackend("x11") finds it.
func TestInit_BackendRegistered(t *testing.T) {
	backend, err := display.NewBackend(display.DisplayX11)
	if err != nil {
		t.Fatalf("NewBackend(x11) returned error (factory not registered?): %v", err)
	}
	if backend == nil {
		t.Fatal("NewBackend(x11) returned nil backend")
	}
	if err := backend.Close(); err != nil {
		t.Errorf("Close() returned error: %v", err)
	}
}
