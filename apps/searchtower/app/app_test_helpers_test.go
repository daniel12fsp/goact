package app_test

import (
	"testing"

	searchtower "toolkit/apps/searchtower/app"
)

func newTestApp(t *testing.T, modes ...searchtower.Mode) *searchtower.App {
	t.Helper()
	app, err := searchtower.New(searchtower.Config{Modes: modes})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return app
}
