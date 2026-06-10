package app

import "toolkit/ui"

// ── Color palette ──

var (
	// Base
	bgDark   = ui.RGBA(18, 22, 33, 245)
	bgPanel  = ui.RGBA(24, 29, 43, 250)
	bgHover  = ui.RGBA(45, 57, 82, 220)
	bgSelect = ui.RGBA(56, 72, 105, 230)

	// Text
	textPrimary = ui.RGB(226, 232, 240)
	textDim     = ui.RGB(100, 116, 139)

	// Accent
	accent      = ui.RGB(45, 212, 191)
	borderColor = ui.RGBA(71, 85, 105, 180)
)

// ── Styles ──

var (
	inputBar = ui.NewStyle(
		ui.Background(bgPanel),
		ui.Border(borderColor, 1),
		ui.Radius(6),
		ui.Padding(10),
	)

	inputIdle = ui.NewStyle(
		ui.Background(bgPanel),
		ui.Foreground(textPrimary),
		ui.Radius(4),
		ui.Padding(6),
	)

	inputFocus = ui.NewStyle(
		ui.Background(bgPanel),
		ui.Foreground(textPrimary),
		ui.Border(accent, 2),
		ui.Radius(4),
		ui.Padding(6),
	)

	listContainer = ui.NewStyle(
		ui.Background(bgDark),
	)

	rowIdle = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.Padding(8),
	)

	rowSelected = ui.NewStyle(
		ui.Background(bgSelect),
		ui.Foreground(accent),
		ui.Padding(8),
	)

	rowHover = ui.NewStyle(
		ui.Background(bgHover),
		ui.Foreground(textPrimary),
		ui.Padding(8),
	)

	metaText = ui.NewStyle(
		ui.Foreground(textDim),
	)
)
