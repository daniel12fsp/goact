// Package datetime provides a bar module that displays the current date/time.
package datetime

import (
	"time"

	"bar/components/shared"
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
		Padding:        [4]int{0, 5, 0, 5},
		Segment:        shared.DefaultSegmentConfigHex("#3c3c3cff", "#dcdcdcff"),
	}
}
