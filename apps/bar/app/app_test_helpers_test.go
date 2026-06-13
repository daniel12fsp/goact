package app_test

import (
	"os"
	"testing"

	barapp "toolkit/apps/bar/app"
	toolkitimage "toolkit/image"
)

func TestMain(m *testing.M) {
	toolkitimage.SetAssetBaseDir("../assets/icons")
	os.Exit(m.Run())
}

func newTestBar(t *testing.T, cfg barapp.Config) *barapp.App {
	t.Helper()
	bar, err := barapp.New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return bar
}
