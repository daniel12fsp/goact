package volume

import (
	"time"

	"my_bar/internal/bar/components/shared"
)

type VolumeIcons struct {
	Muted         string
	Low           string
	Medium        string
	High          string
	MutedIconSrc  string
	LowIconSrc    string
	MediumIconSrc string
	HighIconSrc   string
}

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          VolumeIcons
	IconSrcs       VolumeIcons
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: time.Second,
		Icons: VolumeIcons{
			Muted:         "\uf6a9",
			Low:           "\uf026",
			Medium:        "\uf027",
			High:          "\uf028",
			MutedIconSrc:  "volume-muted",
			LowIconSrc:    "volume-low",
			MediumIconSrc: "volume-medium",
			HighIconSrc:   "volume-high",
		},
		IconSrcs: VolumeIcons{
			MutedIconSrc:  "volume-muted",
			LowIconSrc:    "volume-low",
			MediumIconSrc: "volume-medium",
			HighIconSrc:   "volume-high",
		},
		Padding: [4]int{0, 10, 0, 10},
		Segment: shared.DefaultSegmentConfig(100, 149, 237, 255, 255, 255),
	}
}
