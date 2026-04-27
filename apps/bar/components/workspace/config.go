package workspace

import (
	"bar/components/shared"
)

type WorkspaceStyleConfig struct {
	Padding        [4]int
	Margin         [4]int
	BorderWidth    int
	SelectedBg     string
	SelectedFg     string
	SelectedBorder string
	UrgentBg       string
	UrgentFg       string
	UrgentBorder   string
	NormalBg       string
	NormalFg       string
	NormalBorder   string
}

type ComponentConfig struct {
	Style     WorkspaceStyleConfig
	Segment   shared.SegmentConfig
	MonitorID string
}

func defaultConfig() ComponentConfig {
	return ComponentConfig{
		Style: WorkspaceStyleConfig{
			Padding:        [4]int{4, 7, 4, 7},
			Margin:         [4]int{0, 2, 0, 2},
			BorderWidth:    1,
			SelectedBg:     "#1f5fbfff",
			SelectedFg:     "#ffffffff",
			SelectedBorder: "#6ea8ffff",
			UrgentBg:       "#c83232ff",
			UrgentFg:       "#ffffffff",
			UrgentBorder:   "#ff5050ff",
			NormalBg:       "#102040ff",
			NormalFg:       "#f3f8ffff",
			NormalBorder:   "#37658dff",
		},
		Segment: shared.DefaultSegmentConfigHex("#102040ff", "#ffffffff"),
	}
}

func DefaultConfig() ComponentConfig {
	return defaultConfig()
}
