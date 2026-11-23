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
		Format:         "Mon, Jan 02  15:04",
		Padding:        [4]int{0, 5, 0, 5},
		Segment:        shared.DefaultSegmentConfigHex("#262736ff", "#d5cee5ff"),
	}
}
