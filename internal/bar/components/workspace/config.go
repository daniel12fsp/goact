package workspace

import (
	"my_bar/internal/config"
)

type componentConfig struct {
	Style   config.WorkspaceStyleConfig
	Segment config.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		Style: config.WorkspaceStyleConfig{
			Padding:        [4]int{4, 4, 4, 4},
			Margin:         [4]int{0, 2, 0, 2},
			BorderWidth:    1,
			SelectedBg:     &config.ColorConfig{R: 90, G: 150, B: 255, A: 255},
			SelectedFg:     &config.ColorConfig{R: 255, G: 255, B: 255, A: 255},
			SelectedBorder: &config.ColorConfig{R: 120, G: 175, B: 255, A: 255},
			UrgentBg:       &config.ColorConfig{R: 200, G: 50, B: 50, A: 255},
			UrgentFg:       &config.ColorConfig{R: 255, G: 255, B: 255, A: 255},
			UrgentBorder:   &config.ColorConfig{R: 255, G: 80, B: 80, A: 255},
			NormalFg:       &config.ColorConfig{R: 180, G: 180, B: 180, A: 255},
			NormalBorder:   &config.ColorConfig{R: 80, G: 80, B: 80, A: 255},
		},
		Segment: config.DefaultSegmentConfig(90, 150, 255, 255, 255, 255),
	}
}
