package cpu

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
		Icon:           "\uf4bc",
		IconSrc:        "cpu",
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        config.DefaultSegmentConfig(100, 200, 100, 30, 30, 30),
	}
}
