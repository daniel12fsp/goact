package app_test

import (
	"testing"

	sampleapp "toolkit/apps/sample/app"
)

func newTestApp(t *testing.T) *sampleapp.App {
	t.Helper()
	app, err := sampleapp.New(sampleapp.DefaultConfig())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return app
}
