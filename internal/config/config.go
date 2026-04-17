package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Bar      BarConfig      `toml:"bar"`
	Theme    ThemeConfig    `toml:"theme"`
	Security SecurityConfig `toml:"security"`
	Modules  ModulesConfig  `toml:"modules"`
	UI       UIConfig       `toml:"ui"`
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
}

type ModuleConfig struct {
	Enabled        bool           `toml:"enabled"`
	Plugin         string         `toml:"plugin"`
	Capabilities   []string       `toml:"capabilities"`
	UpdateInterval string         `toml:"update_interval"`
	Config         toml.Primitive `toml:"config"`
}

type UIConfig struct {
	Enabled bool `toml:"enabled"`
	Height  int  `toml:"height"`
}

type PluginConfig struct {
	Enabled        bool     `toml:"enabled"`
	Plugin         string   `toml:"plugin"`
	Capabilities   []string `toml:"capabilities"`
	UpdateInterval string   `toml:"update_interval"`
}

type BatteryConfig struct {
	Enabled        bool          `toml:"enabled"`
	UpdateInterval string        `toml:"update_interval"`
	Icons          BatteryIcons  `toml:"icons"`
	Padding        [4]int        `toml:"padding"`
	Segment        SegmentConfig `toml:"segment"`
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
	Enabled        bool          `toml:"enabled"`
	UpdateInterval string        `toml:"update_interval"`
	Icons          VolumeIcons   `toml:"icons"`
	Padding        [4]int        `toml:"padding"`
	Segment        SegmentConfig `toml:"segment"`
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
	Segment        SegmentConfig   `toml:"segment"`
}

type MicrophoneIcons struct {
	Muted         string `toml:"muted"`
	Active        string `toml:"active"`
	MutedIconSrc  string `toml:"muted_icon_src"`
	ActiveIconSrc string `toml:"active_icon_src"`
}

type CPUConfig struct {
	Enabled        bool          `toml:"enabled"`
	UpdateInterval string        `toml:"update_interval"`
	Icon           string        `toml:"icon"`
	IconSrc        string        `toml:"icon_src"`
	Padding        [4]int        `toml:"padding"`
	Segment        SegmentConfig `toml:"segment"`
}

type RAMConfig struct {
	Enabled        bool          `toml:"enabled"`
	UpdateInterval string        `toml:"update_interval"`
	Icon           string        `toml:"icon"`
	IconSrc        string        `toml:"icon_src"`
	Padding        [4]int        `toml:"padding"`
	Segment        SegmentConfig `toml:"segment"`
}

type DiskConfig struct {
	Enabled        bool          `toml:"enabled"`
	MountPoint     string        `toml:"mount_point"`
	UpdateInterval string        `toml:"update_interval"`
	Icon           string        `toml:"icon"`
	IconSrc        string        `toml:"icon_src"`
	Padding        [4]int        `toml:"padding"`
	Segment        SegmentConfig `toml:"segment"`
}

type DateTimeConfig struct {
	Enabled bool          `toml:"enabled"`
	Format  string        `toml:"format"`
	Padding [4]int        `toml:"padding"`
	Segment SegmentConfig `toml:"segment"`
}

type TraybarConfig struct {
	Enabled  bool          `toml:"enabled"`
	IconSize int           `toml:"icon_size"`
	Spacing  int           `toml:"spacing"`
	Padding  [4]int        `toml:"padding"`
	Segment  SegmentConfig `toml:"segment"`
}

type SpaceConfig struct {
	Enabled    bool   `toml:"enabled"`
	Background string `toml:"background"`
}

type ColorConfig struct {
	R uint8 `toml:"r"`
	G uint8 `toml:"g"`
	B uint8 `toml:"b"`
	A uint8 `toml:"a"`
}

func (c *ColorConfig) UnmarshalTOML(value interface{}) error {
	hex, ok := value.(string)
	if !ok {
		return fmt.Errorf("color must be hex string (#RRGGBB or #RRGGBBAA)")
	}

	parsed, err := parseHexColorConfig(hex)
	if err != nil {
		return err
	}

	*c = parsed
	return nil
}

