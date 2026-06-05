package app

import "toolkit/ui"

const (
	barSegmentHeight = 28
	barIconSize      = 16

	cpuSegmentWidth      = 92
	cpuValueWidth        = 42
	volumeSegmentWidth   = 104
	volumeValueWidth     = 44
	dateTimeSegmentWidth = 96
	dateTimeValueWidth   = 72
)

var (
	barStyle = ui.NewStyle(
		ui.Background(ui.RGB(9, 14, 25)),
		ui.Foreground(ui.RGB(238, 242, 255)),
		ui.Border(ui.RGB(35, 47, 73), 1),
	)

	cpuSegmentStyle = ui.NewStyle(
		ui.Gradient(ui.RGB(24, 40, 80), ui.RGB(15, 24, 48)),
		ui.Border(ui.RGB(59, 130, 246), 1),
		ui.Radius(6),
	)
	volumeSegmentStyle = ui.NewStyle(
		ui.Gradient(ui.RGB(56, 30, 86), ui.RGB(32, 20, 55)),
		ui.Border(ui.RGB(168, 85, 247), 1),
		ui.Radius(6),
	)
	dtSegmentStyle = ui.NewStyle(
		ui.Gradient(ui.RGB(36, 44, 59), ui.RGB(21, 27, 38)),
		ui.Border(ui.RGB(100, 116, 139), 1),
		ui.Radius(6),
	)

	cpuIconStyle = ui.NewStyle(
		ui.Background(ui.RGB(59, 130, 246)),
		ui.Border(ui.RGB(147, 197, 253), 1),
		ui.Radius(4),
	)
	volumeIconStyle = ui.NewStyle(
		ui.Background(ui.RGB(168, 85, 247)),
		ui.Border(ui.RGB(216, 180, 254), 1),
		ui.Radius(4),
	)

	metricTextStyle = ui.NewStyle(
		ui.Foreground(ui.RGB(248, 250, 252)),
		ui.FontSize(12),
		ui.Bold,
	)
	errTextStyle = ui.Extend(metricTextStyle,
		ui.Foreground(ui.RGB(255, 107, 107)),
	)
	mutedTextStyle = ui.Extend(metricTextStyle,
		ui.Foreground(ui.RGB(251, 113, 133)),
	)
	dtTextStyle = ui.NewStyle(
		ui.Foreground(ui.RGB(226, 232, 240)),
		ui.FontSize(12),
		ui.Bold,
	)
)
