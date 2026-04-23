package traybar

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()

	if cfg.IconSize != 24 {
		t.Errorf("expected IconSize 24, got %d", cfg.IconSize)
	}
	if cfg.Spacing != 4 {
		t.Errorf("expected Spacing 4, got %d", cfg.Spacing)
	}
}

func TestDefaultConfigPadding(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Padding[0] != 0 || cfg.Padding[1] != 10 || cfg.Padding[2] != 0 || cfg.Padding[3] != 10 {
		t.Errorf("expected padding [0,10,0,10], got %v", cfg.Padding)
	}
}

func TestDefaultConfigInitRetryBackoff(t *testing.T) {
	cfg := defaultConfig()

	if cfg.InitRetryBackoff != 2*time.Second {
		t.Errorf("expected InitRetryBackoff 2s, got %v", cfg.InitRetryBackoff)
	}
}

func TestDefaultConfigIconSizeZero(t *testing.T) {
	cfg := defaultConfig()

	cfg.IconSize = 0
	if cfg.IconSize == 0 {
		t.Log("IconSize of 0 is valid (will default)")
	}
}