func parseHexColorConfig(hex string) (ColorConfig, error) {
	hex = strings.TrimSpace(hex)
	if len(hex) == 0 || hex[0] != '#' {
		return ColorConfig{}, fmt.Errorf("invalid color %q: must start with #", hex)
	}

	hex = hex[1:]
	if len(hex) != 6 && len(hex) != 8 {
		return ColorConfig{}, fmt.Errorf("invalid color %q: expected 6 or 8 hex digits", "#"+hex)
	}

	r, err := strconv.ParseUint(hex[0:2], 16, 8)
	if err != nil {
		return ColorConfig{}, fmt.Errorf("invalid color %q: %w", "#"+hex, err)
	}
	g, err := strconv.ParseUint(hex[2:4], 16, 8)
	if err != nil {
		return ColorConfig{}, fmt.Errorf("invalid color %q: %w", "#"+hex, err)
	}
	b, err := strconv.ParseUint(hex[4:6], 16, 8)
	if err != nil {
		return ColorConfig{}, fmt.Errorf("invalid color %q: %w", "#"+hex, err)
	}

	a := uint8(255)
	if len(hex) == 8 {
		aVal, err := strconv.ParseUint(hex[6:8], 16, 8)
		if err != nil {
			return ColorConfig{}, fmt.Errorf("invalid color %q: %w", "#"+hex, err)
		}
		a = uint8(aVal)
	}

	return ColorConfig{R: uint8(r), G: uint8(g), B: uint8(b), A: a}, nil
}

func (c ColorConfig) IsZero() bool {
	return c.R == 0 && c.G == 0 && c.B == 0 && c.A == 0
}

type ThemeConfig struct {
	Background     *ColorConfig `toml:"background"`
	Foreground     *ColorConfig `toml:"foreground"`
	ErrorColor     *ColorConfig `toml:"error_color"`
	ModuleGap      int          `toml:"module_gap"`
	GroupSpacing   int          `toml:"group_spacing"`
	IconFontSize   int          `toml:"icon_font_size"`
	TextFontSize   int          `toml:"text_font_size"`
	IconSpacing    int          `toml:"icon_spacing"`
	SeparatorWidth int          `toml:"separator_width"`
	BorderRadius   int          `toml:"border_radius"`
}

type SegmentConfig struct {
	Background          *ColorConfig `toml:"background"`
	Foreground          *ColorConfig `toml:"foreground"`
	SeparatorBackground *ColorConfig `toml:"separator_background"`
	BorderRadius        int          `toml:"border_radius"`
}

type WorkspaceStyleConfig struct {
	Padding        [4]int       `toml:"padding"`
	Margin         [4]int       `toml:"margin"`
	BorderWidth    int          `toml:"border_width"`
	SelectedBg     *ColorConfig `toml:"selected_bg"`
	SelectedFg     *ColorConfig `toml:"selected_fg"`
	SelectedBorder *ColorConfig `toml:"selected_border"`
	UrgentBg       *ColorConfig `toml:"urgent_bg"`
	UrgentFg       *ColorConfig `toml:"urgent_fg"`
	UrgentBorder   *ColorConfig `toml:"urgent_border"`
	NormalFg       *ColorConfig `toml:"normal_fg"`
	NormalBorder   *ColorConfig `toml:"normal_border"`
}

type WorkspaceConfig struct {
	Enabled bool                 `toml:"enabled"`
	Backend string               `toml:"backend"`
	Flex    int                  `toml:"flex"`
	Style   WorkspaceStyleConfig `toml:"style"`
	Segment SegmentConfig        `toml:"segment"`
}

func DefaultThemeConfig() ThemeConfig {
	return ThemeConfig{
		Background:     &ColorConfig{R: 30, G: 30, B: 30, A: 255},
		Foreground:     &ColorConfig{R: 200, G: 200, B: 200, A: 255},
		ErrorColor:     &ColorConfig{R: 255, G: 100, B: 100, A: 255},
		ModuleGap:      0,
		GroupSpacing:   20,
		IconFontSize:   14,
		TextFontSize:   12,
		IconSpacing:    5,
		SeparatorWidth: 0,
		BorderRadius:   0,
	}
}

func DefaultSegmentConfig(bgR, bgG, bgB, fgR, fgG, fgB uint8) SegmentConfig {
	return SegmentConfig{
		Background:          &ColorConfig{R: bgR, G: bgG, B: bgB, A: 255},
		Foreground:          &ColorConfig{R: fgR, G: fgG, B: fgB, A: 255},
		SeparatorBackground: &ColorConfig{R: bgR, G: bgG, B: bgB, A: 255},
		BorderRadius:        4,
	}
}

