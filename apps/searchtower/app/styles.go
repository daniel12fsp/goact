package app

import (
	"toolkit/ui"
)

// ── Color palette ──

var (
	// Deep navy command-palette chrome matched to the visual reference.
	bgPanel      = ui.RGB(7, 13, 29)
	bgInput      = ui.RGB(30, 42, 61)
	bgInputFocus = ui.RGB(32, 46, 68)
	bgRowHover   = ui.RGBA(22, 38, 62, 180)
	bgSelected   = ui.RGBA(18, 50, 80, 235)
	bgIcon       = ui.RGBA(28, 42, 66, 235)
	bgKeycap     = ui.RGBA(30, 44, 66, 245)

	panelBorder = ui.RGBA(28, 44, 72, 245)
	inputBorder = ui.RGBA(55, 72, 103, 210)
	dividerLine = ui.RGBA(36, 52, 80, 170)

	// Text hierarchy.
	textPrimary   = ui.RGB(244, 248, 255)
	textSecondary = ui.RGB(111, 136, 174)
	inputText     = ui.RGB(121, 149, 188)

	// Accent.
	accent = ui.RGB(44, 178, 255)
)

// ── Styles ──

var (
	panelChrome = ui.NewStyle(
		ui.Background(bgPanel),
		ui.Border(panelBorder, 1),
		ui.Radius(14),
	)

	inputBar = ui.NewStyle(
		ui.Background(bgPanel),
		ui.PaddingTRBL(0, 20, 10, 20),
	)

	inputDim = inputBar

	inputIdle = ui.NewStyle(
		ui.Background(bgInput),
		ui.Foreground(inputText),
		ui.Border(inputBorder, 1),
		ui.Radius(11),
		ui.PaddingTRBL(12, 14, 12, 14),
		ui.FontName("sans"),
		ui.FontSize(16),
	)

	inputFocus = ui.NewStyle(
		ui.Background(bgInputFocus),
		ui.Foreground(inputText),
		ui.Border(inputBorder, 1),
		ui.Radius(11),
		ui.PaddingTRBL(12, 14, 12, 14),
		ui.Shadow(0, 0, 8, ui.RGBA(44, 178, 255, 22)),
		ui.FontName("sans"),
		ui.FontSize(16),
	)

	inputTextField = ui.NewStyle(
		ui.Foreground(inputText),
		ui.Padding(0),
		ui.FontName("sans"),
		ui.FontSize(16),
	)

	listContainer = ui.NewStyle(
		ui.Background(bgPanel),
		ui.PaddingTRBL(0, 14, 0, 14),
	)

	listSurface = ui.NewStyle(
		ui.Background(bgPanel),
	)

	sectionLabelStyle = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("sans"),
		ui.FontSize(11),
	)

	sectionDivider = ui.NewStyle(
		ui.Background(dividerLine),
	)

	shortParamNameCell = ui.NewStyle(
		ui.Background(bgInput),
		ui.Foreground(textPrimary),
		ui.Border(inputBorder, 1),
		ui.Radius(8),
		ui.PaddingTRBL(7, 10, 7, 10),
		ui.FontName("sans"),
		ui.FontSize(12),
	)

	rowIdle = ui.NewStyle(
		ui.Background(bgPanel),
		ui.Foreground(textPrimary),
		ui.PaddingTRBL(6, 10, 6, 0),
		ui.FontName("sans"),
		ui.FontSize(15),
	)

	rowNavSelected = ui.NewStyle(
		ui.Background(bgSelected),
		ui.Foreground(textPrimary),
		ui.Radius(7),
		ui.PaddingTRBL(6, 10, 6, 0),
		ui.FontName("sans"),
		ui.FontSize(15),
	)

	rowHover = ui.NewStyle(
		ui.Background(bgRowHover),
		ui.Foreground(textPrimary),
		ui.Radius(7),
		ui.PaddingTRBL(6, 10, 6, 0),
	)

	rowSelectedBar = ui.NewStyle(
		ui.Background(accent),
		ui.Radius(2),
	)

	rowIconFrame = ui.NewStyle(
		ui.Background(bgIcon),
		ui.Radius(9),
	)

	rowTitleText = ui.NewStyle(
		ui.Foreground(textPrimary),
		ui.FontName("sans"),
		ui.FontSize(15),
	)

	rowTitleSelectedText = ui.NewStyle(
		ui.Foreground(accent),
		ui.FontName("sans"),
		ui.FontSize(15),
	)

	rowDescriptionText = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("sans"),
		ui.FontSize(13),
	)

	rowTextBlockIdle = ui.NewStyle(
		ui.Background(bgPanel),
	)

	rowTextBlockSelected = ui.NewStyle(
		ui.Background(bgSelected),
	)

	rowBadge = ui.NewStyle(
		ui.Background(bgKeycap),
		ui.Foreground(textSecondary),
		ui.Border(inputBorder, 1),
		ui.Radius(6),
		ui.PaddingTRBL(2, 6, 2, 6),
		ui.FontName("sans"),
		ui.FontSize(9),
	)

	listScrollbarTrack = ui.NewStyle(
		ui.Background(ui.RGBA(17, 26, 47, 85)),
		ui.Radius(4),
	)

	listScrollbarThumb = ui.NewStyle(
		ui.Background(ui.RGBA(43, 60, 94, 230)),
		ui.Radius(4),
	)
)

// ── Shared chrome: header breadcrumb + key-hint footer ──

var (
	headerBar = ui.NewStyle(
		ui.Background(bgPanel),
		ui.PaddingTRBL(16, 20, 4, 20),
	)

	footerBar = ui.NewStyle(
		ui.Background(bgPanel),
		ui.PaddingTRBL(8, 20, 12, 20),
	)

	headerKeycap = ui.NewStyle(
		ui.Background(bgKeycap),
		ui.Foreground(textSecondary),
		ui.Border(inputBorder, 1),
		ui.Radius(5),
		ui.Padding(0),
		ui.FontName("sans"),
		ui.FontSize(10),
	)

	headerLabel = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("sans"),
		ui.FontSize(11),
	)

	footerKeyLabel = ui.NewStyle(
		ui.Background(bgKeycap),
		ui.Foreground(textSecondary),
		ui.Border(inputBorder, 1),
		ui.Radius(5),
		ui.PaddingTRBL(2, 6, 2, 6),
		ui.FontName("sans"),
		ui.FontSize(10),
	)

	footerActionLabel = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("sans"),
		ui.FontSize(10),
	)

	footerCountLabel = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("sans"),
		ui.FontSize(10),
	)

	dividerStyle = ui.NewStyle(
		ui.Background(dividerLine),
	)

	emptyState = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("sans"),
		ui.FontSize(13),
	)
)
