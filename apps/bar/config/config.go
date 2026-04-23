package config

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

type UIConfig struct {
	Enabled bool
	Height  int
}

type Config struct {
	Bar   BarConfig
	Theme interface{}
	UI    UIConfig
}

type ThemeConfig struct{}

func DefaultThemeConfig() *ThemeConfig {
	return &ThemeConfig{}
}
