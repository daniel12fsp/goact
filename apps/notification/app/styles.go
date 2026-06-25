package app

import "toolkit/ui"

// ── Color palette ──

var (
	bgDark   = ui.RGBA(3, 8, 18, 255)
	bgPanel  = ui.RGBA(8, 23, 42, 248)
	bgRow    = ui.RGBA(9, 19, 34, 242)
	bgHover  = ui.RGBA(16, 58, 82, 246)
	bgSelect = ui.RGBA(0, 84, 114, 248)

	textPrimary   = ui.RGB(238, 250, 252)
	textSecondary = ui.RGBA(148, 163, 184, 230)
	textMuted     = ui.RGBA(100, 116, 139, 200)

	accent     = ui.RGB(103, 232, 249)
	accentDim  = ui.RGBA(34, 211, 238, 74)
	accentGlow = ui.RGBA(103, 232, 249, 214)
	accentAmb  = ui.RGBA(34, 211, 238, 42)

	urgentCritical = ui.RGB(235, 87, 87)
	urgentLow      = ui.RGBA(100, 116, 139, 160)
)

// ── Styles ──

var (
	headerBar = ui.NewStyle(
		ui.Background(bgPanel),
		ui.Border(ui.RGBA(103, 232, 249, 92), 1),
		ui.Radius(14),
		ui.PaddingTRBL(14, 18, 12, 18),
	)

	headerTitle = ui.NewStyle(
		ui.Foreground(accent),
		ui.FontName("sans"),
		ui.FontSize(18),
	)

	listContainer = ui.NewStyle(
		ui.Background(bgDark),
		ui.PaddingTRBL(10, 8, 8, 8),
	)

	rowIdle = ui.NewStyle(
		ui.Background(bgRow),
		ui.Foreground(textPrimary),
		ui.Border(ui.RGBA(103, 232, 249, 32), 1),
		ui.Radius(10),
		ui.PaddingTRBL(9, 12, 9, 12),
	)

	rowSelected = ui.NewStyle(
		ui.Background(bgSelect),
		ui.Foreground(accent),
		ui.Border(accentGlow, 1),
		ui.Radius(10),
		ui.PaddingTRBL(9, 12, 9, 12),
		ui.Shadow(0, 0, 20, ui.RGBA(34, 211, 238, 70)),
	)

	rowHover = ui.NewStyle(
		ui.Background(bgHover),
		ui.Foreground(textPrimary),
		ui.Border(accentDim, 1),
		ui.Radius(10),
		ui.PaddingTRBL(9, 12, 9, 12),
		ui.Shadow(0, 0, 14, accentAmb),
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
		ui.FontSize(10),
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

	criticalDot = ui.NewStyle(
		ui.Background(urgentCritical),
		ui.Radius(3),
	)

	lowDot = ui.NewStyle(
		ui.Background(urgentLow),
		ui.Radius(3),
	)
)
