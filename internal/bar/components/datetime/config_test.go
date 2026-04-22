package datetime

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

func TestDefaultConfigFormat(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Format == "" {
		t.Error("expected Format")
	}
}

func TestDefaultConfigPadding(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Padding[0] != 0 || cfg.Padding[1] != 5 || cfg.Padding[2] != 0 || cfg.Padding[3] != 5 {
		t.Errorf("expected padding [0,5,0,5], got %v", cfg.Padding)
	}
}

func TestDefaultConfigSegment(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Segment.Background == nil {
		t.Error("expected Segment.Background")
	}
}
