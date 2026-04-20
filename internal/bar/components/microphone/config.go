package microphone

import (
	"time"

	"my_bar/internal/config"
)

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          config.MicrophoneIcons
	Padding        [4]int
	Segment        config.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: time.Second,
		Icons: config.MicrophoneIcons{
			Muted:         "\uf131",
			Active:        "\uf130",
			MutedIconSrc:  "microphone-muted",
			ActiveIconSrc: "microphone-active",
		},
		Padding: [4]int{0, 10, 0, 10},
		Segment: config.DefaultSegmentConfig(180, 140, 220, 255, 255, 255),
	}
}
