package app

import (
	"toolkit/styles"
	"toolkit/ui"
)

// ── Color palette ──

var (
	// Base: blue-black chrome matched to the reference popup.
	bgPanel     = ui.RGB(15, 43, 70)
	bgChrome    = ui.RGB(18, 55, 88)
	bgList      = ui.RGB(8, 18, 27)
	bgField     = ui.RGB(8, 14, 22)
	bgHover     = ui.RGBA(25, 72, 102, 120)
	panelBorder = ui.RGBA(138, 160, 172, 230)
	innerBorder = ui.RGBA(0, 0, 0, 255)
	cyanBorder  = ui.RGBA(44, 129, 180, 150)

	// Text hierarchy.
	textPrimary   = ui.RGB(238, 238, 224)
	textSecondary = ui.RGB(142, 162, 174)
	inputCyan     = ui.RGB(111, 146, 168)

	// Accent.
	accent       = ui.RGB(79, 214, 210)
	greenNeon    = ui.RGB(0, 230, 118)
	greenGlow    = ui.RGBA(0, 230, 118, 215)
	dividerColor = ui.RGBA(80, 126, 152, 160)
	badgeBg      = ui.RGBA(13, 76, 115, 120)
	badgeBorder  = ui.RGBA(89, 156, 193, 170)
)

// ── Styles ──

var (
	panelChrome = ui.NewStyle(
		ui.Background(bgPanel),
		ui.Border(panelBorder, 1),
		ui.Radius(10),
	)

	inputBar = ui.NewStyle(
		ui.Background(bgChrome),
		ui.PaddingTRBL(7, 14, 8, 14),
	)

	inputDim = ui.NewStyle(
		ui.Background(bgChrome),
		ui.PaddingTRBL(7, 14, 8, 14),
	)

	inputIdle = ui.NewStyle(
		ui.Background(bgField),
		ui.Foreground(inputCyan),
		ui.Border(innerBorder, 2),
		ui.Radius(8),
		ui.PaddingTRBL(9, 12, 9, 12),
		ui.Shadow(0, 1, 8, ui.RGBA(0, 0, 0, 170)),
		ui.FontName("mono"),
		ui.FontSize(16),
	)

	inputFocus = ui.NewStyle(
		ui.Background(bgField),
		ui.Foreground(inputCyan),
		ui.Border(cyanBorder, 2),
		ui.Radius(8),
		ui.PaddingTRBL(9, 12, 9, 12),
		ui.Shadow(0, 0, 16, ui.RGBA(47, 127, 184, 105)),
		ui.FontName("mono"),
		ui.FontSize(16),
	)

	listContainer = ui.NewStyle(
		ui.Background(bgList),
		ui.Border(innerBorder, 1),
		ui.Radius(5),
		ui.PaddingTRBL(12, 24, 12, 24),
	)

	shortParamNameCell = ui.NewStyle(
		ui.Background(bgField),
		ui.Foreground(textPrimary),
		ui.Border(cyanBorder, 1),
		ui.Radius(6),
		ui.PaddingTRBL(7, 10, 7, 10),
		ui.FontName("mono"),
		ui.FontSize(12),
	)

	rowIdle = ui.NewStyle(
		ui.Background(bgList),
		ui.Foreground(textPrimary),
		ui.Radius(6),
		ui.PaddingTRBL(4, 10, 4, 10),
		ui.FontName("mono"),
		ui.FontSize(16),
	)

	rowNavSelected = ui.NewStyle(
		ui.Background(ui.RGBA(0, 96, 60, 220)),
		ui.LinearGradient(styles.GradientRight,
			ui.RGBA(0, 74, 50, 220),
			ui.RGBA(0, 230, 118, 225),
			ui.RGBA(0, 92, 62, 220),
		),
		ui.Foreground(textPrimary),
		ui.Border(greenNeon, 1),
		ui.Radius(7),
		ui.PaddingTRBL(4, 10, 4, 10),
		ui.Shadow(0, 0, 26, greenGlow),
		ui.FontName("mono"),
		ui.FontSize(16),
	)

	rowHover = ui.NewStyle(
		ui.Background(bgHover),
		ui.Foreground(textPrimary),
		ui.Radius(6),
		ui.PaddingTRBL(4, 10, 4, 10),
	)

	rowTitleText = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("mono"),
		ui.FontSize(16),
	)

	rowBadge = ui.NewStyle(
		ui.Background(badgeBg),
		ui.Foreground(inputCyan),
		ui.Border(badgeBorder, 1),
		ui.Radius(6),
		ui.PaddingTRBL(2, 6, 2, 6),
		ui.FontName("mono"),
		ui.FontSize(9),
	)
)

// ── Shared chrome: header breadcrumb + key-hint footer ──

var (
	headerBar = ui.NewStyle(
		ui.Background(bgChrome),
		ui.PaddingTRBL(4, 14, 3, 14),
	)

	footerBar = ui.NewStyle(
		ui.Background(bgChrome),
		ui.PaddingTRBL(3, 14, 3, 14),
	)

	headerLabel = ui.NewStyle(
		ui.Foreground(inputCyan),
		ui.FontName("mono"),
		ui.FontSize(11),
	)

	footerKeyLabel = ui.NewStyle(
		ui.Foreground(inputCyan),
		ui.FontName("mono"),
		ui.FontSize(10),
	)

	footerActionLabel = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("mono"),
		ui.FontSize(10),
	)

	footerDividerLabel = ui.NewStyle(
		ui.Foreground(ui.RGBA(105, 145, 167, 190)),
		ui.FontName("mono"),
		ui.FontSize(10),
	)

	dividerStyle = ui.NewStyle(
		ui.Background(dividerColor),
	)

	emptyState = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("mono"),
		ui.FontSize(13),
	)
)
