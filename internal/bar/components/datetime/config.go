package datetime

import (
	"time"

	"my_bar/internal/bar/components/shared"
)

type componentConfig struct {
	UpdateInterval time.Duration
	Format         string
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: time.Second,
		Format:         "2006-01-02 15:04:05",
		Padding:        [4]int{0, 10, 0, 10},
		Segment:        shared.DefaultSegmentConfig(60, 60, 60, 220, 220, 220),
	}
}
