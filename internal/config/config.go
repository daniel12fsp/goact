package config

import (
	"fmt"
	"os"
	"time"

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
	AllowExec            bool   `toml:"allow_exec"`
	AllowNetwork         bool   `toml:"allow_network"`
	MaxUpdateHz          int    `toml:"max_update_hz"`
	ConfigPerms          string `toml:"config_permissions"`
	VerifyPlugins        bool   `toml:"verify_plugins"`
	StrictPlugins        bool   `toml:"strict_plugins"`
	AllowUnsignedPlugins bool   `toml:"allow_unsigned_plugins"`
}

type ModulesConfig struct {
	Order   []string                  `toml:"order"`
	Modules map[string]toml.Primitive `toml:",inline"`
}

type ModuleConfig struct {
	Enabled        bool           `toml:"enabled"`
	Plugin         string         `toml:"plugin"`
	Capabilities   []string       `toml:"capabilities"`
	UpdateInterval string         `toml:"update_interval"`
	Config         toml.Primitive `toml:"config"`
}

type PluginConfig struct {
	Enabled        bool     `toml:"enabled"`
	Plugin         string   `toml:"plugin"`
	Capabilities   []string `toml:"capabilities"`
	UpdateInterval string   `toml:"update_interval"`
}

func ParseModuleConfig(primitive toml.Primitive) (*ModuleConfig, error) {
	var cfg ModuleConfig
	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode module config: %w", err)
	}
	return &cfg, nil
}

func ParsePluginConfig(primitive toml.Primitive) (*PluginConfig, error) {
	var cfg PluginConfig
	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode plugin config: %w", err)
	}
	return &cfg, nil
}

func (c *PluginConfig) GetUpdateInterval() (time.Duration, error) {
	if c.UpdateInterval == "" {
		return 5 * time.Minute, nil
	}
	return time.ParseDuration(c.UpdateInterval)
}

func (c *PluginConfig) GetUpdateIntervalDefault() time.Duration {
	d, err := c.GetUpdateInterval()
	if err != nil {
		return 5 * time.Minute
	}
	return d
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	var cfg Config
	md, err := toml.DecodeReader(file, &cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if cfg.Modules.Modules == nil {
		cfg.Modules.Modules = make(map[string]toml.Primitive)
	}

	for _, moduleName := range md.Keys() {
		if len(moduleName) > 1 && moduleName[0] == "modules" {
			continue
		}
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
