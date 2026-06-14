package app

import (
	"strconv"
	"unicode/utf8"

	"toolkit/components"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// paneSide identifies which side of the diff a pane renders.
type paneSide int

const (
	paneLeft paneSide = iota
	paneRight
)

const (
	diffLineHeight      = 20.0
	diffLineNumberWidth = 50.0
	diffCharWidth       = 8.0
	diffFontSize        = 13.0

	headerHeight = 32.0
	footerHeight = 24.0
	gutterWidth  = 40.0

	appBgR = 11
	appBgG = 15
	appBgB = 25

	diffPaneLeftKey  = "difftool:pane:left"
	diffPaneRightKey = "difftool:pane:right"
)

// DiffView renders the conflict merge screen as a ui.Component.
type DiffView struct {
	Viewport     *signal.Signal[flex.Rect]
	offset       *signal.Signal[int]
	selectedLine *signal.Signal[int]
	result       *DiffResult

	onMergeLR    func(lineIdx int)
	onMergeRL    func(lineIdx int)
	onKeyDown    func(render.Event)
	onScrollDown func()
	onScrollUp   func()
}

// NewDiffView creates a DiffView component.
func NewDiffView(
	result *DiffResult,
	offset, selectedLine *signal.Signal[int],
	onMergeLR, onMergeRL func(lineIdx int),
	onKeyDown func(render.Event),
	onScrollDown, onScrollUp func(),
) *DiffView {
	return &DiffView{
		Viewport:     signal.New(flex.Rect{}),
		offset:       offset,
		selectedLine: selectedLine,
		result:       result,
		onMergeLR:    onMergeLR,
		onMergeRL:    onMergeRL,
		onKeyDown:    onKeyDown,
		onScrollDown: onScrollDown,
		onScrollUp:   onScrollUp,
	}
}

// SetResult updates the diff result (e.g. after recompute).
func (dv *DiffView) SetResult(result *DiffResult) {
	dv.result = result
}

// Render implements ui.Component.
func (dv *DiffView) Render(_ interface{}) *ui.Node {
	vp := dv.Viewport.Get()
	if vp.Width <= 0 || vp.Height <= 0 {
		return nil
	}

	offset := dv.offset.Get()
	selectedLine := dv.selectedLine.Get()
	viewportHeight := int(vp.Height)

	bodyHeight := viewportHeight - int(headerHeight) - int(footerHeight)
	if bodyHeight < 1 {
		bodyHeight = 1
	}

	visibleCount := bodyHeight / int(diffLineHeight)
	if visibleCount < 1 {
		visibleCount = 1
	}

	lines := dv.result.Lines
	maxOff := len(lines) - visibleCount
	if maxOff < 0 {
		maxOff = 0
	}
	if offset < 0 {
		offset = 0
	}
	if offset > maxOff {
		offset = maxOff
	}

	start := offset
	end := start + visibleCount
	if end > len(lines) {
		end = len(lines)
	}
	visible := lines[start:end]

	onOffsetChange := func(next int) {
		dv.offset.Set(next)
	}

	return dv.renderBody(visible, float64(bodyHeight), start, selectedLine, len(lines), visibleCount, offset, onOffsetChange)
}

func renderHeader(result *DiffResult) *ui.Node {
	leftName := result.LeftFile
	rightName := result.RightFile
	if leftName == "" {
		leftName = "left"
	}
	if rightName == "" {
		rightName = "right"
	}
	return ui.Row([]ui.Option{
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(appBgR, appBgG, appBgB)))),
		ui.WithFocusVisible(ui.NewStyle(
			ui.Background(ui.RGB(30, 64, 175)),
			styles.WithBorder(ui.RGB(96, 165, 250), 3),
		)),
		ui.ItemHeight(headerHeight),
		ui.Grow(1),
	},
		ui.Text("Conflict Merge View",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(226, 232, 240)),
				ui.FontSize(14),
				styles.WithFontWeight(styles.FontWeightBold),
			)),
		),
		ui.Spacer(ui.Grow(1)),
		renderFilePath("A:", leftName),
		ui.Spacer(ui.ItemWidth(24)),
		renderFilePath("B:", rightName),
		ui.Spacer(ui.ItemWidth(8)),
	)
}