func (s *SegmentConfig) ApplyDefaults(defaults SegmentConfig) {
	if s.Background == nil {
		s.Background = defaults.Background
	}
	if s.Foreground == nil {
		s.Foreground = defaults.Foreground
	}
	if s.SeparatorBackground == nil {
		s.SeparatorBackground = defaults.SeparatorBackground
	}
	if s.BorderRadius == 0 && defaults.BorderRadius != 0 {
		s.BorderRadius = defaults.BorderRadius
	}
}

func DefaultWorkspaceConfig() WorkspaceConfig {
	return WorkspaceConfig{
		Enabled: true,
		Backend: "auto",
		Flex:    0,
		Style: WorkspaceStyleConfig{
			Padding:        [4]int{4, 4, 4, 4},
			Margin:         [4]int{0, 2, 0, 2},
			BorderWidth:    1,
			SelectedBg:     &ColorConfig{R: 90, G: 150, B: 255, A: 255},
			SelectedFg:     &ColorConfig{R: 255, G: 255, B: 255, A: 255},
			SelectedBorder: &ColorConfig{R: 120, G: 175, B: 255, A: 255},
			UrgentBg:       &ColorConfig{R: 200, G: 50, B: 50, A: 255},
			UrgentFg:       &ColorConfig{R: 255, G: 255, B: 255, A: 255},
			UrgentBorder:   &ColorConfig{R: 255, G: 80, B: 80, A: 255},
			NormalFg:       &ColorConfig{R: 180, G: 180, B: 180, A: 255},
			NormalBorder:   &ColorConfig{R: 80, G: 80, B: 80, A: 255},
		},
		Segment: DefaultSegmentConfig(90, 150, 255, 255, 255, 255),
	}
}

func ParseWorkspaceConfig(primitive toml.Primitive) (*WorkspaceConfig, error) {
	defaults := DefaultWorkspaceConfig()
	var cfg WorkspaceConfig

	if err := toml.PrimitiveDecode(primitive, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode workspace config: %w", err)
	}

	if cfg.Backend == "" {
		cfg.Backend = defaults.Backend
	}
	if cfg.Style.Padding == [4]int{} {
		cfg.Style.Padding = defaults.Style.Padding
	}
	if cfg.Style.Margin == [4]int{} {
		cfg.Style.Margin = defaults.Style.Margin
	}
	if cfg.Style.BorderWidth == 0 {
		cfg.Style.BorderWidth = defaults.Style.BorderWidth
	}
	if cfg.Style.SelectedBg == nil {
		cfg.Style.SelectedBg = defaults.Style.SelectedBg
	}
	if cfg.Style.SelectedFg == nil {
		cfg.Style.SelectedFg = defaults.Style.SelectedFg
	}
	if cfg.Style.SelectedBorder == nil {
		cfg.Style.SelectedBorder = defaults.Style.SelectedBorder
	}
	if cfg.Style.UrgentBg == nil {
		cfg.Style.UrgentBg = defaults.Style.UrgentBg
	}
	if cfg.Style.UrgentFg == nil {
		cfg.Style.UrgentFg = defaults.Style.UrgentFg
	}
	if cfg.Style.UrgentBorder == nil {
		cfg.Style.UrgentBorder = defaults.Style.UrgentBorder
	}
	if cfg.Style.NormalFg == nil {
		cfg.Style.NormalFg = defaults.Style.NormalFg
	}
	if cfg.Style.NormalBorder == nil {
		cfg.Style.NormalBorder = defaults.Style.NormalBorder
	}
	cfg.Segment.ApplyDefaults(defaults.Segment)

	return &cfg, nil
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
		Muted:         "\uf6a9",
		Low:           "\uf026",
		Medium:        "\uf027",
		High:          "\uf028",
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
		Segment:        DefaultSegmentConfig(100, 200, 100, 30, 30, 30),
	}
}

func DefaultVolumeConfig() VolumeConfig {
	return VolumeConfig{
		Enabled:        true,
		UpdateInterval: "1s",
		Icons:          DefaultVolumeIcons(),
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        DefaultSegmentConfig(100, 149, 237, 255, 255, 255),
	}
}

func DefaultMicrophoneConfig() MicrophoneConfig {
	return MicrophoneConfig{
		Enabled:        true,
		UpdateInterval: "1s",
		Icons:          DefaultMicrophoneIcons(),
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        DefaultSegmentConfig(180, 140, 220, 255, 255, 255),
	}
}

