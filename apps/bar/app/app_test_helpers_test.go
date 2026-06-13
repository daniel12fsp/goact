package app_test

import (
	"testing"

	barapp "toolkit/apps/bar/app"
)

func newTestBar(t *testing.T, cfg barapp.Config) *barapp.App {
	t.Helper()
	bar, err := barapp.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return bar
}
