package app

import "toolkit/ui"

// ── Color palette ──

var (
	bgDark   = ui.RGBA(5, 12, 24, 255)
	bgPanel  = ui.RGBA(9, 24, 43, 242)
	bgRow    = ui.RGBA(6, 16, 30, 236)
	bgHover  = ui.RGBA(12, 54, 78, 244)
	bgSelect = ui.RGBA(0, 92, 124, 248)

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
		ui.Border(ui.RGBA(103, 232, 249, 76), 1),
		ui.Radius(12),
		ui.PaddingTRBL(10, 16, 10, 16),
	)

	headerTitle = ui.NewStyle(
		ui.Foreground(accent),
		ui.FontName("sans"),
		ui.FontSize(16),
	)

	listContainer = ui.NewStyle(
		ui.Background(bgDark),
		ui.PaddingTRBL(4, 4, 4, 4),
	)

	rowIdle = ui.NewStyle(
		ui.Background(bgRow),
		ui.Foreground(textPrimary),
		ui.Border(ui.RGBA(103, 232, 249, 28), 1),
		ui.Radius(8),
		ui.PaddingTRBL(5, 10, 5, 10),
	)

	rowSelected = ui.NewStyle(
		ui.Background(bgSelect),
		ui.Foreground(accent),
		ui.Border(accentGlow, 1),
		ui.Radius(8),
		ui.PaddingTRBL(5, 10, 5, 10),
		ui.Shadow(0, 0, 22, ui.RGBA(34, 211, 238, 76)),
	)

	rowHover = ui.NewStyle(
		ui.Background(bgHover),
		ui.Foreground(textPrimary),
		ui.Border(accentDim, 1),
		ui.Radius(8),
		ui.PaddingTRBL(5, 10, 5, 10),
		ui.Shadow(0, 0, 14, accentAmb),
	)

	appBadge = ui.NewStyle(
		ui.Background(ui.RGBA(34, 211, 238, 30)),
		ui.Foreground(textSecondary),
		ui.Radius(4),
		ui.PaddingTRBL(1, 6, 1, 6),
		ui.FontName("sans"),
		ui.FontSize(10),
	)

	summaryStyle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("sans"),
		ui.FontSize(13),
	)

	bodyStyle = ui.NewStyle(
		ui.Foreground(textMuted),
		ui.FontName("sans"),
		ui.FontSize(11),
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
