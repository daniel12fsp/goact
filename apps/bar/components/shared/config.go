package shared

import module "bar/components"

// ColorConfig holds RGBA color components (0-255).
type ColorConfig struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

// ToColor converts a ColorConfig to a module.Color.
func (c *ColorConfig) ToColor() *module.Color {
	if c == nil {
		return nil
	}
	return &module.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}

// ColorFromConfig converts a ColorConfig to a module.Color, handling nil.
func ColorFromConfig(c *ColorConfig) *module.Color {
	if c == nil {
		return nil
	}
	return &module.Color{R: c.R, G: c.G, B: c.B, A: c.A}
}

// SegmentConfig defines the visual styling for a bar segment.
type SegmentConfig struct {
	Background          *ColorConfig
	Foreground          *ColorConfig
	SeparatorBackground *ColorConfig
	BorderRadius        int
}

// DefaultSegmentConfig creates a SegmentConfig from individual RGB components.
func DefaultSegmentConfig(bgR, bgG, bgB, fgR, fgG, fgB uint8) SegmentConfig {
	return SegmentConfig{
		Background:          &ColorConfig{R: bgR, G: bgG, B: bgB, A: 255},
		Foreground:          &ColorConfig{R: fgR, G: fgG, B: fgB, A: 255},
		SeparatorBackground: &ColorConfig{R: bgR, G: bgG, B: bgB, A: 255},
		BorderRadius:        4,
	}
}

// DefaultSegmentConfigHex creates a SegmentConfig from hex color strings.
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

// ApplyDefaults fills in zero-valued fields with the given defaults.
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
