package shared

import module "my_bar/internal/bar/components"

func DefaultForeground(segment SegmentConfig, fallback module.Color) *module.Color {
	fg := ColorFromConfig(segment.Foreground)
	if fg != nil {
		return fg
	}
	copy := fallback
	return &copy
}

func SegmentContainerStyle(padding [4]int, segment SegmentConfig) module.Style {
	return module.Style{
		Padding:      padding,
		Background:   ColorFromConfig(segment.Background),
		BorderRadius: segment.BorderRadius,
		SeparatorBg:  ColorFromConfig(segment.SeparatorBackground),
	}
}

func MetricRow(
	padding [4]int,
	segment SegmentConfig,
	iconSrc string,
	icon string,
	text string,
	fg *module.Color,
	iconFontSize int,
	textFontSize int,
) *module.RenderTree {
	return metricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize, false, "")
}

func InteractiveMetricRow(
	padding [4]int,
	segment SegmentConfig,
	iconSrc string,
	icon string,
	text string,
	fg *module.Color,
	iconFontSize int,
	textFontSize int,
	payload string,
) *module.RenderTree {
	return metricRow(padding, segment, iconSrc, icon, text, fg, iconFontSize, textFontSize, true, payload)
}

func metricRow(
	padding [4]int,
	segment SegmentConfig,
	iconSrc string,
	icon string,
	text string,
	fg *module.Color,
	iconFontSize int,
	textFontSize int,
	interactive bool,
	payload string,
) *module.RenderTree {
	return &module.RenderTree{
		Root: &module.Node{
			Type:  module.NodeContainer,
			Style: SegmentContainerStyle(padding, segment),
			Children: []*module.Node{
				{
					Type:     module.NodeImage,
					ImageSrc: iconSrc,
					ImageAlt: icon,
					Text:     icon,
					Style: module.Style{
						Color:    fg,
						FontSize: iconFontSize,
						Padding:  [4]int{0, 5, 0, 0},
					},
				},
				{
					Type: module.NodeText,
					Text: text,
					Style: module.Style{
						Color:    fg,
						FontSize: textFontSize,
					},
					EventPayload: payload,
					Interactive:  interactive,
				},
			},
		},
	}
}

func ErrorRow(padding [4]int, iconSrc string, icon string, text string) *module.RenderTree {
	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Style: module.Style{
				Padding: padding,
			},
			Children: []*module.Node{
				{
					Type:     module.NodeImage,
					ImageSrc: iconSrc,
					ImageAlt: icon,
					Text:     icon,
					Style: module.Style{
						Color:   &module.Color{R: 255, G: 255, B: 255, A: 255},
						Padding: [4]int{0, 5, 0, 0},
					},
				},
				{
					Type: module.NodeText,
					Text: text,
					Style: module.Style{
						Color: &module.Color{R: 255, G: 100, B: 100, A: 255},
					},
				},
			},
		},
	}
}
