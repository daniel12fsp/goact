package workspace

import (
	"bar/components/shared"
)

// StyleConfig defines visual styling for workspace buttons.
type StyleConfig struct {
	Padding        [4]int
	Margin         [4]int
	BorderWidth    int
	FocusedBg      string
	FocusedFg      string
	FocusedBorder  string
	ActiveBg       string
	ActiveFg       string
	ActiveBorder   string
	InactiveBg     string
	InactiveFg     string
	InactiveBorder string
	UrgentBg       string
	UrgentFg       string
	UrgentBorder   string
}

// ComponentConfig holds configuration for the workspace module.
type ComponentConfig struct {
	Style       StyleConfig
	Segment     shared.SegmentConfig
	MonitorID   string
	MonitorName string
}

func defaultConfig() ComponentConfig {
	return ComponentConfig{
		Style: StyleConfig{
			Padding:        [4]int{4, 7, 4, 7},
			Margin:         [4]int{0, 2, 0, 2},
			BorderWidth:    1,
			FocusedBg:      "#007BFFFF",
			FocusedFg:      "#FFFFFFFF",
			FocusedBorder:  "#3395FFFF",
			ActiveBg:       "#343A40FF",
			ActiveFg:       "#ADB5BDFF",
			ActiveBorder:   "#495057FF",
			InactiveBg:     "#212529FF",
			InactiveFg:     "#495057FF",
			InactiveBorder: "#343A40FF",
			UrgentBg:       "#FF4757FF",
			UrgentFg:       "#FFFFFFFF",
			UrgentBorder:   "#FF6B78FF",
		},
		Segment: shared.DefaultSegmentConfigHex("#212529FF", "#FFFFFFFF"),
	}
}

// DefaultConfig returns the default workspace component configuration.
func DefaultConfig() ComponentConfig {
	return defaultConfig()
}
