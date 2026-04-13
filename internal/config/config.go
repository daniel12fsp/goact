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
	Display        string `toml:"display"`
	Position       string `toml:"position"`
	Height         int    `toml:"height"`
	Font           string `toml:"font"`
	JustifyContent string `toml:"justify_content"`
	AlignItems     string `toml:"align_items"`
	TrayEnabled    bool   `toml:"tray_enabled"`
	TrayWidth      int    `toml:"tray_width"`
	TrayPosition   string `toml:"tray_position"`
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
	Groups  map[string]GroupConfig    `toml:"groups"`
}

type GroupConfig struct {
	Modules        []string `toml:"modules"`
	Flex           int      `toml:"flex"`
	JustifyContent string   `toml:"justify_content"`
	Position       string   `toml:"position"`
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
	Padding        [4]int       `toml:"padding"`
}

type BatteryIcons struct {
	Charging           string `toml:"charging"`
	Discharging        string `toml:"discharging"`
	Full               string `toml:"full"`
	Low                string `toml:"low"`
	ChargingIconSrc    string `toml:"charging_icon_src"`
	DischargingIconSrc string `toml:"discharging_icon_src"`
	FullIconSrc        string `toml:"full_icon_src"`
	LowIconSrc         string `toml:"low_icon_src"`
}

type VolumeConfig struct {
	Enabled        bool        `toml:"enabled"`
	UpdateInterval string      `toml:"update_interval"`
	Icons          VolumeIcons `toml:"icons"`
	Padding        [4]int      `toml:"padding"`
}

type VolumeIcons struct {
	Muted         string `toml:"muted"`
	Low           string `toml:"low"`
	Medium        string `toml:"medium"`
	High          string `toml:"high"`
	MutedIconSrc  string `toml:"muted_icon_src"`
	LowIconSrc    string `toml:"low_icon_src"`
	MediumIconSrc string `toml:"medium_icon_src"`
	HighIconSrc   string `toml:"high_icon_src"`
}

type MicrophoneConfig struct {
	Enabled        bool            `toml:"enabled"`
	UpdateInterval string          `toml:"update_interval"`
	Icons          MicrophoneIcons `toml:"icons"`
	Padding        [4]int          `toml:"padding"`
}

type MicrophoneIcons struct {
	Muted         string `toml:"muted"`
	Active        string `toml:"active"`
	MutedIconSrc  string `toml:"muted_icon_src"`
	ActiveIconSrc string `toml:"active_icon_src"`
}

type CPUConfig struct {
	Enabled        bool   `toml:"enabled"`
	UpdateInterval string `toml:"update_interval"`
	Icon           string `toml:"icon"`
	IconSrc        string `toml:"icon_src"`
	Padding        [4]int `toml:"padding"`
}

type RAMConfig struct {
	Enabled        bool   `toml:"enabled"`
	UpdateInterval string `toml:"update_interval"`
	Icon           string `toml:"icon"`
	IconSrc        string `toml:"icon_src"`
	Padding        [4]int `toml:"padding"`
}

type DiskConfig struct {
	Enabled        bool   `toml:"enabled"`
	MountPoint     string `toml:"mount_point"`
	UpdateInterval string `toml:"update_interval"`
	Icon           string `toml:"icon"`
	IconSrc        string `toml:"icon_src"`
	Padding        [4]int `toml:"padding"`
}

type DateTimeConfig struct {
	Enabled bool   `toml:"enabled"`
	Format  string `toml:"format"`
	Padding [4]int `toml:"padding"`
}

type TraybarConfig struct {
	Enabled  bool   `toml:"enabled"`
	IconSize int    `toml:"icon_size"`
	Spacing  int    `toml:"spacing"`
	Padding  [4]int `toml:"padding"`
}

type SpaceConfig struct {
	Enabled    bool   `toml:"enabled"`
	Background string `toml:"background"`
}

func DefaultBatteryIcons() BatteryIcons {
	return BatteryIcons{
		Charging:           "\uf582",
		Discharging:        "\uf581",
		Full:               "\uf578",
		Low:                "\uf583",
		ChargingIconSrc:    "battery-charging",
		DischargingIconSrc: "battery-discharging",
		FullIconSrc:        "battery-full",
		LowIconSrc:         "battery-low",
	}
}

func DefaultVolumeIcons() VolumeIcons {
	return VolumeIcons{
		Muted:         "\ufa80",
		Low:           "\ufa7f",
		Medium:        "\uf57f",
		High:          "\uf57e",
		MutedIconSrc:  "volume-muted",
		LowIconSrc:    "volume-low",
		MediumIconSrc: "volume-medium",
		HighIconSrc:   "volume-high",
	}
}

func DefaultMicrophoneIcons() MicrophoneIcons {
	return MicrophoneIcons{
		Muted:         "\uf131",
		Active:        "\uf130",
		MutedIconSrc:  "microphone-muted",
		ActiveIconSrc: "microphone-active",
	}
}

func DefaultBatteryConfig() BatteryConfig {
	return BatteryConfig{
		Enabled:        true,
		UpdateInterval: "5s",
		Icons:          DefaultBatteryIcons(),
		Padding:        [4]int{0, 10, 0, 10},
	}
}

