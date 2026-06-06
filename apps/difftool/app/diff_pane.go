package app

import (
	"fmt"
	"unicode/utf8"

	"toolkit/core"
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

// DiffPane renders one side of a side-by-side diff.
type DiffPane struct {
	result   *signal.Signal[*DiffResult]
	offset   *signal.Signal[int]
	viewport int
	side     paneSide
}

// NewDiffPane creates a new diff pane.
func NewDiffPane(
	result *signal.Signal[*DiffResult],
	offset *signal.Signal[int],
	viewportHeight int,
	side paneSide,
) *DiffPane {
	return &DiffPane{
		result:   result,
		offset:   offset,
		viewport: viewportHeight,
		side:     side,
	}
}

// NodeIdentity implements core.Target.
func (dp *DiffPane) NodeIdentity() string {
	if dp.side == paneLeft {
		return "diff-pane-left"
	}
	return "diff-pane-right"
}

// HandleEvent implements core.Target (no interactions on pane directly).
func (dp *DiffPane) HandleEvent(evt core.Event) {}

// Render returns the pane UI node.
func (dp *DiffPane) Render(props any) *ui.Node {
	res := dp.result.Get()
	if res == nil {
		return renderDiffPaneMessage(dp.viewport, "Computing diff...")
	}

	lines := res.Lines
	if len(lines) == 0 {
		return renderDiffPaneMessage(dp.viewport, "Files are identical.")
	}

	off := dp.offset.Get()
	lineHeight := diffLineHeight
	visibleCount := dp.viewport / int(lineHeight)
	if visibleCount < 1 {
		visibleCount = 1
	}

	maxOffset := len(lines) - visibleCount
	if maxOffset < 0 {
		maxOffset = 0
	}
	if off < 0 {
		off = 0
	}
	if off > maxOffset {
		off = maxOffset
	}

	start := off
	end := start + visibleCount
	if end > len(lines) {
		end = len(lines)
	}

	args := []any{
		ui.WithStyle(diffPaneStyle()),
		ui.FlexItem(1),
		ui.ItemHeight(float64(dp.viewport)),
	}
	for i := start; i < end; i++ {
		args = append(args, renderDiffLine(lines[i], dp.side))
	}

	return ui.Col(args...)
}

func renderDiffPaneMessage(viewport int, msg string) *ui.Node {
	return ui.Col(
		ui.WithStyle(diffPaneStyle()),
		ui.FlexItem(1),
		ui.ItemHeight(float64(viewport)),
		ui.Text(msg,
			ui.ItemHeight(diffLineHeight),
			ui.FlexItem(1),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGB(203, 213, 225)),
				ui.FontSize(12),
			)),
		),
	)
}

func diffPaneStyle() styles.Descriptor {
	return ui.NewStyle(ui.Background(ui.RGB(2, 6, 23)))
}

// renderDiffLine renders a single diff line for one side.
func renderDiffLine(line DiffLine, side paneSide) *ui.Node {
	var op DiffOp
	var lineNo int
	var text string
	var spans []ModifiedSpan

	switch side {
	case paneLeft:
		op = line.Op
		lineNo = line.LeftLineNo
		text = line.LeftText
		spans = line.LeftSpans
	case paneRight:
		op = line.Op
		lineNo = line.RightLineNo
		text = line.RightText
		spans = line.RightSpans
	}

	gutterText := ""
	if lineNo > 0 {
		gutterText = fmt.Sprintf("%5d ", lineNo)
	} else {
		gutterText = "      "
	}

	bgStyle := diffBackground(op, side)
	gutterStyle := ui.NewStyle(
		ui.Background(ui.RGBA(0, 0, 0, 0)),
		ui.Foreground(ui.RGB(100, 116, 139)),
		ui.FontSize(12),
	)

	rowArgs := []any{
		ui.WithStyle(bgStyle),
		ui.ItemHeight(diffLineHeight),
		ui.Text(gutterText, ui.WithStyle(gutterStyle), ui.ItemWidth(diffLineNumberWidth)),
	}

	if op == DiffModified && len(spans) > 0 {
		// Render intra-line highlighted spans as fixed-width text runs inside a
		// flexing content area, so backgrounds line up like a side-by-side diff.
		rowArgs = append(rowArgs, renderModifiedSpans(spans))
	} else {
		textStyle := textStyleFor(op)
		rowArgs = append(rowArgs, ui.Text(text,
			ui.WithStyle(textStyle),
			ui.FlexItem(1),
			ui.FlexShrink(1),
		))
	}

	return ui.Row(rowArgs...)
}

// textStyleFor returns the text style for a diff line based on its op.
func textStyleFor(op DiffOp) styles.Descriptor {
	switch op {
	case DiffHeader:
		return ui.NewStyle(
			ui.Background(ui.RGBA(0, 0, 0, 0)),
			ui.Foreground(ui.RGB(148, 163, 184)),
			ui.FontSize(12),
		)
	default:
		return ui.NewStyle(
			ui.Background(ui.RGBA(0, 0, 0, 0)),
			ui.Foreground(ui.RGB(226, 232, 240)),
			ui.FontSize(12),
		)
	}
}

// renderModifiedSpans builds a sequence of text nodes with per-span highlighting.
func renderModifiedSpans(spans []ModifiedSpan) *ui.Node {
	children := make([]any, 0, len(spans)+1)
	children = append(children, ui.FlexItem(1), ui.FlexShrink(1))
	for _, sp := range spans {
		s := ui.NewStyle(
			ui.Background(ui.RGBA(0, 0, 0, 0)),
			ui.Foreground(ui.RGB(226, 232, 240)),
			ui.FontSize(12),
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
	return ui.Row(children...)
}

const (
	diffLineHeight      = 20.0
	diffLineNumberWidth = 50.0
	diffCharWidth       = 8.0
)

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

// diffBackground returns the background style for a diff line.
func diffBackground(op DiffOp, side paneSide) styles.Descriptor {
	switch op {
	case DiffAdded:
		if side == paneRight {
			return ui.NewStyle(ui.Background(ui.RGBA(22, 101, 52, 220)))
		}
		return ui.NewStyle(ui.Background(ui.RGBA(30, 41, 59, 180)))
	case DiffRemoved:
		if side == paneLeft {
			return ui.NewStyle(ui.Background(ui.RGBA(127, 29, 29, 220)))
		}
		return ui.NewStyle(ui.Background(ui.RGBA(30, 41, 59, 180)))
	case DiffModified:
		return ui.NewStyle(ui.Background(ui.RGBA(30, 58, 138, 210)))
	case DiffHeader:
		return ui.NewStyle(ui.Background(ui.RGBA(49, 46, 129, 220)))
	default:
		return ui.NewStyle(ui.Background(ui.RGBA(15, 23, 42, 170)))
	}
}
