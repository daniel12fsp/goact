package main

import "testing"

func TestBuildRuntimeConfig(t *testing.T) {
	cfg := buildRuntimeConfig()
	if cfg == nil {
		t.Fatal("buildRuntimeConfig() returned nil")
	}
	if cfg.Bar.Height != 30 {
		t.Fatalf("expected bar height 30, got %d", cfg.Bar.Height)
	}
	if !cfg.UI.Enabled {
		t.Fatal("expected UI to be enabled")
	}
}