func renderFilePath(label, path string) *ui.Node {
	return ui.Row([]ui.Option{ui.ItemHeight(headerHeight)},
		ui.Text(label+" ",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(148, 163, 184)),
				ui.FontSize(12),
			)),
		),
		ui.Text(path,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(100, 116, 139)),
				ui.FontSize(12),
				ui.FontName("monospace"),
			)),
		),
	)
}

func renderFooter() *ui.Node {
	return ui.Row([]ui.Option{
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(11, 15, 25)))),
		ui.ItemHeight(footerHeight),
		ui.Grow(1),
	},
		ui.Spacer(ui.Grow(1)),
		ui.Text("[PgUp/PgDn] Scroll",
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(71, 85, 105)),
				ui.FontSize(11),
			)),
		),
		ui.Spacer(ui.Grow(1)),
	)
}

func (dv *DiffView) renderBody(visible []DiffLine, bodyHeight float64, absoluteStart, selectedLine, totalLines, visibleCount, offset int, onOffsetChange func(int)) *ui.Node {
	children := []ui.NodeChild{
		dv.renderPane(visible, paneLeft, bodyHeight, absoluteStart, selectedLine),
		dv.renderGutter(visible, bodyHeight, absoluteStart),
		dv.renderPane(visible, paneRight, bodyHeight, absoluteStart, selectedLine),
	}
	if scrollbar := components.VerticalScrollbar(components.VerticalScrollbarConfig{
		InstanceKey:    "difftool:scrollbar",
		Total:          totalLines,
		Visible:        visibleCount,
		Offset:         offset,
		Height:         bodyHeight,
		LineStep:       3,
		OnOffsetChange: onOffsetChange,
	}); scrollbar != nil {
		children = append(children, scrollbar)
	}
	return ui.Row([]ui.Option{ui.ItemHeight(bodyHeight)}, children...)
}

func (dv *DiffView) renderPane(visible []DiffLine, side paneSide, bodyHeight float64, absoluteStart, selectedLine int) *ui.Node {
	paneKey := diffPaneLeftKey
	tabIndex := 0
	autoFocus := false
	if side == paneRight {
		paneKey = diffPaneRightKey
		tabIndex = 1
	}
	if side == paneLeft {
		autoFocus = true
	}
	focusStyle := ui.NewStyle(
		ui.Background(ui.RGB(appBgR, appBgG, appBgB)),
		styles.WithBorder(ui.RGB(96, 165, 250), 3),
	)

	opts := []ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(paneKey)),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(appBgR, appBgG, appBgB)))),
		ui.WithFocused(focusStyle),
		ui.WithFocusVisible(focusStyle),
		ui.WithTabIndex(tabIndex),
		ui.ItemHeight(bodyHeight),
		ui.Grow(1),
		ui.OnKeyDown(dv.onKeyDown),
	}
	if autoFocus {
		opts = append(opts, ui.WithAutoFocus())
	}

	var children []ui.NodeChild
	for i, line := range visible {
		absIdx := absoluteStart + i
		isSelected := absIdx == selectedLine
		children = append(children, renderDiffRow(line, side, isSelected))
	}

	// Fill remaining space with empty rows.
	used := len(visible) * int(diffLineHeight)
	remaining := int(bodyHeight) - used
	if remaining > 0 {
		children = append(children, ui.Rect(
			ui.ItemHeight(float64(remaining)),
			ui.Grow(1),
			ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(appBgR, appBgG, appBgB)))),
		))
	}

	return ui.Col(opts, children...)
}

