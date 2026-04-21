package disk

import (
	"time"

	"my_bar/internal/bar/components/shared"
)

type componentConfig struct {
	MountPoint     string
	UpdateInterval time.Duration
	Icon           string
	IconSrc        string
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		MountPoint:     "/",
		UpdateInterval: 30 * time.Second,
		Icon:           "\uf0e4",
		IconSrc:        "disk",
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        shared.DefaultSegmentConfig(100, 200, 200, 30, 30, 30),
	}
}
