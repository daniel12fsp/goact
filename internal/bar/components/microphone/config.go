package microphone

import (
	"time"

	"my_bar/internal/bar/components/shared"
)

type MicrophoneIcons struct {
	Muted         string
	Active        string
	MutedIconSrc  string
	ActiveIconSrc string
}

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          MicrophoneIcons
	IconSrcs       MicrophoneIcons
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: time.Second,
		Icons: MicrophoneIcons{
			Muted:         "\uf131",
			Active:        "\uf130",
			MutedIconSrc:  "microphone-muted",
			ActiveIconSrc: "microphone-active",
		},
		IconSrcs: MicrophoneIcons{
			MutedIconSrc:  "microphone-muted",
			ActiveIconSrc: "microphone-active",
		},
		Padding: [4]int{0, 10, 0, 10},
		Segment: shared.DefaultSegmentConfig(180, 140, 220, 255, 255, 255),
	}
}
