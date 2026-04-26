//go:build integration

package integration

import "bar"

func integrationRuntimeConfig() *bar.BarConfig {
	return &bar.BarConfig{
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
	}
}
