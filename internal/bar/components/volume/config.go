package volume

import (
	"time"

	"my_bar/internal/config"
)

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          config.VolumeIcons
	Padding        [4]int
	Segment        config.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: time.Second,
		Icons: config.VolumeIcons{
			Muted:         "\uf6a9",
			Low:           "\uf026",
			Medium:        "\uf027",
			High:          "\uf028",
			MutedIconSrc:  "volume-muted",
			LowIconSrc:    "volume-low",
			MediumIconSrc: "volume-medium",
			HighIconSrc:   "volume-high",
		},
		Padding: [4]int{0, 10, 0, 10},
		Segment: config.DefaultSegmentConfig(100, 149, 237, 255, 255, 255),
	}
}
