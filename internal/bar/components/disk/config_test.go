package disk

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()

	if cfg.UpdateInterval != 30*time.Second {
		t.Errorf("expected UpdateInterval 30s, got %v", cfg.UpdateInterval)
	}
}

func TestDefaultConfigIcon(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Icon == "" {
		t.Error("expected Icon")
	}
}

func TestDefaultConfigMountPoint(t *testing.T) {
	cfg := defaultConfig()

	if cfg.MountPoint == "" {
		t.Error("expected MountPoint")
	}
}

func TestDefaultConfigIconsCharging(t *testing.T) {
	cfg := defaultConfig()

	if cfg.ImageSrc == "" {
		t.Error("expected ImageSrc")
	}
}

func TestDefaultConfigPadding(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Padding[0] != 0 || cfg.Padding[1] != 5 || cfg.Padding[2] != 0 || cfg.Padding[3] != 5 {
		t.Errorf("expected padding [0,5,0,5], got %v", cfg.Padding)
	}
}
