package shared

import module "my_bar/internal/bar/components"

type ColorConfig struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

func (c *ColorConfig) ToColor() *module.Color {
	if c == nil {
		return nil
	}
	return &module.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}

func ColorFromConfig(c *ColorConfig) *module.Color {
	if c == nil {
		return nil
	}
	return &module.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}

type SegmentConfig struct {
	Background          *ColorConfig
	Foreground          *ColorConfig
	SeparatorBackground *ColorConfig
	BorderRadius        int
}

func DefaultSegmentConfig(bgR, bgG, bgB, fgR, fgG, fgB uint8) SegmentConfig {
	return SegmentConfig{
		Background:          &ColorConfig{R: bgR, G: bgG, B: bgB, A: 255},
		Foreground:          &ColorConfig{R: fgR, G: fgG, B: fgB, A: 255},
		SeparatorBackground: &ColorConfig{R: bgR, G: bgG, B: bgB, A: 255},
		BorderRadius:        4,
	}
}

func DefaultSegmentConfigHex(background, foreground string) SegmentConfig {
	bg := MustColorConfigFromHex(background)
	fg := MustColorConfigFromHex(foreground)
	return SegmentConfig{
		Background:          bg,
		Foreground:          fg,
		SeparatorBackground: MustColorConfigFromHex(background),
		BorderRadius:        0,
	}
}

func (s *SegmentConfig) ApplyDefaults(defaults SegmentConfig) {
	if s.Background == nil {
		s.Background = defaults.Background
	}
	if s.Foreground == nil {
		s.Foreground = defaults.Foreground
	}
	if s.SeparatorBackground == nil {
		s.SeparatorBackground = defaults.SeparatorBackground
	}
	if s.BorderRadius == 0 && defaults.BorderRadius != 0 {
		s.BorderRadius = defaults.BorderRadius
	}
}
