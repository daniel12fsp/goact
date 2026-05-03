package workspace

import (
	"bar/components/shared"
)

type WorkspaceStyleConfig struct {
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

type ComponentConfig struct {
	Style       WorkspaceStyleConfig
	Segment     shared.SegmentConfig
	MonitorID   string
	MonitorName string
}

func defaultConfig() ComponentConfig {
	return ComponentConfig{
		Style: WorkspaceStyleConfig{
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

func DefaultConfig() ComponentConfig {
	return defaultConfig()
}