func DefaultVolumeConfig() VolumeConfig {
	return VolumeConfig{
		Enabled:        true,
		UpdateInterval: "1s",
		Icons:          DefaultVolumeIcons(),
		Padding:        [4]int{0, 10, 0, 10},
	}
}

func DefaultMicrophoneConfig() MicrophoneConfig {
	return MicrophoneConfig{
		Enabled:        true,
		UpdateInterval: "1s",
		Icons:          DefaultMicrophoneIcons(),
		Padding:        [4]int{0, 10, 0, 10},
	}
}

func DefaultCPUConfig() CPUConfig {
	return CPUConfig{
		Enabled:        true,
		UpdateInterval: "2s",
		Icon:           "\uf4bc",
		IconSrc:        "cpu",
		Padding:        [4]int{0, 10, 0, 10},
	}
}

func DefaultRAMConfig() RAMConfig {
	return RAMConfig{
		Enabled:        true,
		UpdateInterval: "2s",
		Icon:           "\uf439",
		IconSrc:        "ram",
		Padding:        [4]int{0, 10, 0, 10},
	}
}

func DefaultDiskConfig() DiskConfig {
	return DiskConfig{
		Enabled:        true,
		MountPoint:     "/",
		UpdateInterval: "30s",
		Icon:           "\uf0e4",
		IconSrc:        "disk",
		Padding:        [4]int{0, 10, 0, 10},
	}
}

func DefaultDateTimeConfig() DateTimeConfig {
	return DateTimeConfig{
		Enabled: true,
		Format:  "2006-01-02 15:04:05",
		Padding: [4]int{0, 10, 0, 10},
	}
}

func DefaultTraybarConfig() TraybarConfig {
	return TraybarConfig{
		Enabled:  true,
		IconSize: 24,
		Spacing:  4,
		Padding:  [4]int{0, 10, 0, 10},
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
	if cfg.Icons.ChargingIconSrc == "" {
		cfg.Icons.ChargingIconSrc = defaults.Icons.ChargingIconSrc
	}
	if cfg.Icons.DischargingIconSrc == "" {
		cfg.Icons.DischargingIconSrc = defaults.Icons.DischargingIconSrc
	}
	if cfg.Icons.FullIconSrc == "" {
		cfg.Icons.FullIconSrc = defaults.Icons.FullIconSrc
	}
	if cfg.Icons.LowIconSrc == "" {
		cfg.Icons.LowIconSrc = defaults.Icons.LowIconSrc
	}
	if cfg.Padding == [4]int{} {
		cfg.Padding = defaults.Padding
	}

	return &cfg, nil
}

func ParseVolumeConfig(primitive toml.Primitive) (*VolumeConfig, error) {
	defaults := DefaultVolumeConfig()
	var cfg VolumeConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode volume config: %w", err)
	}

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
	if cfg.Icons.MutedIconSrc == "" {
		cfg.Icons.MutedIconSrc = defaults.Icons.MutedIconSrc
	}
	if cfg.Icons.LowIconSrc == "" {
		cfg.Icons.LowIconSrc = defaults.Icons.LowIconSrc
	}
	if cfg.Icons.MediumIconSrc == "" {
		cfg.Icons.MediumIconSrc = defaults.Icons.MediumIconSrc
	}
	if cfg.Icons.HighIconSrc == "" {
		cfg.Icons.HighIconSrc = defaults.Icons.HighIconSrc
	}
	if cfg.Padding == [4]int{} {
		cfg.Padding = defaults.Padding
	}

	return &cfg, nil
}

func ParseMicrophoneConfig(primitive toml.Primitive) (*MicrophoneConfig, error) {
	defaults := DefaultMicrophoneConfig()
	var cfg MicrophoneConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode microphone config: %w", err)
	}

	if cfg.Icons.Muted == "" {
		cfg.Icons.Muted = defaults.Icons.Muted
	}
	if cfg.Icons.Active == "" {
		cfg.Icons.Active = defaults.Icons.Active
	}
	if cfg.Icons.MutedIconSrc == "" {
		cfg.Icons.MutedIconSrc = defaults.Icons.MutedIconSrc
	}
	if cfg.Icons.ActiveIconSrc == "" {
		cfg.Icons.ActiveIconSrc = defaults.Icons.ActiveIconSrc
	}
	if cfg.Padding == [4]int{} {
		cfg.Padding = defaults.Padding
	}

	return &cfg, nil
}

func ParseCPUConfig(primitive toml.Primitive) (*CPUConfig, error) {
	defaults := DefaultCPUConfig()
	var cfg CPUConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode cpu config: %w", err)
	}

	if cfg.Icon == "" {
		cfg.Icon = defaults.Icon
	}
	if cfg.IconSrc == "" {
		cfg.IconSrc = defaults.IconSrc
	}
	if cfg.Padding == [4]int{} {
		cfg.Padding = defaults.Padding
	}

	return &cfg, nil
}

