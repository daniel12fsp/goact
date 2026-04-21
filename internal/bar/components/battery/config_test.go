package battery

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := defaultConfig()

	if cfg.UpdateInterval != 5*time.Second {
		t.Errorf("expected UpdateInterval 5s, got %v", cfg.UpdateInterval)
	}
}

func TestDefaultConfigIcons(t *testing.T) {
	cfg := defaultConfig()

	if cfg.Icons.Charging == "" {
		t.Error("expected Charging icon")
	}
	if cfg.Icons.Discharging == "" {
		t.Error("expected Discharging icon")
	}
	if cfg.Icons.Full == "" {
		t.Error("expected Full icon")
	}
	if cfg.Icons.Low == "" {
		t.Error("expected Low icon")
	}
}

func TestDefaultConfigImageSrcs(t *testing.T) {
	cfg := defaultConfig()

	if cfg.ImageSrcs.ChargingImageSrc == "" {
		t.Error("expected ChargingImageSrc")
	}
	if cfg.ImageSrcs.DischargingImageSrc == "" {
		t.Error("expected DischargingImageSrc")
	}
	if cfg.ImageSrcs.FullImageSrc == "" {
		t.Error("expected FullImageSrc")
	}
	if cfg.ImageSrcs.LowImageSrc == "" {
		t.Error("expected LowImageSrc")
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
	if cfg.Segment.Foreground == nil {
		t.Error("expected Segment.Foreground")
	}
}
