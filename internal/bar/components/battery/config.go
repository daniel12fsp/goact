package battery

import (
	"time"

	"my_bar/internal/bar/components/shared"
)

type BatteryIcons struct {
	Charging           string
	Discharging        string
	Full               string
	Low                string
	ChargingIconSrc    string
	DischargingIconSrc string
	FullIconSrc        string
	LowIconSrc         string
}

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          BatteryIcons
	IconSrcs       BatteryIcons
	Padding        [4]int
	Segment        shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: 5 * time.Second,
		Icons: BatteryIcons{
			Charging:           "\uf582",
			Discharging:        "\uf581",
			Full:               "\uf578",
			Low:                "\uf583",
			ChargingIconSrc:    "battery-charging",
			DischargingIconSrc: "battery-discharging",
			FullIconSrc:        "battery-full",
			LowIconSrc:         "battery-low",
		},
		IconSrcs: BatteryIcons{
			ChargingIconSrc:    "battery-charging",
			DischargingIconSrc: "battery-discharging",
			FullIconSrc:        "battery-full",
			LowIconSrc:         "battery-low",
		},
		Padding: [4]int{0, 10, 0, 10},
		Segment: shared.DefaultSegmentConfig(100, 200, 100, 30, 30, 30),
	}
}