func renderDiffRow(line DiffLine, side paneSide, isSelected bool) *ui.Node {
	op := line.Op
	lineNo := line.LeftLineNo
	text := line.LeftText
	spans := line.LeftSpans
	if side == paneRight {
		lineNo = line.RightLineNo
		text = line.RightText
		spans = line.RightSpans
	}

	bg, markerColor, markerChar := rowAppearance(op, side)

	if isSelected {
		bg = ui.Extend(bg,
			ui.Background(ui.RGBA(59, 130, 246, 50)),
			styles.WithBorder(ui.RGB(59, 130, 246), 3),
		)
	}

	gutterText := "      "
	if lineNo > 0 {
		gutterText = padLineNo(lineNo)
	}

	opts := []ui.Option{
		ui.WithStyle(bg),
		ui.ItemHeight(diffLineHeight),
	}
	var children []ui.NodeChild

	// Marker column.
	if markerChar != "" {
		children = append(children,
			ui.Text(markerChar,
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(markerColor),
					ui.FontSize(diffFontSize-1),
					ui.FontName("monospace"),
				)),
				ui.ItemWidth(14),
			),
		)
	} else {
		children = append(children, ui.Spacer(ui.ItemWidth(14)))
	}

	// Line number.
	children = append(children,
		ui.Text(gutterText,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(71, 85, 105)),
				ui.FontSize(diffFontSize),
				ui.FontName("monospace"),
			)),
			ui.ItemWidth(diffLineNumberWidth),
		),
	)

	// Text content.
	switch {
	case op == DiffModified && len(spans) > 0:
		children = append(children, renderModifiedSpans(spans))
	case text != "" || op == DiffContext:
		children = append(children,
			ui.Text(text,
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(ui.RGB(226, 232, 240)),
					ui.FontSize(diffFontSize),
					ui.FontName("monospace"),
				)),
				ui.Grow(1),
				ui.FlexShrink(1),
			),
		)
	default:
		children = append(children, ui.Spacer(ui.Grow(1)))
	}

	return ui.Row(opts, children...)
}

func rowAppearance(op DiffOp, _ paneSide) (bg styles.Descriptor, markerColor styles.Color, markerChar string) {
	switch op {
	case DiffModified:
		return ui.NewStyle(ui.Background(ui.RGBA(180, 120, 20, 60))),
			ui.RGB(234, 179, 8),
			"•"
	case DiffAdded:
		return ui.NewStyle(ui.Background(ui.RGBA(22, 101, 52, 90))),
			ui.RGB(34, 197, 94),
			"+"
	case DiffRemoved:
		return ui.NewStyle(ui.Background(ui.RGBA(127, 29, 29, 90))),
			ui.RGB(239, 68, 68),
			"-"
	case DiffHeader:
		return ui.NewStyle(ui.Background(ui.RGBA(49, 46, 129, 120))),
			ui.RGB(129, 140, 248),
			""
	default:
		return ui.NewStyle(ui.Background(ui.RGBA(0, 0, 0, 0))),
			ui.RGB(0, 0, 0),
			""
	}
}

func renderModifiedSpans(spans []ModifiedSpan) *ui.Node {
	children := make([]ui.NodeChild, 0, len(spans)+2)
	children = append(children,
		ui.Spacer(ui.Grow(1)),
		ui.Spacer(ui.FlexShrink(1)),
	)
	for _, sp := range spans {
		s := ui.NewStyle(
			ui.Foreground(ui.RGB(226, 232, 240)),
			ui.FontSize(diffFontSize),
			ui.FontName("monospace"),
		)
		switch sp.Kind {
		case KindSame:
		case KindOld:
			s = ui.Extend(s, ui.Background(ui.RGBA(185, 28, 28, 80)))
		case KindNew:
			s = ui.Extend(s, ui.Background(ui.RGBA(22, 101, 52, 90)))
		}
		children = append(children, ui.Text(sp.Text,
			ui.WithStyle(s),
			ui.ItemWidth(diffTextWidth(sp.Text)),
		))
	}
	return ui.Row([]ui.Option{}, children...)
}

func diffTextWidth(text string) float64 {
	width := 0.0
	for _, r := range text {
		if r == '\t' {
			width += diffCharWidth * 4
			continue
		}
		if r == '\n' || r == '\r' {
			continue
		}
		width += diffCharWidth
	}
	if width == 0 && text != "" && !utf8.ValidString(text) {
		width = float64(len(text)) * diffCharWidth
	}
	return width
}

