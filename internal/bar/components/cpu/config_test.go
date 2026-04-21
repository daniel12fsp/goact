package cpu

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

func TestDefaultConfigPadding(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Padding[0] != 0 || cfg.Padding[1] != 10 || cfg.Padding[2] != 0 || cfg.Padding[3] != 10 {
		t.Errorf("expected padding [0,10,0,10], got %v", cfg.Padding)
	}
}

func TestDefaultConfigSegment(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Segment.Background == nil {
		t.Error("expected Segment.Background")
	}
}
