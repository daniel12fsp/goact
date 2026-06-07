package app

import "toolkit/ui"

const (
	barSegmentHeight = 28
	barIconSize      = 16
	segmentGap       = 0 // gap between metric segments
	segmentRadius    = 4 // corner radius for segments
	barSidePadding   = 6 // padding at bar edges

	// Segment widths per spec component order.
	cpuSegmentWidth         = 72
	ramSegmentWidth         = 138
	diskSegmentWidth        = 138
	batterySegmentWidth     = 96
	volumeSegmentWidth      = 72
	micSegmentWidth         = 72
	dateTimeSegmentWidth    = 174
	workspaceButtonMinWidth = 36

	// Value text widths inside segments.
	cpuValueWidth      = 38
	ramValueWidth      = 94
	diskValueWidth     = 94
	batteryValueWidth  = 42
	volumeValueWidth   = 38
	micValueWidth      = 38
	dateTimeValueWidth = 150
)

// ── Shared colors ──

var (
	dangerRed    = ui.RGBA(248, 113, 113, 255) // #f87171 red-400
	dangerDimRed = ui.RGBA(248, 113, 113, 128) // #f8717180
	dangerDark   = ui.RGBA(185, 28, 28, 255)   // #b91c1c red-700
	warningAmber = ui.RGBA(251, 191, 36, 255)  // #fbbf24 amber-400
	white        = ui.RGBA(255, 255, 255, 255) // #ffffffff
	whiteDim     = ui.RGBA(255, 255, 255, 128) // #ffffff80

	// Bar chrome.
	barBackground = ui.RGBA(15, 23, 42, 255) // #0f172a slate-900
	barBorder     = ui.RGBA(30, 41, 59, 255) // #1e293b slate-800

	// Segment backgrounds (darker, richer tones — each distinct).
	cpuBkg     = ui.RGBA(22, 101, 52, 255)  // #166534 green-800
	ramBkg     = ui.RGBA(161, 98, 7, 255)   // #a16207 amber-700
	diskBkg    = ui.RGBA(21, 94, 117, 255)  // #155e75 cyan-800
	batteryBkg = ui.RGBA(30, 64, 175, 255)  // #1e40af blue-800
	volumeBkg  = ui.RGBA(30, 58, 138, 255)  // #1e3a8a blue-900
	micBkg     = ui.RGBA(107, 33, 168, 255) // #6b21a8 purple-800
	dtBkg      = ui.RGBA(55, 65, 81, 255)   // #374151 gray-700

	// Segment text colors (light, for legibility on dark backgrounds).
	cpuTextColor     = ui.RGBA(134, 239, 172, 255) // #86efac green-300
	ramTextColor     = ui.RGBA(253, 230, 138, 255) // #fde68a amber-200
	diskTextColor    = ui.RGBA(103, 232, 249, 255) // #67e8f9 cyan-300
	batteryTextColor = ui.RGBA(147, 197, 253, 255) // #93c5fd blue-300
	volumeTextColor  = ui.RGBA(191, 219, 254, 255) // #bfdbfe blue-200
	micTextColor     = ui.RGBA(196, 181, 253, 255) // #c4b5fd purple-300
	dtTextColor      = ui.RGBA(209, 213, 219, 255) // #d1d5db gray-300
)

var (
	barStyle = ui.NewStyle(
		ui.Background(barBackground),
		ui.Foreground(ui.RGB(238, 242, 255)),
		ui.Border(barBorder, 1),
		ui.Shadow(0, -1, 6, ui.RGBA(0, 0, 0, 96)),
	)

	segmentBaseStyle = ui.NewStyle(
		ui.Radius(segmentRadius),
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

	cpuSegmentStyle = ui.Extend(segmentBaseStyle,
		ui.Background(cpuBkg),
	)

	cpuIconStyle = ui.NewStyle(
		ui.Foreground(cpuTextColor),
	)

	cpuTextStyle = ui.Extend(metricTextStyle, ui.Foreground(cpuTextColor))

	// ── RAM ──

	ramSegmentStyle = ui.Extend(segmentBaseStyle,
		ui.Background(ramBkg),
	)

	ramIconStyle = ui.NewStyle(
		ui.Foreground(ramTextColor),
	)

	ramTextStyle = ui.Extend(metricTextStyle, ui.Foreground(ramTextColor))

	// ── Disk ──

	diskSegmentStyle = ui.Extend(segmentBaseStyle,
		ui.Background(diskBkg),
	)

	diskIconStyle = ui.NewStyle(
		ui.Foreground(diskTextColor),
	)

	diskTextStyle = ui.Extend(metricTextStyle, ui.Foreground(diskTextColor))

	// ── Battery ──

	batterySegmentStyle = ui.Extend(segmentBaseStyle,
		ui.Background(batteryBkg),
	)

	// ── Volume ──

	volumeSegmentStyle = ui.Extend(segmentBaseStyle,
		ui.Background(volumeBkg),
	)

	volumeIconStyle = ui.NewStyle(
		ui.Foreground(volumeTextColor),
	)

	volumeTextStyle = ui.Extend(metricTextStyle, ui.Foreground(volumeTextColor))

	// ── Microphone ──

	micSegmentStyle = ui.Extend(segmentBaseStyle,
		ui.Background(micBkg),
	)

	micIconStyle = ui.NewStyle(
		ui.Foreground(micTextColor),
	)

	micTextStyle = ui.Extend(metricTextStyle, ui.Foreground(micTextColor))

	// ── DateTime ──

	dtSegmentStyle = ui.Extend(segmentBaseStyle,
		ui.Background(dtBkg),
	)

	dtTextStyle = ui.NewStyle(
		ui.Foreground(dtTextColor),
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

	// ── Traybar ──

	traybarSegmentStyle = ui.Extend(segmentBaseStyle,
		ui.Background(barBackground),
	) // match bar background
)
