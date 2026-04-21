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

func TestDefaultConfigIconSrcs(t *testing.T) {
	cfg := defaultConfig()

	if cfg.IconSrcs.MutedIconSrc == "" {
		t.Error("expected MutedIconSrc")
	}
	if cfg.IconSrcs.ActiveIconSrc == "" {
		t.Error("expected ActiveIconSrc")
	}
}
