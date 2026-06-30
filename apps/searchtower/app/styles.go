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

	// Text — two tiers drive hierarchy. Primary is emphasized (selected row,
	// matched spans, hover); Secondary recedes (idle rows, header/footer,
	// empty state). Idle rows stay readable but yield focus to the selection.
	textPrimary   = ui.RGB(238, 250, 252)
	textSecondary = ui.RGBA(150, 190, 210, 220)

	// Accent
	accent       = ui.RGB(103, 232, 249)
	cyanGlow     = ui.RGBA(103, 232, 249, 214)
	cyanAmbient  = ui.RGBA(34, 211, 238, 42)
	dividerColor = ui.RGBA(103, 232, 249, 36)
)

// ── Styles ──
//
// Hierarchy rule: only the selected row and the focused input carry glow.
// Idle rows, the list container, and the input bar are flat so the eye
// lands on the selection, not on every surface competing equally.

var (
	// inputBar wraps the search field. No border or shadow — the field's
	// own focus border is the affordance, so the bar stays recessed.
	inputBar = ui.NewStyle(
		ui.Background(bgPanel),
		ui.PaddingTRBL(4, 10, 4, 10),
	)

	inputDim = ui.NewStyle(
		ui.Background(ui.RGBA(9, 24, 43, 180)),
		ui.PaddingTRBL(4, 10, 4, 10),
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

	// listContainer holds the result list. The popup is the card; this
	// surface stays flat (no border, no glow) so rows are the only content.
	listContainer = ui.NewStyle(
		ui.Background(bgDark),
		ui.Radius(12),
		ui.PaddingTRBL(8, 8, 8, 8),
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

	// rowIdle — recessed tier: flat bg, secondary text, no border or glow.
	rowIdle = ui.NewStyle(
		ui.Background(bgRow),
		ui.Foreground(textSecondary),
		ui.Radius(8),
		ui.PaddingTRBL(5, 10, 5, 10),
		ui.FontName("sans"),
		ui.FontSize(13),
	)

	// rowNavSelected — the single emphasized tier: accent bg + glow.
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

	// rowHover — subtle bg lift; text brightens to primary.
	rowHover = ui.NewStyle(
		ui.Background(bgHover),
		ui.Foreground(textPrimary),
		ui.Radius(8),
		ui.PaddingTRBL(5, 10, 5, 10),
	)
)

// ── Shared chrome: header breadcrumb + key-hint footer ──

var (
	headerBar = ui.NewStyle(
		ui.Background(bgPanel),
		ui.PaddingTRBL(3, 12, 3, 12),
	)

	footerBar = ui.NewStyle(
		ui.Background(bgPanel),
		ui.PaddingTRBL(2, 12, 2, 12),
	)

	headerLabel = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("mono"),
		ui.FontSize(10),
	)

	footerLabel = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("mono"),
		ui.FontSize(9),
	)

	dividerStyle = ui.NewStyle(
		ui.Background(dividerColor),
	)

	emptyState = ui.NewStyle(
		ui.Foreground(textSecondary),
		ui.FontName("sans"),
		ui.FontSize(13),
	)
)
