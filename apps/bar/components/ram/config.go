// Package ram provides a bar module that displays RAM usage percentage.
package ram

import (
	"time"

	"bar/components/shared"
)

type componentConfig struct {
	UpdateInterval time.Duration
	Icon           string
	ImageSrc       string
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: 2 * time.Second,
		Icon:           "\uf439",
		ImageSrc:       "ram.svg",
		Padding:        [4]int{0, 5, 0, 5},
		Segment:        shared.DefaultSegmentConfigHex("#262736ff", "#dfc38aff"),
	}
}
