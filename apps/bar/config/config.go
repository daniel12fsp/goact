// Package config provides configuration types for the bar application.
package config

// BarConfig holds display and layout configuration for a bar instance.
type BarConfig struct {
	Display        string
	Position       string
	Height         int
	Font           string
	JustifyContent string
	AlignItems     string
	MaxUpdateHz    int
	TrayEnabled    bool
	TrayWidth      int
	TrayPosition   string
}

// UIConfig holds UI-specific configuration.
type UIConfig struct {
	Enabled bool
	Height  int
}

// Config is the top-level configuration structure.
type Config struct {
	Bar   BarConfig
	Theme interface{}
	UI    UIConfig
}

// ThemeConfig holds theming configuration.
type ThemeConfig struct{}

// DefaultThemeConfig returns the default theme configuration.
func DefaultThemeConfig() *ThemeConfig {
	return &ThemeConfig{}
}
