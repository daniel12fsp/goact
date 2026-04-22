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
	NormalBg       *shared.ColorConfig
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
			Padding:        [4]int{4, 7, 4, 7},
			Margin:         [4]int{0, 2, 0, 2},
			BorderWidth:    1,
			SelectedBg:     &shared.ColorConfig{R: 16, G: 32, B: 64, A: 255},
			SelectedFg:     &shared.ColorConfig{R: 255, G: 255, B: 255, A: 255},
			SelectedBorder: &shared.ColorConfig{R: 56, G: 85, B: 128, A: 255},
			UrgentBg:       &shared.ColorConfig{R: 200, G: 50, B: 50, A: 255},
			UrgentFg:       &shared.ColorConfig{R: 255, G: 255, B: 255, A: 255},
			UrgentBorder:   &shared.ColorConfig{R: 255, G: 80, B: 80, A: 255},
			NormalBg:       &shared.ColorConfig{R: 70, G: 130, B: 180, A: 255},
			NormalFg:       &shared.ColorConfig{R: 243, G: 248, B: 255, A: 255},
			NormalBorder:   &shared.ColorConfig{R: 55, G: 101, B: 141, A: 255},
		},
		Segment: shared.DefaultSegmentConfig(16, 32, 64, 255, 255, 255),
	}
}
