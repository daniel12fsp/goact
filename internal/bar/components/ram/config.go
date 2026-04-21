package ram

import (
	"time"

	"my_bar/internal/bar/components/shared"
)

type componentConfig struct {
	UpdateInterval time.Duration
	Icon           string
	ImageSrc        string
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: 2 * time.Second,
		Icon:           "\uf439",
		ImageSrc:        "ram.svg",
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        shared.DefaultSegmentConfig(220, 200, 100, 30, 30, 30),
	}
}
