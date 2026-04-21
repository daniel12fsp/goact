package ram

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()

	if cfg.UpdateInterval != 2*time.Second {
		t.Errorf("expected UpdateInterval 2s, got %v", cfg.UpdateInterval)
	}
}

func TestDefaultConfigIcon(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Icon == "" {
		t.Error("expected Icon")
	}
}

func TestDefaultConfigImageSrc(t *testing.T) {
	cfg := defaultConfig()

	if cfg.ImageSrc == "" {
		t.Error("expected ImageSrc")
	}
}
