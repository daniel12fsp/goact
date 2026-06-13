package app

import "testing"

func newInternalTestApp(t *testing.T, modes ...Mode) *App {
	t.Helper()
	app, err := New(Config{Modes: modes})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return app
}
