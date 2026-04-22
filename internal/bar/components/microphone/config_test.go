package microphone

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()

	if cfg.UpdateInterval != 1*time.Second {
		t.Errorf("expected UpdateInterval 1s, got %v", cfg.UpdateInterval)
	}
}

func TestDefaultConfigIcons(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Icons.Muted == "" {
		t.Error("expected Muted icon")
	}
	if cfg.Icons.Active == "" {
		t.Error("expected Active icon")
	}
}

func TestDefaultConfigImageSrcs(t *testing.T) {
	cfg := defaultConfig()

	if cfg.ImageSrcs.MutedImageSrc == "" {
		t.Error("expected MutedImageSrc")
	}
	if cfg.ImageSrcs.ActiveImageSrc == "" {
		t.Error("expected ActiveImageSrc")
	}
}

func TestDefaultConfigPadding(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Padding[0] != 0 || cfg.Padding[1] != 5 || cfg.Padding[2] != 0 || cfg.Padding[3] != 5 {
		t.Errorf("expected padding [0,5,0,5], got %v", cfg.Padding)
	}
}
