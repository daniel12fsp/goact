// Package volume provides a bar module that displays audio volume and mute status.
package volume

import (
	"time"

	"bar/components/shared"
)

// Icons defines the Nerd Font icon characters for each volume level.
type Icons struct {
	Muted  string
	Low    string
	Medium string
	High   string
}

// ImageSrcs defines the SVG image sources for each volume level.
type ImageSrcs struct {
	Muted  string
	Low    string
	Medium string
	High   string
}

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          Icons
	ImageSrcs      ImageSrcs
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: time.Second,
		Icons: Icons{
			Muted:  "\uf6a9",
			Low:    "\uf026",
			Medium: "\uf027",
			High:   "\uf028",
		},
		ImageSrcs: ImageSrcs{
			Muted:  "volume-muted.svg",
			Low:    "volume-low.svg",
			Medium: "volume-medium.svg",
			High:   "volume-high.svg",
		},
		Padding: [4]int{0, 5, 0, 5},
		Segment: shared.DefaultSegmentConfigHex("#262736ff", "#8aaff0ff"),
	}
}
