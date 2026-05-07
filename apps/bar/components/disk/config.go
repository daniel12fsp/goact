// Package disk provides a bar module that displays disk usage for a mount point.
package disk

import (
	"time"

	"bar/components/shared"
)

type componentConfig struct {
	MountPoint     string
	UpdateInterval time.Duration
	Icon           string
	ImageSrc       string
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		MountPoint:     "/",
		UpdateInterval: 30 * time.Second,
		Icon:           "\uf0e4",
		ImageSrc:       "disk.svg",
		Padding:        [4]int{0, 5, 0, 5},
		Segment:        shared.DefaultSegmentConfigHex("#64c8c8ff", "#1e1e1eff"),
	}
}
