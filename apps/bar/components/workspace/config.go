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
			Padding:        [4]int{2, 8, 2, 8},
			Margin:         [4]int{0, 2, 0, 2},
			BorderWidth:    1,
			FocusedBg:      "#303e62ff",
			FocusedFg:      "#e1e9ffff",
			FocusedBorder:  "#648bd5ff",
			ActiveBg:       "#22222fff",
			ActiveFg:       "#9b9bb2ff",
			ActiveBorder:   "#22222fff",
			InactiveBg:     "#22222fff",
			InactiveFg:     "#b8c4d4ff",
			InactiveBorder: "#22222fff",
			UrgentBg:       "#ff8a8aff",
			UrgentFg:       "#141820ff",
			UrgentBorder:   "#FF6B78FF",
		},
		Segment: shared.DefaultSegmentConfigHex("#22222fff", "#d5cee5ff"),
	}
}

// DefaultConfig returns the default workspace component configuration.
func DefaultConfig() ComponentConfig {
	return defaultConfig()
}
