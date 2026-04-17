package config

import (
	"path/filepath"
	"testing"
)

func TestThemePresetsLoadAndValidate(t *testing.T) {
	themes := []string{"modern", "minimalist", "random", "obsidian", "steel", "ember"}

	for _, theme := range themes {
		t.Run(theme, func(t *testing.T) {
			path := filepath.Join("..", "..", "config", "themes", theme+".toml")
			cfg, err := LoadConfig(path)
			if err != nil {
				t.Fatalf("LoadConfig(%q) returned error: %v", path, err)
			}
			if err := ValidateConfig(cfg); err != nil {
				t.Fatalf("ValidateConfig(%q) returned error: %v", path, err)
			}
		})
	}
}
