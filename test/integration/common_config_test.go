//go:build integration

package integration

import "my_bar/internal/config"

func integrationRuntimeConfig() *config.Config {
	return &config.Config{
		Bar: config.BarConfig{
			Display:        "x11",
			Position:       "bottom",
			Height:         30,
			Font:           "FiraCode Nerd Font",
			JustifyContent: "space-between",
			AlignItems:     "center",
			MaxUpdateHz:    30,
			TrayEnabled:    false,
			TrayWidth:      100,
			TrayPosition:   "right",
		},
		Theme: config.DefaultThemeConfig(),
		UI:    config.UIConfig{Enabled: true, Height: 30},
	}
}
