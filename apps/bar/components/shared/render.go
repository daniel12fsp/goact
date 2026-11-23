package shared

import module "bar/components"

// DefaultForeground returns the segment foreground color, falling back to the
// provided default if none is configured.
func DefaultForeground(segment SegmentConfig, fallback module.Color) *module.Color {
	fg := ColorFromConfig(segment.Foreground)
	if fg != nil {
		return fg
	}
	copy := fallback
	return &copy
}

// SegmentContainerStyle builds a container Style from padding and segment config.
func SegmentContainerStyle(padding [4]int, segment SegmentConfig) module.Style {
	return module.Style{
		Padding:      padding,
		Background:   ColorFromConfig(segment.Background),
		BorderRadius: segment.BorderRadius,
		SeparatorBg:  ColorFromConfig(segment.SeparatorBackground),
	}
}

// MetricRow produces a standard metric render tree (icon + text).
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

// InteractiveMetricRow produces a metric render tree with click/tap support.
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
			Type:         module.NodeContainer,
			Style:        SegmentContainerStyle(padding, segment),
			EventPayload: payload,
			Interactive:  interactive,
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

// ErrorRow produces an error indicator render tree.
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
						Color:   MustColorPtrFromHex("#ff8a8aff"),
						Padding: [4]int{0, 5, 0, 0},
					},
				},
				{
					Type: module.NodeText,
					Text: text,
					Style: module.Style{
						Color:    MustColorPtrFromHex("#ff8a8aff"),
						FontSize: 14,
					},
				},
			},
		},
	}
}
