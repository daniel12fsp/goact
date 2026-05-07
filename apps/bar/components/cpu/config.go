// Package cpu provides a bar module that displays CPU usage percentage.
package cpu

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
		Icon:           "\uf4bc",
		ImageSrc:       "cpu.svg",
		Padding:        [4]int{0, 5, 0, 5},
		Segment:        shared.DefaultSegmentConfigHex("#64c864ff", "#1e1e1eff"),
	}
}
