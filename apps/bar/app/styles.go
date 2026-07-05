package app

import (
	"toolkit/styles"
	"toolkit/ui"
)

const (
	barSegmentHeight        = 28
	barIconSize             = 16
	segmentGap              = 6    // uniform gap between metric pills
	moduleInnerGap          = 8    // icon/text breathing room inside each pill
	segmentRadius           = 9999 // full Material-style capsules
	workspaceButtonMinWidth = 36
)

// ── Shared colors ──

var (
	// Material Design 3-inspired slate palette.
	textPrimary = ui.RGBA(225, 231, 235, 255) // #e1e7eb
	textMuted   = ui.RGBA(184, 196, 202, 255) // low-contrast inactive text

	dangerRed    = ui.RGBA(255, 180, 171, 255) // Material error tone
	dangerDimRed = ui.RGBA(255, 180, 171, 128)
	dangerDark   = ui.RGBA(255, 180, 171, 220)
	warningAmber = ui.RGBA(244, 204, 96, 255) // #f4cc60
	whiteDim     = ui.RGBA(225, 231, 235, 128)

	// Bar chrome.
	barBackground       = ui.RGBA(26, 35, 39, 255) // #1a2327
	barGradientStart    = ui.RGBA(19, 26, 30, 255) // #131a1e
	barGradientEnd      = ui.RGBA(33, 44, 49, 255) // #212c31
	barBorder           = ui.RGBA(0, 0, 0, 0)
	segmentBkg          = ui.RGBA(36, 48, 54, 242) // #243036
	segmentBkgTop       = ui.RGBA(43, 58, 65, 242)
	segmentBorder       = ui.RGBA(88, 241, 229, 42) // #58f1e5, faint
	activeFocusedFill   = ui.RGBA(45, 74, 96, 255)  // #2d4a60
	activeFocusedTop    = ui.RGBA(56, 91, 117, 255)
	activeFocusedBorder = ui.RGBA(88, 241, 229, 255) // #58f1e5

	// Accent colors are reserved for icons/status signals.
	cpuAccent          = ui.RGBA(244, 204, 96, 255) // #f4cc60 hardware
	ramAccent          = ui.RGBA(244, 204, 96, 255) // #f4cc60 memory
	diskAccent         = ui.RGBA(58, 134, 255, 255) // #3a86ff
	batteryAccent      = ui.RGBA(42, 195, 162, 255) // #2ac3a2
	notificationAccent = ui.RGBA(88, 241, 229, 255) // #58f1e5
	volumeAccent       = ui.RGBA(88, 241, 229, 255) // #58f1e5
	micAccent          = ui.RGBA(42, 195, 162, 255) // #2ac3a2
	dtTextColor        = textPrimary
)

