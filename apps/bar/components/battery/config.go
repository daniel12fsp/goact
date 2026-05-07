// Package battery provides a bar module that displays battery capacity,
// charging status, and low-battery warnings.
package battery

import (
	"time"

	"bar/components/shared"
)

// Icons defines the Nerd Font icon characters and SVG image sources
// for each battery state (charging, discharging, full, low).
type Icons struct {
	Charging            string
	Discharging         string
	Full                string
	Low                 string
	ChargingImageSrc    string
	DischargingImageSrc string
	FullImageSrc        string
	LowImageSrc         string
}

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          Icons
	ImageSrcs      Icons
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: 5 * time.Second,
		Icons: Icons{
			Charging:            "\uf582",
			Discharging:         "\uf581",
			Full:                "\uf578",
			Low:                 "\uf583",
			ChargingImageSrc:    "battery-charging.svg",
			DischargingImageSrc: "battery-discharging.svg",
			FullImageSrc:        "battery-full.svg",
			LowImageSrc:         "battery-low.svg",
		},
		ImageSrcs: Icons{
			ChargingImageSrc:    "battery-charging.svg",
			DischargingImageSrc: "battery-discharging.svg",
			FullImageSrc:        "battery-full.svg",
			LowImageSrc:         "battery-low.svg",
		},
		Padding: [4]int{0, 5, 0, 5},
		Segment: shared.DefaultSegmentConfigHex("#64c864ff", "#1e1e1eff"),
	}
}
