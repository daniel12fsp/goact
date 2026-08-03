package app

import "toolkit/ui"

// ── Color palette ──

var (
	bgDark   = ui.RGBA(5, 10, 18, 255)
	bgPanel  = ui.RGBA(15, 23, 42, 245)
	bgHover  = ui.RGBA(18, 34, 58, 248)
	bgSelect = ui.RGBA(8, 70, 91, 248)

	textPrimary   = ui.RGB(238, 250, 252)
	textSecondary = ui.RGBA(129, 168, 202, 230)
	textMuted     = ui.RGBA(88, 113, 148, 218)

	accent     = ui.RGB(34, 211, 238)
	accentDim  = ui.RGBA(34, 211, 238, 70)
	accentGlow = ui.RGBA(34, 211, 238, 220)
	accentAmb  = ui.RGBA(34, 211, 238, 52)

	urgentCritical = ui.RGB(255, 91, 103)
)

// ── Styles ──

var (
	headerBar = ui.NewStyle(
		ui.Background(bgDark),
		ui.PaddingTRBL(11, 40, 8, 14),
	)

	headerDot = ui.NewStyle(
		ui.Background(accent),
		ui.Radius(6),
		ui.Shadow(0, 0, 14, accentGlow),
	)

	headerTitle = ui.NewStyle(
		ui.Foreground(accent),
		ui.FontName("sans"),
		ui.FontSize(20),
	)

	headerDivider = ui.NewStyle(
		ui.Background(ui.RGBA(37, 55, 83, 180)),
	)

	headerUnreadPill = ui.NewStyle(
		ui.Background(ui.RGBA(20, 33, 58, 235)),
		ui.Foreground(ui.RGBA(129, 168, 202, 230)),
		ui.Border(ui.RGBA(78, 112, 178, 120), 1),
		ui.Radius(14),
		ui.PaddingTRBL(0, 12, 0, 12),
		ui.FontName("sans"),
		ui.FontSize(12),
	)

	headerActionButton = ui.NewStyle(
		ui.Background(ui.RGBA(20, 33, 58, 235)),
		ui.Foreground(ui.RGBA(147, 197, 253, 235)),
		ui.Border(ui.RGBA(78, 112, 178, 120), 1),
		ui.Radius(8),
		ui.PaddingTRBL(0, 12, 0, 12),
		ui.FontName("sans"),
		ui.FontSize(12),
	)

	headerActionButtonHover = ui.NewStyle(
		ui.Background(ui.RGBA(30, 48, 82, 245)),
		ui.Foreground(accent),
		ui.Border(accentDim, 1),
		ui.Radius(8),
		ui.PaddingTRBL(0, 12, 0, 12),
		ui.FontName("sans"),
		ui.FontSize(12),
	)

	listContainer = ui.NewStyle(
		ui.Background(bgDark),
		ui.PaddingTRBL(16, 35, 10, 20),
	)

	rowIdle = ui.NewStyle(
		ui.Background(bgPanel),
		ui.Foreground(textPrimary),
		ui.Border(ui.RGBA(35, 62, 108, 155), 1),
		ui.Radius(11),
		ui.PaddingTRBL(16, 16, 14, 16),
	)

	rowSelected = ui.NewStyle(
		ui.Background(bgSelect),
		ui.Foreground(textPrimary),
		ui.Border(accentGlow, 1),
		ui.Radius(11),
		ui.PaddingTRBL(16, 16, 14, 0),
		ui.Shadow(0, 0, 22, accentAmb),
	)

	rowHover = ui.NewStyle(
		ui.Background(bgHover),
		ui.Foreground(textPrimary),
		ui.Border(accentDim, 1),
		ui.Radius(11),
		ui.PaddingTRBL(16, 16, 14, 16),
		ui.Shadow(0, 0, 16, accentAmb),
	)

	rowAccentSelected = ui.NewStyle(
		ui.Background(accent),
		ui.Radius(2),
		ui.Shadow(0, 0, 10, accentGlow),
	)

	summaryStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("sans"),
		ui.FontSize(14),
	)

	bodyStyle = ui.NewStyle(
		ui.Foreground(textMuted),
		ui.FontName("sans"),
		ui.FontSize(12),
	)

	tsStyle = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("sans"),
		ui.FontSize(11),
	)

	appPillStyle = ui.NewStyle(
		ui.Background(ui.RGBA(30, 66, 91, 130)),
		ui.Foreground(ui.RGBA(103, 232, 249, 230)),
		ui.Radius(5),
		ui.PaddingTRBL(3, 7, 3, 7),
		ui.FontName("sans"),
		ui.FontSize(11),
	)

	emptyStyle = ui.NewStyle(
		ui.Foreground(textMuted),
		ui.FontName("sans"),
		ui.FontSize(14),
	)

	daemonDownStyle = ui.NewStyle(
		ui.Foreground(urgentCritical),
		ui.FontName("sans"),
		ui.FontSize(14),
	)

	statusDot = ui.NewStyle(
		ui.Background(accent),
		ui.Radius(5),
		ui.Shadow(0, 0, 12, accentGlow),
	)
)
