package battery

import (
	"time"

	"my_bar/internal/bar/components/shared"
)

type BatteryIcons struct {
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
	Icons          BatteryIcons
	ImageSrcs      BatteryIcons
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: 5 * time.Second,
		Icons: BatteryIcons{
			Charging:            "\uf582",
			Discharging:         "\uf581",
			Full:                "\uf578",
			Low:                 "\uf583",
			ChargingImageSrc:    "battery-charging.svg",
			DischargingImageSrc: "battery-discharging.svg",
			FullImageSrc:        "battery-full.svg",
			LowImageSrc:         "battery-low.svg",
		},
		ImageSrcs: BatteryIcons{
			ChargingImageSrc:    "battery-charging.svg",
			DischargingImageSrc: "battery-discharging.svg",
			FullImageSrc:        "battery-full.svg",
			LowImageSrc:         "battery-low.svg",
		},
		Padding: [4]int{0, 5, 0, 5},
		Segment: shared.DefaultSegmentConfigHex("#64c864ff", "#1e1e1eff"),
	}
}
