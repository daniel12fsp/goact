package volume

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
	if cfg.Icons.Low == "" {
		t.Error("expected Low icon")
	}
	if cfg.Icons.Medium == "" {
		t.Error("expected Medium icon")
	}
	if cfg.Icons.High == "" {
		t.Error("expected High icon")
	}
}

func TestDefaultConfigImageSrcs(t *testing.T) {
	cfg := defaultConfig()

	if cfg.ImageSrcs.Muted == "" {
		t.Error("expected muted image source")
	}
	if cfg.ImageSrcs.Low == "" {
		t.Error("expected low image source")
	}
	if cfg.ImageSrcs.Medium == "" {
		t.Error("expected medium image source")
	}
	if cfg.ImageSrcs.High == "" {
		t.Error("expected high image source")
	}
}

func TestDefaultConfigPadding(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Padding[0] != 0 || cfg.Padding[1] != 10 || cfg.Padding[2] != 0 || cfg.Padding[3] != 10 {
		t.Errorf("expected padding [0,10,0,10], got %v", cfg.Padding)
	}
}
