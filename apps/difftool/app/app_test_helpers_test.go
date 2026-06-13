package app

import "testing"

func newTestAppWithResult(t *testing.T, result *DiffResult) *App {
	t.Helper()
	app, err := New(Config{Result: result})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return app
}