func ParseRAMConfig(primitive toml.Primitive) (*RAMConfig, error) {
	defaults := DefaultRAMConfig()
	var cfg RAMConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode ram config: %w", err)
	}

	if cfg.Icon == "" {
		cfg.Icon = defaults.Icon
	}
	if cfg.IconSrc == "" {
		cfg.IconSrc = defaults.IconSrc
	}
	if cfg.Padding == [4]int{} {
		cfg.Padding = defaults.Padding
	}

	return &cfg, nil
}

func ParseDiskConfig(primitive toml.Primitive) (*DiskConfig, error) {
	defaults := DefaultDiskConfig()
	var cfg DiskConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode disk config: %w", err)
	}

	if cfg.MountPoint == "" {
		cfg.MountPoint = defaults.MountPoint
	}
	if cfg.Icon == "" {
		cfg.Icon = defaults.Icon
	}
	if cfg.IconSrc == "" {
		cfg.IconSrc = defaults.IconSrc
	}
	if cfg.Padding == [4]int{} {
		cfg.Padding = defaults.Padding
	}

	return &cfg, nil
}

func ParseDateTimeConfig(primitive toml.Primitive) (*DateTimeConfig, error) {
	defaults := DefaultDateTimeConfig()
	var cfg DateTimeConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode datetime config: %w", err)
	}

	if cfg.Format == "" {
		cfg.Format = defaults.Format
	}
	if cfg.Padding == [4]int{} {
		cfg.Padding = defaults.Padding
	}

	return &cfg, nil
}

func ParseTraybarConfig(primitive toml.Primitive) (*TraybarConfig, error) {
	defaults := DefaultTraybarConfig()
	var cfg TraybarConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode traybar config: %w", err)
	}

	if cfg.IconSize == 0 {
		cfg.IconSize = defaults.IconSize
	}
	if cfg.Spacing == 0 {
		cfg.Spacing = defaults.Spacing
	}
	if cfg.Padding == [4]int{} {
		cfg.Padding = defaults.Padding
	}

	return &cfg, nil
}

func ParseSpaceConfig(primitive toml.Primitive) (*SpaceConfig, error) {
	var cfg SpaceConfig
	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode space config: %w", err)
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
	if cfg.Bar.JustifyContent == "" {
		cfg.Bar.JustifyContent = "flex-start"
	}
	if cfg.Bar.AlignItems == "" {
		cfg.Bar.AlignItems = "center"
	}
	if cfg.Security.ConfigPerms == "" {
		cfg.Security.ConfigPerms = "strict"
	}
	if cfg.Security.MaxUpdateHz == 0 {
		cfg.Security.MaxUpdateHz = 30
	}
}

var validJustifyValues = []string{"flex-start", "flex-end", "center", "space-between", "space-around", "space-evenly"}

func isValidJustify(value string) bool {
	for _, v := range validJustifyValues {
		if v == value {
			return true
		}
	}
	return false
}

func ValidateConfig(cfg *Config) error {
	validDisplay := map[string]bool{
		"auto": true,
		"x11":  true,
	}
	if !validDisplay[cfg.Bar.Display] {
		return fmt.Errorf("invalid display backend: %s (valid: auto, x11)", cfg.Bar.Display)
	}

	if cfg.Bar.Position != "top" && cfg.Bar.Position != "bottom" {
		return fmt.Errorf("invalid bar position: %s", cfg.Bar.Position)
	}

	if cfg.Bar.Height < 1 || cfg.Bar.Height > 500 {
		return fmt.Errorf("invalid bar height: %d (must be 1-500)", cfg.Bar.Height)
	}

	if cfg.Bar.TrayEnabled {
		if cfg.Bar.TrayWidth < 1 || cfg.Bar.TrayWidth > 1000 {
			return fmt.Errorf("invalid tray_width: %d (must be 1-1000)", cfg.Bar.TrayWidth)
		}
		if cfg.Bar.TrayPosition != "left" && cfg.Bar.TrayPosition != "right" {
			return fmt.Errorf("invalid tray_position: %s (valid: left, right)", cfg.Bar.TrayPosition)
		}
	}

	if cfg.Bar.JustifyContent != "" && !isValidJustify(cfg.Bar.JustifyContent) {
		return fmt.Errorf("invalid justify_content: %s (valid: %v)", cfg.Bar.JustifyContent, validJustifyValues)
	}

	for groupName, groupConfig := range cfg.Modules.Groups {
		if groupConfig.JustifyContent != "" && !isValidJustify(groupConfig.JustifyContent) {
			return fmt.Errorf("invalid justify_content for group %s: %s (valid: %v)", groupName, groupConfig.JustifyContent, validJustifyValues)
		}
	}

	if cfg.Security.ConfigPerms != "strict" && cfg.Security.ConfigPerms != "loose" {
		return fmt.Errorf("invalid config_permissions: %s", cfg.Security.ConfigPerms)
	}

	if cfg.Security.MaxUpdateHz < 1 || cfg.Security.MaxUpdateHz > 1000 {
		return fmt.Errorf("invalid max_update_hz: %d (must be 1-1000)", cfg.Security.MaxUpdateHz)
	}

	return nil
}