func (dv *DiffView) renderGutter(visible []DiffLine, bodyHeight float64, offset int) *ui.Node {
	opts := []ui.Option{
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(11, 15, 25)))),
		ui.ItemWidth(gutterWidth),
		ui.ItemHeight(bodyHeight),
	}
	var children []ui.NodeChild

	for i, line := range visible {
		children = append(children, dv.renderGutterRow(line, offset+i))
	}

	// Fill remaining.
	used := len(visible) * int(diffLineHeight)
	remaining := int(bodyHeight) - used
	if remaining > 0 {
		children = append(children, ui.Rect(
			ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(11, 15, 25)))),
			ui.ItemHeight(float64(remaining)),
			ui.ItemWidth(gutterWidth),
		))
	}

	return ui.Col(opts, children...)
}

func (dv *DiffView) renderGutterRow(line DiffLine, absIdx int) *ui.Node {
	leftMark, rightMark, leftColor, rightColor := gutterMarks(line.Op)

	opts := []ui.Option{
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(11, 15, 25)))),
		ui.ItemHeight(diffLineHeight),
	}
	var children []ui.NodeChild

	// Left arrow zone.
	switch {
	case leftMark && dv.onMergeRL != nil:
		idx := absIdx
		children = append(children,
			ui.Row([]ui.Option{
				ui.OnClick(func() { dv.onMergeRL(idx) }),
				ui.ItemWidth(14),
			},
				ui.Text("\u2190",
					ui.WithStyle(ui.NewStyle(
						ui.Foreground(leftColor),
						ui.FontSize(diffFontSize),
					)),
				),
			),
		)
	case leftMark:
		children = append(children,
			ui.Text("\u2190",
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(leftColor),
					ui.FontSize(diffFontSize),
				)),
				ui.ItemWidth(14),
			),
		)
	default:
		children = append(children, ui.Spacer(ui.ItemWidth(14)))
	}

	// Center vertical divider.
	children = append(children,
		ui.Rect(
			ui.WithStyle(ui.NewStyle(ui.Background(ui.RGBA(71, 85, 105, 140)))),
			ui.ItemWidth(2),
			ui.ItemHeight(diffLineHeight),
		),
		ui.Spacer(ui.ItemWidth(8)),
	)

	// Right arrow zone.
	switch {
	case rightMark && dv.onMergeLR != nil:
		idx := absIdx
		children = append(children,
			ui.Row([]ui.Option{
				ui.OnClick(func() { dv.onMergeLR(idx) }),
				ui.ItemWidth(14),
			},
				ui.Text("\u2192",
					ui.WithStyle(ui.NewStyle(
						ui.Foreground(rightColor),
						ui.FontSize(diffFontSize),
					)),
				),
			),
		)
	case rightMark:
		children = append(children,
			ui.Text("\u2192",
				ui.WithStyle(ui.NewStyle(
					ui.Foreground(rightColor),
					ui.FontSize(diffFontSize),
				)),
				ui.ItemWidth(14),
			),
		)
	default:
		children = append(children, ui.Spacer(ui.ItemWidth(14)))
	}

	// Fill remaining gutter width.
	children = append(children, ui.Spacer(ui.Grow(1)))

	return ui.Row(opts, children...)
}

func gutterMarks(op DiffOp) (left, right bool, leftColor, rightColor styles.Color) {
	switch op {
	case DiffModified:
		return true, true, ui.RGB(234, 179, 8), ui.RGB(234, 179, 8)
	case DiffRemoved:
		return true, false, ui.RGB(239, 68, 68), ui.RGB(0, 0, 0)
	case DiffAdded:
		return false, true, ui.RGB(0, 0, 0), ui.RGB(34, 197, 94)
	case DiffHeader:
		return true, true, ui.RGB(129, 140, 248), ui.RGB(129, 140, 248)
	default:
		return false, false, ui.RGB(0, 0, 0), ui.RGB(0, 0, 0)
	}
}

func padLineNo(n int) string {
	s := strconv.Itoa(n)
	padding := 6 - len(s)
	if padding < 0 {
		padding = 0
	}
	result := ""
	for i := 0; i < padding; i++ {
		result += " "
	}
	result += s + " "
	return result
}
