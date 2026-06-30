package app

import "toolkit/ui"

// ── Color palette ──

var (
	// Base
	bgDark   = ui.RGBA(5, 12, 24, 255)
	bgPanel  = ui.RGBA(9, 24, 43, 242)
	bgField  = ui.RGBA(8, 18, 34, 252)
	bgRow    = ui.RGBA(6, 16, 30, 236)
	bgHover  = ui.RGBA(12, 54, 78, 244)
	bgSelect = ui.RGBA(0, 92, 124, 248)

	// Text
	textPrimary = ui.RGB(238, 250, 252)

	// Accent
	accent      = ui.RGB(103, 232, 249)
	cyanDim     = ui.RGBA(34, 211, 238, 74)
	cyanGlow    = ui.RGBA(103, 232, 249, 214)
	cyanAmbient = ui.RGBA(34, 211, 238, 42)
	borderColor = ui.RGBA(103, 232, 249, 122)
)

// ── Styles ──

var (
	inputDim = ui.NewStyle(
		ui.Background(ui.RGBA(9, 24, 43, 180)),
		ui.Border(ui.RGBA(103, 232, 249, 60), 1),
		ui.Radius(12),
		ui.PaddingTRBL(8, 10, 8, 10),
		ui.Shadow(0, 0, 8, ui.RGBA(34, 211, 238, 20)),
	)

	inputBar = ui.NewStyle(
		ui.Background(bgPanel),
		ui.Border(borderColor, 1),
		ui.Radius(12),
		ui.PaddingTRBL(8, 10, 8, 10),
		ui.Shadow(0, 0, 14, cyanAmbient),
	)

	inputIdle = ui.NewStyle(
		ui.Background(bgField),
		ui.Foreground(textPrimary),
		ui.Border(ui.RGBA(103, 232, 249, 96), 1),
		ui.Radius(8),
		ui.PaddingTRBL(6, 10, 6, 10),
		ui.FontName("sans"),
		ui.FontSize(14),
	)

	inputFocus = ui.NewStyle(
		ui.Background(ui.RGBA(7, 28, 48, 252)),
		ui.Foreground(textPrimary),
		ui.Border(accent, 2),
		ui.Radius(8),
		ui.PaddingTRBL(6, 10, 6, 10),
		ui.Shadow(0, 0, 18, cyanAmbient),
		ui.FontName("sans"),
		ui.FontSize(14),
	)

	listContainer = ui.NewStyle(
		ui.Background(bgDark),
		ui.Border(ui.RGBA(103, 232, 249, 76), 1),
		ui.Radius(12),
		ui.PaddingTRBL(8, 8, 8, 8),
		ui.Shadow(0, 0, 16, cyanAmbient),
	)

	shortParamNameCell = ui.NewStyle(
		ui.Background(ui.RGBA(8, 18, 34, 252)),
		ui.Foreground(textPrimary),
		ui.Border(ui.RGBA(103, 232, 249, 76), 1),
		ui.Radius(6),
		ui.PaddingTRBL(7, 10, 7, 10),
		ui.FontName("sans"),
		ui.FontSize(12),
	)

	rowIdle = ui.NewStyle(
		ui.Background(bgRow),
		ui.Foreground(textPrimary),
		ui.Border(ui.RGBA(103, 232, 249, 28), 1),
		ui.Radius(8),
		ui.PaddingTRBL(5, 10, 5, 10),
		ui.FontName("sans"),
		ui.FontSize(13),
	)

	rowNavSelected = ui.NewStyle(
		ui.Background(bgSelect),
		ui.Foreground(accent),
		ui.Border(cyanGlow, 1),
		ui.Radius(8),
		ui.PaddingTRBL(5, 10, 5, 10),
		ui.Shadow(0, 0, 22, ui.RGBA(34, 211, 238, 76)),
		ui.FontName("sans"),
		ui.FontSize(13),
	)

	rowHover = ui.NewStyle(
		ui.Background(bgHover),
		ui.Foreground(textPrimary),
		ui.Border(cyanDim, 1),
		ui.Radius(8),
		ui.PaddingTRBL(5, 10, 5, 10),
		ui.Shadow(0, 0, 14, cyanAmbient),
	)
)
