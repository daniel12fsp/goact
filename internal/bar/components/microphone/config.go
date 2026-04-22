package microphone

import (
	"time"

	"my_bar/internal/bar/components/shared"
)

type MicrophoneIcons struct {
	Muted          string
	Active         string
	MutedImageSrc  string
	ActiveImageSrc string
}

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          MicrophoneIcons
	ImageSrcs      MicrophoneIcons
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: time.Second,
		Icons: MicrophoneIcons{
			Muted:          "\uf131",
			Active:         "\uf130",
			MutedImageSrc:  "microphone-muted.svg",
			ActiveImageSrc: "microphone-active.svg",
		},
		ImageSrcs: MicrophoneIcons{
			MutedImageSrc:  "microphone-muted.svg",
			ActiveImageSrc: "microphone-active.svg",
		},
		Padding: [4]int{0, 5, 0, 5},
		Segment: shared.DefaultSegmentConfig(180, 140, 220, 255, 255, 255),
	}
}
