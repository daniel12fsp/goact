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
	Font     string `toml:"font"`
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

type BatteryConfig struct {
	Enabled        bool         `toml:"enabled"`
	UpdateInterval string       `toml:"update_interval"`
	Icons          BatteryIcons `toml:"icons"`
}

type BatteryIcons struct {
	Charging    string `toml:"charging"`
	Discharging string `toml:"discharging"`
	Full        string `toml:"full"`
	Low         string `toml:"low"`
}

type VolumeConfig struct {
	Enabled        bool        `toml:"enabled"`
	UpdateInterval string      `toml:"update_interval"`
	Icons          VolumeIcons `toml:"icons"`
}

type VolumeIcons struct {
	Muted  string `toml:"muted"`
	Low    string `toml:"low"`
	Medium string `toml:"medium"`
	High   string `toml:"high"`
}

type MicrophoneConfig struct {
	Enabled        bool            `toml:"enabled"`
	UpdateInterval string          `toml:"update_interval"`
	Icons          MicrophoneIcons `toml:"icons"`
}

type MicrophoneIcons struct {
	Muted  string `toml:"muted"`
	Active string `toml:"active"`
}

type CPUConfig struct {
	Enabled        bool   `toml:"enabled"`
	UpdateInterval string `toml:"update_interval"`
	Icon           string `toml:"icon"`
}

type RAMConfig struct {
	Enabled        bool   `toml:"enabled"`
	UpdateInterval string `toml:"update_interval"`
	Icon           string `toml:"icon"`
}

type DiskConfig struct {
	Enabled        bool   `toml:"enabled"`
	MountPoint     string `toml:"mount_point"`
	UpdateInterval string `toml:"update_interval"`
	Icon           string `toml:"icon"`
}

func DefaultBatteryIcons() BatteryIcons {
	return BatteryIcons{
		Charging:    "\uf582",
		Discharging: "\uf581",
		Full:        "\uf578",
		Low:         "\uf583",
	}
}

func DefaultVolumeIcons() VolumeIcons {
	return VolumeIcons{
		Muted:  "\ufa80",
		Low:    "\ufa7f",
		Medium: "\uf57f",
		High:   "\uf57e",
	}
}

func DefaultMicrophoneIcons() MicrophoneIcons {
	return MicrophoneIcons{
		Muted:  "\uf131",
		Active: "\uf130",
	}
}

func DefaultBatteryConfig() BatteryConfig {
	return BatteryConfig{
		Enabled:        true,
		UpdateInterval: "5s",
		Icons:          DefaultBatteryIcons(),
	}
}

func DefaultVolumeConfig() VolumeConfig {
	return VolumeConfig{
		Enabled:        true,
		UpdateInterval: "1s",
		Icons:          DefaultVolumeIcons(),
	}
}

func DefaultMicrophoneConfig() MicrophoneConfig {
	return MicrophoneConfig{
		Enabled:        true,
		UpdateInterval: "1s",
		Icons:          DefaultMicrophoneIcons(),
	}
}

func DefaultCPUConfig() CPUConfig {
	return CPUConfig{
		Enabled:        true,
		UpdateInterval: "2s",
		Icon:           "\uf4bc",
	}
}

func DefaultRAMConfig() RAMConfig {
	return RAMConfig{
		Enabled:        true,
		UpdateInterval: "2s",
		Icon:           "\uf439",
	}
}

func DefaultDiskConfig() DiskConfig {
	return DiskConfig{
		Enabled:        true,
		MountPoint:     "/",
		UpdateInterval: "30s",
		Icon:           "\uf0e4",
	}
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

func ParseBatteryConfig(primitive toml.Primitive) (*BatteryConfig, error) {
	defaults := DefaultBatteryConfig()
	var cfg BatteryConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode battery config: %w", err)
	}

	// Apply defaults for empty values
	if cfg.Icons.Charging == "" {
		cfg.Icons.Charging = defaults.Icons.Charging
	}
	if cfg.Icons.Discharging == "" {
		cfg.Icons.Discharging = defaults.Icons.Discharging
	}
	if cfg.Icons.Full == "" {
		cfg.Icons.Full = defaults.Icons.Full
	}
	if cfg.Icons.Low == "" {
		cfg.Icons.Low = defaults.Icons.Low
	}

	return &cfg, nil
}

func ParseVolumeConfig(primitive toml.Primitive) (*VolumeConfig, error) {
	defaults := DefaultVolumeConfig()
	var cfg VolumeConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode volume config: %w", err)
	}

	// Apply defaults for empty values
	if cfg.Icons.Muted == "" {
		cfg.Icons.Muted = defaults.Icons.Muted
	}
	if cfg.Icons.Low == "" {
		cfg.Icons.Low = defaults.Icons.Low
	}
	if cfg.Icons.Medium == "" {
		cfg.Icons.Medium = defaults.Icons.Medium
	}
	if cfg.Icons.High == "" {
		cfg.Icons.High = defaults.Icons.High
	}

	return &cfg, nil
}

func ParseMicrophoneConfig(primitive toml.Primitive) (*MicrophoneConfig, error) {
	defaults := DefaultMicrophoneConfig()
	var cfg MicrophoneConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode microphone config: %w", err)
	}

	// Apply defaults for empty values
	if cfg.Icons.Muted == "" {
		cfg.Icons.Muted = defaults.Icons.Muted
	}
	if cfg.Icons.Active == "" {
		cfg.Icons.Active = defaults.Icons.Active
	}

	return &cfg, nil
}

func ParseCPUConfig(primitive toml.Primitive) (*CPUConfig, error) {
	defaults := DefaultCPUConfig()
	var cfg CPUConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode cpu config: %w", err)
	}

	// Apply defaults for empty values
	if cfg.Icon == "" {
		cfg.Icon = defaults.Icon
	}

	return &cfg, nil
}

func ParseRAMConfig(primitive toml.Primitive) (*RAMConfig, error) {
	defaults := DefaultRAMConfig()
	var cfg RAMConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode ram config: %w", err)
	}

	// Apply defaults for empty values
	if cfg.Icon == "" {
		cfg.Icon = defaults.Icon
	}

	return &cfg, nil
}

func ParseDiskConfig(primitive toml.Primitive) (*DiskConfig, error) {
	defaults := DefaultDiskConfig()
	var cfg DiskConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode disk config: %w", err)
	}

	// Apply defaults for empty values
	if cfg.MountPoint == "" {
		cfg.MountPoint = defaults.MountPoint
	}
	if cfg.Icon == "" {
		cfg.Icon = defaults.Icon
	}

	return &cfg, nil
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
