package app

import "toolkit/ui"

const (
	barSegmentHeight = 28
	barIconSize      = 16
	segmentGap       = 6 // uniform gap between metric pills
	moduleInnerGap   = 8 // icon/text breathing room inside each pill
	segmentRadius    = 7 // corner radius for subtle capsules
	barSidePadding   = 6 // padding at bar edges

	// Segment widths per spec component order.
	cpuSegmentWidth         = 80
	ramSegmentWidth         = 138
	diskSegmentWidth        = 138
	batterySegmentWidth     = 96
	volumeSegmentWidth      = 80
	micSegmentWidth         = 80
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
	// Catppuccin Mocha-inspired palette.
	textPrimary = ui.RGBA(205, 214, 244, 255) // #cdd6f4 text
	textMuted   = ui.RGBA(166, 173, 200, 255) // #a6adc8 subtext0
	textDim     = ui.RGBA(108, 112, 134, 255) // #6c7086 overlay0

	dangerRed    = ui.RGBA(243, 139, 168, 255) // #f38ba8 red
	dangerDimRed = ui.RGBA(243, 139, 168, 128) // #f38ba880
	dangerDark   = ui.RGBA(243, 139, 168, 220) // #f38ba8dc
	warningAmber = ui.RGBA(249, 226, 175, 255) // #f9e2af yellow
	whiteDim     = ui.RGBA(205, 214, 244, 128) // #cdd6f480

	// Bar chrome.
	barBackground = ui.RGBA(17, 17, 27, 255) // #11111b crust
	barBorder     = ui.RGBA(49, 50, 68, 255) // #313244 surface0
	segmentBkg    = ui.RGBA(49, 50, 68, 128) // #31324480 subtle tint
	segmentBorder = ui.RGBA(69, 71, 90, 128) // #45475a80 surface1

	// Accent colors are reserved for icons/status signals.
	// Keep the previous icon hues while text stays neutral for contrast.
	cpuAccent     = ui.RGBA(134, 239, 172, 255) // #86efac green-300
	ramAccent     = ui.RGBA(253, 230, 138, 255) // #fde68a amber-200
	diskAccent    = ui.RGBA(103, 232, 249, 255) // #67e8f9 cyan-300
	batteryAccent = ui.RGBA(147, 197, 253, 255) // #93c5fd blue-300
	volumeAccent  = ui.RGBA(191, 219, 254, 255) // #bfdbfe blue-200
	micAccent     = ui.RGBA(196, 181, 253, 255) // #c4b5fd purple-300
	dtTextColor   = textMuted
)

var (
	barStyle = ui.NewStyle(
		ui.Background(barBackground),
		ui.Foreground(textPrimary),
		ui.Border(barBorder, 1),
		ui.Shadow(0, -1, 6, ui.RGBA(0, 0, 0, 96)),
	)

	segmentBaseStyle = ui.NewStyle(
		ui.Background(segmentBkg),
		ui.Border(segmentBorder, 1),
		ui.Radius(segmentRadius),
	)

	// ── Shared element styles ──

	errTextStyle = ui.NewStyle(
		ui.Foreground(dangerRed),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
		ui.Bold,
	)
	unavailableTextStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
		ui.Bold,
	)
	mutedTextStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
		ui.Bold,
	)
	metricTextStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
		ui.Bold,
	)
	dimmedTextStyle = ui.NewStyle(
		ui.Foreground(textMuted),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
		ui.Bold,
	)
	opaqueRedTextStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
		ui.Bold,
	)

	// ── CPU ──

	cpuSegmentStyle = segmentBaseStyle

	cpuIconStyle = ui.NewStyle(
		ui.Foreground(cpuAccent),
	)

	cpuTextStyle = metricTextStyle

	// ── RAM ──

	ramSegmentStyle = segmentBaseStyle

	ramIconStyle = ui.NewStyle(
		ui.Foreground(ramAccent),
	)

	ramTextStyle = metricTextStyle

	// ── Disk ──

	diskSegmentStyle = segmentBaseStyle

	diskIconStyle = ui.NewStyle(
		ui.Foreground(diskAccent),
	)

	diskTextStyle = metricTextStyle

	// ── Battery ──

	batterySegmentStyle = segmentBaseStyle

	batteryIconStyle = ui.NewStyle(
		ui.Foreground(batteryAccent),
	)

	batteryTextStyle = metricTextStyle

	// ── Volume ──

	volumeSegmentStyle = segmentBaseStyle

	volumeIconStyle = ui.NewStyle(
		ui.Foreground(volumeAccent),
	)

	volumeTextStyle = metricTextStyle

	// ── Microphone ──

	micSegmentStyle = segmentBaseStyle

	micIconStyle = ui.NewStyle(
		ui.Foreground(micAccent),
	)

	micTextStyle = metricTextStyle

	// ── DateTime ──

	dtSegmentStyle = segmentBaseStyle

	dtTextStyle = ui.NewStyle(
		ui.Foreground(dtTextColor),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
		ui.Bold,
	)

	// ── Workspace ──

	workspaceSegmentStyle = ui.NewStyle(
		ui.Background(barBackground),
		ui.Radius(0),
	)

	workspaceButtonFocused = ui.NewStyle(
		ui.Background(ui.RGBA(49, 50, 68, 180)),
		ui.Foreground(textPrimary),
		ui.Border(cpuAccent, 1),
		ui.Radius(segmentRadius),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
	)
	workspaceButtonActive = ui.NewStyle(
		ui.Background(ui.RGBA(49, 50, 68, 110)),
		ui.Foreground(textMuted),
		ui.Radius(segmentRadius),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
	)
	workspaceButtonInactive = ui.NewStyle(
		ui.Background(ui.RGBA(17, 17, 27, 0)),
		ui.Foreground(textDim),
		ui.Radius(segmentRadius),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
	)
	workspaceButtonUrgent = ui.NewStyle(
		ui.Background(ui.RGBA(243, 139, 168, 55)),
		ui.Foreground(textPrimary),
		ui.Radius(segmentRadius),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
	)

	workspaceNotDetectedStyle = ui.NewStyle(
		ui.Foreground(dangerRed),
		ui.FontName("Iosevka Term"),
		ui.FontSize(12),
		ui.Bold,
	)

	// ── Traybar ──

	traybarSegmentStyle = ui.Extend(segmentBaseStyle,
		ui.Background(barBackground),
	) // match bar background
)
