package ram

import (
	"time"

	"my_bar/internal/config"
)

type componentConfig struct {
	UpdateInterval time.Duration
	Icon           string
	IconSrc        string
	Padding        [4]int
	Segment        config.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: 2 * time.Second,
		Icon:           "\uf439",
		IconSrc:        "ram",
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        config.DefaultSegmentConfig(220, 200, 100, 30, 30, 30),
	}
}
