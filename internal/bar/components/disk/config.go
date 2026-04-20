package disk

import (
	"time"

	"my_bar/internal/config"
)

type componentConfig struct {
	MountPoint     string
	UpdateInterval time.Duration
	Icon           string
	IconSrc        string
	Padding        [4]int
	Segment        config.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		MountPoint:     "/",
		UpdateInterval: 30 * time.Second,
		Icon:           "\uf0e4",
		IconSrc:        "disk",
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        config.DefaultSegmentConfig(100, 200, 200, 30, 30, 30),
	}
}
