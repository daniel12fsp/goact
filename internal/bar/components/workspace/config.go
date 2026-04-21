package workspace

import (
	"my_bar/internal/bar/components/shared"
)

type WorkspaceStyleConfig struct {
	Padding        [4]int
	Margin         [4]int
	BorderWidth    int
	SelectedBg     *shared.ColorConfig
	SelectedFg     *shared.ColorConfig
	SelectedBorder *shared.ColorConfig
	UrgentBg       *shared.ColorConfig
	UrgentFg       *shared.ColorConfig
	UrgentBorder   *shared.ColorConfig
	NormalFg       *shared.ColorConfig
	NormalBorder   *shared.ColorConfig
}

type componentConfig struct {
	Style   WorkspaceStyleConfig
	Segment shared.SegmentConfig
}

func defaultConfig() componentConfig {
	return componentConfig{
		Style: WorkspaceStyleConfig{
			Padding:        [4]int{4, 4, 4, 4},
			Margin:         [4]int{0, 2, 0, 2},
			BorderWidth:    1,
			SelectedBg:     &shared.ColorConfig{R: 90, G: 150, B: 255, A: 255},
			SelectedFg:     &shared.ColorConfig{R: 255, G: 255, B: 255, A: 255},
			SelectedBorder: &shared.ColorConfig{R: 120, G: 175, B: 255, A: 255},
			UrgentBg:       &shared.ColorConfig{R: 200, G: 50, B: 50, A: 255},
			UrgentFg:       &shared.ColorConfig{R: 255, G: 255, B: 255, A: 255},
			UrgentBorder:   &shared.ColorConfig{R: 255, G: 80, B: 80, A: 255},
			NormalFg:       &shared.ColorConfig{R: 180, G: 180, B: 180, A: 255},
			NormalBorder:   &shared.ColorConfig{R: 80, G: 80, B: 80, A: 255},
		},
		Segment: shared.DefaultSegmentConfig(90, 150, 255, 255, 255, 255),
	}
}
