// Package microphone provides a bar module that displays microphone level and mute status.
package microphone

import (
	"time"

	"bar/components/shared"
)

// Icons defines the icon characters and image sources for microphone
// states.
type Icons struct {
	Muted          string
	Active         string
	MutedImageSrc  string
	ActiveImageSrc string
}

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          Icons
	ImageSrcs      Icons
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: time.Second,
		Icons: Icons{
			Muted:          "\uf131",
			Active:         "\uf130",
			MutedImageSrc:  "microphone-muted.svg",
			ActiveImageSrc: "microphone-active.svg",
		},
		ImageSrcs: Icons{
			MutedImageSrc:  "microphone-muted.svg",
			ActiveImageSrc: "microphone-active.svg",
		},
		Padding: [4]int{0, 5, 0, 5},
		Segment: shared.DefaultSegmentConfigHex("#b48cdcff", "#ffffffff"),
	}
}
