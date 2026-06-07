package app

import "toolkit/ui"

const (
	barSegmentHeight = 28
	barIconSize      = 16

	// Segment widths per spec component order.
	cpuSegmentWidth         = 72
	ramSegmentWidth         = 138
	diskSegmentWidth        = 138
	batterySegmentWidth     = 96
	volumeSegmentWidth      = 72
	micSegmentWidth         = 72
	dateTimeSegmentWidth    = 136
	workspaceButtonMinWidth = 36

	// Value text widths inside segments.
	cpuValueWidth      = 38
	ramValueWidth      = 94
	diskValueWidth     = 94
	batteryValueWidth  = 42
	volumeValueWidth   = 38
	micValueWidth      = 38
	dateTimeValueWidth = 112
)

// ── Shared colors ──

var (
	dangerRed    = ui.RGBA(255, 100, 100, 255) // #ff6464ff
	dangerDimRed = ui.RGBA(255, 100, 100, 128) // #ff646480
	dangerDark   = ui.RGBA(122, 17, 17, 255)   // #7a1111ff
	warningAmber = ui.RGBA(95, 58, 0, 255)     // #5f3a00ff
	white        = ui.RGBA(255, 255, 255, 255) // #ffffffff
	whiteDim     = ui.RGBA(255, 255, 255, 128) // #ffffff80
	nearBlack    = ui.RGBA(30, 30, 30, 255)    // #1e1e1eff
	lightGray    = ui.RGBA(220, 220, 220, 255) // #dcdcdcff

	// Segment backgrounds.
	cpuBkg     = ui.RGBA(100, 200, 100, 255) // #64c864ff green
	ramBkg     = ui.RGBA(220, 200, 100, 255) // #dcc864ff gold
	diskBkg    = ui.RGBA(100, 200, 200, 255) // #64c8c8ff teal
	batteryBkg = ui.RGBA(100, 200, 100, 255) // #64c864ff green
	volumeBkg  = ui.RGBA(100, 149, 237, 255) // #6495edff blue
	micBkg     = ui.RGBA(180, 140, 220, 255) // #b48cdcff purple
	dtBkg      = ui.RGBA(60, 60, 60, 255)    // #3c3c3cff dark gray
)

var (
	barStyle = ui.NewStyle(
		ui.Background(ui.RGB(9, 14, 25)),
		ui.Foreground(ui.RGB(238, 242, 255)),
		ui.Border(ui.RGB(35, 47, 73), 1),
	)

	// ── Shared element styles ──

	errTextStyle = ui.NewStyle(
		ui.Foreground(dangerRed),
		ui.FontSize(12),
		ui.Bold,
	)
	unavailableTextStyle = ui.NewStyle(
		ui.Foreground(white),
		ui.FontSize(12),
		ui.Bold,
	)
	mutedTextStyle = ui.NewStyle(
		ui.Foreground(dangerRed),
		ui.FontSize(12),
		ui.Bold,
	)
	metricTextStyle = ui.NewStyle(
		ui.FontSize(12),
		ui.Bold,
	)
	dimmedTextStyle = ui.NewStyle(
		ui.Foreground(dangerDimRed),
		ui.FontSize(12),
		ui.Bold,
	)
	opaqueRedTextStyle = ui.NewStyle(
		ui.Foreground(dangerRed),
		ui.FontSize(12),
		ui.Bold,
	)

	// ── CPU ──

	cpuSegmentStyle = ui.NewStyle(
		ui.Gradient(cpuBkg, cpuBkg),
		ui.Radius(0),
	)

	cpuIconStyle = ui.NewStyle(
		ui.Foreground(nearBlack),
		ui.Radius(0),
	)

	cpuTextStyle = ui.Extend(metricTextStyle, ui.Foreground(nearBlack))

	// ── RAM ──

	ramSegmentStyle = ui.NewStyle(
		ui.Gradient(ramBkg, ramBkg),
		ui.Radius(0),
	)

	ramIconStyle = ui.NewStyle(
		ui.Foreground(nearBlack),
		ui.Radius(0),
	)

	ramTextStyle = ui.Extend(metricTextStyle, ui.Foreground(nearBlack))

	// ── Disk ──

	diskSegmentStyle = ui.NewStyle(
		ui.Gradient(diskBkg, diskBkg),
		ui.Radius(0),
	)

	diskIconStyle = ui.NewStyle(
		ui.Foreground(nearBlack),
		ui.Radius(0),
	)

	diskTextStyle = ui.Extend(metricTextStyle, ui.Foreground(nearBlack))

	// ── Battery ──

	batterySegmentStyle = ui.NewStyle(
		ui.Gradient(batteryBkg, batteryBkg),
		ui.Radius(0),
	)

	// ── Volume ──

	volumeSegmentStyle = ui.NewStyle(
		ui.Gradient(volumeBkg, volumeBkg),
		ui.Radius(0),
	)

	volumeIconStyle = ui.NewStyle(
		ui.Foreground(white),
		ui.Radius(0),
	)

	volumeTextStyle = ui.Extend(metricTextStyle, ui.Foreground(white))

	// ── Microphone ──

	micSegmentStyle = ui.NewStyle(
		ui.Gradient(micBkg, micBkg),
		ui.Radius(0),
	)

	micIconStyle = ui.NewStyle(
		ui.Foreground(white),
		ui.Radius(0),
	)

	micTextStyle = ui.Extend(metricTextStyle, ui.Foreground(white))

	// ── DateTime ──

	dtSegmentStyle = ui.NewStyle(
		ui.Gradient(dtBkg, dtBkg),
		ui.Radius(0),
	)

	dtTextStyle = ui.NewStyle(
		ui.Foreground(lightGray),
		ui.FontSize(12),
		ui.Bold,
	)

	// ── Workspace ──

	workspaceSegmentStyle = ui.NewStyle(
		ui.Background(ui.RGBA(33, 37, 41, 255)), // #212529ff
		ui.Radius(0),
	)

	workspaceButtonFocused = ui.NewStyle(
		ui.Background(ui.RGBA(0, 123, 255, 255)),   // #007BFFFF
		ui.Foreground(ui.RGBA(255, 255, 255, 255)), // #FFFFFFFF
		ui.Border(ui.RGBA(51, 149, 255, 255), 1),   // #3395FFFF
		ui.FontSize(12),
	)
	workspaceButtonActive = ui.NewStyle(
		ui.Background(ui.RGBA(52, 58, 64, 255)),    // #343A40FF
		ui.Foreground(ui.RGBA(173, 181, 189, 255)), // #ADB5BDFF
		ui.Border(ui.RGBA(73, 80, 87, 255), 1),     // #495057FF
		ui.FontSize(12),
	)
	workspaceButtonInactive = ui.NewStyle(
		ui.Background(ui.RGBA(33, 37, 41, 255)), // #212529FF
		ui.Foreground(ui.RGBA(73, 80, 87, 255)), // #495057FF
		ui.Border(ui.RGBA(52, 58, 64, 255), 1),  // #343A40FF
		ui.FontSize(12),
	)
	workspaceButtonUrgent = ui.NewStyle(
		ui.Background(ui.RGBA(255, 71, 87, 255)),   // #FF4757FF
		ui.Foreground(ui.RGBA(255, 255, 255, 255)), // #FFFFFFFF
		ui.Border(ui.RGBA(255, 107, 120, 255), 1),  // #FF6B78FF
		ui.FontSize(12),
	)

	workspaceNotDetectedStyle = ui.NewStyle(
		ui.Foreground(dangerRed),
		ui.FontSize(12),
		ui.Bold,
	)
)
