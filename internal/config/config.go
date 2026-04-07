package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Bar      BarConfig      `toml:"bar"`
	Security SecurityConfig `toml:"security"`
	Modules  ModulesConfig  `toml:"modules"`
}

type BarConfig struct {
	Display  string `toml:"display"`
	Position string `toml:"position"`
	Height   int    `toml:"height"`
}

type SecurityConfig struct {
	AllowExec    bool   `toml:"allow_exec"`
	AllowNetwork bool   `toml:"allow_network"`
	MaxUpdateHz  int    `toml:"max_update_hz"`
	ConfigPerms  string `toml:"config_permissions"`
}

type ModulesConfig struct {
	Order   []string                  `toml:"order"`
	Modules map[string]toml.Primitive `toml:",inline"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var cfg Config
	if _, err := toml.DecodeReader(file, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	applyDefaults(&cfg)

	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.Bar.Display == "" {
		cfg.Bar.Display = "auto"
	}
	if cfg.Bar.Position == "" {
		cfg.Bar.Position = "top"
	}
	if cfg.Bar.Height == 0 {
		cfg.Bar.Height = 30
	}
	if cfg.Security.ConfigPerms == "" {
		cfg.Security.ConfigPerms = "strict"
	}
	if cfg.Security.MaxUpdateHz == 0 {
		cfg.Security.MaxUpdateHz = 30
	}
}

func ValidateConfig(cfg *Config) error {
	if cfg.Bar.Display != "auto" && cfg.Bar.Display != "x11" && cfg.Bar.Display != "wayland" {
		return fmt.Errorf("invalid display backend: %s", cfg.Bar.Display)
	}

	if cfg.Bar.Position != "top" && cfg.Bar.Position != "bottom" {
		return fmt.Errorf("invalid bar position: %s", cfg.Bar.Position)
	}

	if cfg.Bar.Height < 1 || cfg.Bar.Height > 500 {
		return fmt.Errorf("invalid bar height: %d (must be 1-500)", cfg.Bar.Height)
	}

	if cfg.Security.ConfigPerms != "strict" && cfg.Security.ConfigPerms != "loose" {
		return fmt.Errorf("invalid config_permissions: %s", cfg.Security.ConfigPerms)
	}

	if cfg.Security.MaxUpdateHz < 1 || cfg.Security.MaxUpdateHz > 1000 {
		return fmt.Errorf("invalid max_update_hz: %d (must be 1-1000)", cfg.Security.MaxUpdateHz)
	}

	return nil
}
