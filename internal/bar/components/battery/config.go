package battery

import (
	"time"

	"my_bar/internal/config"
)

type componentConfig struct {
	UpdateInterval time.Duration
	Icons          config.BatteryIcons
	Padding        [4]int
	Segment        config.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		UpdateInterval: 5 * time.Second,
		Icons: config.BatteryIcons{
			Charging:           "\uf582",
			Discharging:        "\uf581",
			Full:               "\uf578",
			Low:                "\uf583",
			ChargingIconSrc:    "battery-charging",
			DischargingIconSrc: "battery-discharging",
			FullIconSrc:        "battery-full",
			LowIconSrc:         "battery-low",
		},
		Padding: [4]int{0, 10, 0, 10},
		Segment: config.DefaultSegmentConfig(100, 200, 100, 30, 30, 30),
	}
}