var (
	barStyle = ui.NewStyle(
		ui.Background(barBackground),
		ui.LinearGradient(styles.GradientRight, barGradientStart, barBackground, barGradientEnd),
		ui.Foreground(textPrimary),
		ui.Border(barBorder, 1),
		ui.Shadow(0, 4, 20, ui.RGBA(0, 0, 0, 102)),
	)

	segmentBaseStyle = ui.NewStyle(
		ui.Background(segmentBkg),
		ui.LinearGradient(styles.GradientDown, segmentBkgTop, segmentBkg),
		ui.Border(segmentBorder, 1),
		ui.Radius(segmentRadius),
		ui.PaddingTRBL(0, 10, 0, 10),
	)

	// ── Shared element styles ──

	errTextStyle = ui.NewStyle(
		ui.Foreground(dangerRed),
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
		ui.PaddingTRBL(0, 3, 0, 3),
	)
	unavailableTextStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
		ui.PaddingTRBL(0, 3, 0, 3),
	)
	mutedTextStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
		ui.PaddingTRBL(0, 3, 0, 3),
	)
	metricTextStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
		ui.PaddingTRBL(0, 3, 0, 3),
	)
	dimmedTextStyle = ui.NewStyle(
		ui.Foreground(textMuted),
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
		ui.PaddingTRBL(0, 3, 0, 3),
	)
	opaqueRedTextStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("Inter"),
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

	// ── Notifications ──

	notificationSegmentStyle = segmentBaseStyle

	notificationIconStyle = ui.NewStyle(
		ui.Foreground(notificationAccent),
	)

	notificationTextStyle = metricTextStyle

	criticalNotificationTextStyle = ui.NewStyle(
		ui.Foreground(dangerRed),
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
		ui.PaddingTRBL(0, 3, 0, 3),
	)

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
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
		ui.PaddingTRBL(0, 3, 0, 3),
	)

	// ── Calendar (datetime) ──

	calDotSize      = 8.0
	calDotPulseSize = 10.0
	calBlinkPeriod  = 30 // animation ticks per blink half-cycle (~500ms at 16ms)

	calDotGreen  = ui.RGBA(94, 234, 212, 255)
	calDotYellow = ui.RGBA(244, 204, 96, 255)
	calDotRed    = ui.RGBA(255, 180, 171, 255)
	calDotGray   = ui.RGBA(150, 166, 185, 255)

	calMarqueeStyle = ui.NewStyle(
		ui.Foreground(calDotYellow),
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
		ui.PaddingTRBL(0, 3, 0, 3),
	)

	// ── Datepicker popup shell + footer (calendar sync) ──

	datepickerPopupShellStyle = ui.NewStyle(
		ui.Background(ui.RGBA(21, 17, 61, 250)),
		ui.LinearGradient(styles.GradientDown, ui.RGBA(21, 32, 58, 250), ui.RGBA(25, 19, 77, 250)),
		ui.Radius(18),
		ui.Padding(24),
		ui.Shadow(0, 18, 54, ui.RGBA(0, 0, 0, 210)),
	)
	datepickerCalendarPanelStyle = ui.NewStyle(
		ui.Background(ui.RGBA(31, 44, 64, 235)),
		ui.Border(ui.RGBA(73, 106, 105, 120), 1),
		ui.Radius(12),
		ui.Padding(20),
	)
	datepickerFooterWidth     = 330.0
	datepickerFooterTextStyle = ui.NewStyle(ui.Foreground(ui.RGB(105, 128, 156)), ui.FontName("Inter"), ui.FontSize(12))
	datepickerSyncButtonStyle = ui.NewStyle(
		ui.Background(ui.RGBA(56, 76, 100, 170)),
		ui.Foreground(ui.RGB(84, 202, 255)),
		ui.Radius(999),
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
		ui.PaddingTRBL(0, 10, 0, 10),
	)

	// ── Datepicker popup event detail panel ──

	datepickerDetailPanelWidth = 280.0
	datepickerDetailPanelStyle = ui.NewStyle(
		ui.Background(ui.RGBA(21, 17, 61, 255)),
	)
	datepickerHeroStyle = ui.NewStyle(
		ui.Background(ui.RGBA(75, 179, 234, 255)),
		ui.LinearGradient(styles.GradientRight, ui.RGBA(75, 179, 234, 255), ui.RGBA(128, 139, 245, 255)),
		ui.Radius(9),
		ui.Padding(20),
	)
	datepickerHeroWeekdayStyle = ui.NewStyle(
		ui.Foreground(ui.RGBA(255, 255, 255, 220)),
		ui.FontSize(13),
	)
	datepickerHeroDateStyle = ui.NewStyle(
		ui.Foreground(ui.RGB(255, 255, 255)),
		ui.FontSize(29),
		ui.Bold,
	)
	datepickerDetailEventCardStyle = ui.NewStyle(
		ui.Background(ui.RGBA(33, 47, 68, 235)),
		ui.Border(ui.RGBA(92, 119, 147, 70), 1),
		ui.Radius(7),
		ui.Padding(10),
	)
	datepickerDetailTimeStyle = ui.NewStyle(
		ui.Foreground(ui.RGB(47, 213, 245)),
		ui.FontSize(13),
		ui.Bold,
	)
	datepickerDetailNameStyle = ui.NewStyle(
		ui.Foreground(ui.RGB(255, 255, 255)),
		ui.FontSize(16),
		ui.Bold,
		ui.TextWrap(styles.TextWrapWrap),
	)
	datepickerDetailLocationStyle = ui.NewStyle(
		ui.Foreground(ui.RGB(165, 184, 207)),
		ui.FontSize(12),
		ui.TextWrap(styles.TextWrapWrap),
	)
	datepickerDetailSeparatorStyle = ui.NewStyle(
		ui.Background(ui.RGBA(92, 119, 147, 55)),
	)
	datepickerDetailDescStyle = ui.NewStyle(
		ui.Foreground(ui.RGB(128, 151, 181)),
		ui.FontSize(12),
		ui.TextWrap(styles.TextWrapWrap),
	)
	datepickerDetailLinkStyle = ui.NewStyle(
		ui.Background(ui.RGBA(0, 0, 0, 0)),
		ui.Foreground(ui.RGB(84, 202, 255)),
		ui.FontSize(12),
		ui.TextWrap(styles.TextWrapWrap),
	)
	datepickerDetailLinkHoverStyle = ui.Extend(datepickerDetailLinkStyle,
		ui.Foreground(ui.RGB(144, 205, 244)),
	)
	datepickerDetailNoEventsStyle = ui.NewStyle(
		ui.Foreground(ui.RGB(150, 166, 185)),
		ui.FontSize(14),
	)

	// ── Workspace ──

	workspaceSegmentStyle = ui.NewStyle(
		ui.Background(ui.RGBA(0, 0, 0, 0)),
		ui.Radius(0),
	)

	workspaceButtonFocused = ui.NewStyle(
		ui.Background(activeFocusedFill),
		ui.LinearGradient(styles.GradientDown, activeFocusedTop, activeFocusedFill),
		ui.Foreground(textPrimary),
		ui.Border(activeFocusedBorder, 1),
		ui.Radius(segmentRadius),
		ui.FontName("Inter"),
		ui.FontSize(12),
	)
	workspaceButtonActive = ui.NewStyle(
		ui.Background(segmentBkg),
		ui.LinearGradient(styles.GradientDown, segmentBkgTop, segmentBkg),
		ui.Foreground(textMuted),
		ui.Border(segmentBorder, 1),
		ui.Radius(segmentRadius),
		ui.FontName("Inter"),
		ui.FontSize(12),
	)
	workspaceButtonInactive = ui.NewStyle(
		ui.Background(segmentBkg),
		ui.LinearGradient(styles.GradientDown, segmentBkgTop, segmentBkg),
		ui.Foreground(textMuted),
		ui.Border(segmentBorder, 1),
		ui.Radius(segmentRadius),
		ui.FontName("Inter"),
		ui.FontSize(12),
	)
	workspaceButtonUrgent = ui.NewStyle(
		ui.Background(ui.RGBA(92, 45, 54, 255)),
		ui.Foreground(textPrimary),
		ui.Border(dangerRed, 1),
		ui.Radius(segmentRadius),
		ui.FontName("Inter"),
		ui.FontSize(12),
	)

	workspaceNotDetectedStyle = ui.NewStyle(
		ui.Foreground(dangerRed),
		ui.FontName("Inter"),
		ui.FontSize(12),
		ui.Bold,
	)

	// ── Traybar ──

	traybarSegmentStyle = segmentBaseStyle
)