func DefaultCPUConfig() CPUConfig {
	return CPUConfig{
		Enabled:        true,
		UpdateInterval: "2s",
		Icon:           "\uf4bc",
		IconSrc:        "cpu",
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        DefaultSegmentConfig(100, 200, 100, 30, 30, 30),
	}
}

func DefaultRAMConfig() RAMConfig {
	return RAMConfig{
		Enabled:        true,
		UpdateInterval: "2s",
		Icon:           "\uf439",
		IconSrc:        "ram",
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        DefaultSegmentConfig(220, 200, 100, 30, 30, 30),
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
		Segment:        DefaultSegmentConfig(100, 200, 200, 30, 30, 30),
	}
}

func DefaultDateTimeConfig() DateTimeConfig {
	return DateTimeConfig{
		Enabled: true,
		Format:  "2006-01-02 15:04:05",
		Padding: [4]int{0, 10, 0, 10},
		Segment: DefaultSegmentConfig(60, 60, 60, 220, 220, 220),
	}
}

func DefaultTraybarConfig() TraybarConfig {
	return TraybarConfig{
		Enabled:  true,
		IconSize: 24,
		Spacing:  4,
		Padding:  [4]int{0, 10, 0, 10},
		Segment:  DefaultSegmentConfig(60, 60, 60, 220, 220, 220),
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
	cfg.Segment.ApplyDefaults(defaults.Segment)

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
	cfg.Segment.ApplyDefaults(defaults.Segment)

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
	cfg.Segment.ApplyDefaults(defaults.Segment)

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
	cfg.Segment.ApplyDefaults(defaults.Segment)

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
	cfg.Segment.ApplyDefaults(defaults.Segment)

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
	cfg.Segment.ApplyDefaults(defaults.Segment)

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
	cfg.Segment.ApplyDefaults(defaults.Segment)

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
	cfg.Segment.ApplyDefaults(defaults.Segment)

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
	themeDefaults := DefaultThemeConfig()
	if cfg.Theme.Background == nil {
		cfg.Theme.Background = themeDefaults.Background
	}
	if cfg.Theme.Foreground == nil {
		cfg.Theme.Foreground = themeDefaults.Foreground
	}
	if cfg.Theme.ErrorColor == nil {
		cfg.Theme.ErrorColor = themeDefaults.ErrorColor
	}
	if cfg.Theme.ModuleGap == 0 {
		cfg.Theme.ModuleGap = themeDefaults.ModuleGap
	}
	if cfg.Theme.GroupSpacing == 0 {
		cfg.Theme.GroupSpacing = themeDefaults.GroupSpacing
	}
	if cfg.Theme.IconFontSize == 0 {
		cfg.Theme.IconFontSize = themeDefaults.IconFontSize
	}
	if cfg.Theme.TextFontSize == 0 {
		cfg.Theme.TextFontSize = themeDefaults.TextFontSize
	}
	if cfg.Theme.IconSpacing == 0 {
		cfg.Theme.IconSpacing = themeDefaults.IconSpacing
	}
	if cfg.Theme.SeparatorWidth == 0 {
		cfg.Theme.SeparatorWidth = themeDefaults.SeparatorWidth
	}
	if cfg.Theme.BorderRadius == 0 {
		cfg.Theme.BorderRadius = themeDefaults.BorderRadius
	}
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
	if !cfg.UI.Enabled {
		cfg.UI.Enabled = true
	}
	if cfg.UI.Height == 0 {
		cfg.UI.Height = 30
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

	validPosition := map[string]bool{
		"top":    true,
		"bottom": true,
		"left":   true,
		"right":  true,
	}
	if !validPosition[cfg.Bar.Position] {
		return fmt.Errorf("invalid bar position: %s (valid: top, bottom, left, right)", cfg.Bar.Position)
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

	if cfg.Security.ConfigPerms != "strict" && cfg.Security.ConfigPerms != "loose" {
		return fmt.Errorf("invalid config_permissions: %s", cfg.Security.ConfigPerms)
	}

	if cfg.Security.MaxUpdateHz < 1 || cfg.Security.MaxUpdateHz > 1000 {
		return fmt.Errorf("invalid max_update_hz: %d (must be 1-1000)", cfg.Security.MaxUpdateHz)
	}

	return nil
}
