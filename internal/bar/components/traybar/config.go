package traybar

import (
	"time"

	"my_bar/internal/bar/components/shared"
)

type componentConfig struct {
	IconSize         int
	Spacing          int
	Padding          [4]int
	Segment          shared.SegmentConfig
	InitRetryBackoff time.Duration
	ForceTake        bool
}

func defaultConfig() componentConfig {
	return componentConfig{
		IconSize:         24,
		Spacing:          4,
		Padding:          [4]int{0, 10, 0, 10},
		Segment:          shared.DefaultSegmentConfigHex("#3c3c3cff", "#dcdcdcff"),
		InitRetryBackoff: 2 * time.Second,
		ForceTake:        false,
	}
}
