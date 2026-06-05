package app

import (
	"fmt"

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
		return ui.Col(
			ui.Text("Computing diff...",
				ui.WithStyle(ui.NewStyle(ui.Foreground(ui.RGB(148, 163, 184)))),
			),
		)
	}

	lines := res.Lines
	if len(lines) == 0 {
		return ui.Col(
			ui.Text("Files are identical.",
				ui.WithStyle(ui.NewStyle(ui.Foreground(ui.RGB(148, 163, 184)))),
			),
		)
	}

	off := dp.offset.Get()
	lineHeight := 20.0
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

	args := []any{ui.ItemHeight(float64(len(lines)) * lineHeight)}
	for i := start; i < end; i++ {
		args = append(args, renderDiffLine(lines[i], dp.side))
	}

	return ui.Col(args...)
}

// renderDiffLine renders a single diff line for one side.
func renderDiffLine(line DiffLine, side paneSide) *ui.Node {
	var op DiffOp
	var lineNo int
	var text string

	switch side {
	case paneLeft:
		op = line.Op
		lineNo = line.LeftLineNo
		text = line.LeftText
	case paneRight:
		op = line.Op
		lineNo = line.RightLineNo
		text = line.RightText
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
	textStyle := ui.NewStyle(
		ui.Background(ui.RGBA(0, 0, 0, 0)),
		ui.Foreground(ui.RGB(226, 232, 240)),
		ui.FontSize(12),
	)

	if op == DiffHeader {
		textStyle = ui.Extend(textStyle, ui.Foreground(ui.RGB(148, 163, 184)))
	}

	rowArgs := []any{
		ui.WithStyle(bgStyle),
		ui.ItemHeight(20),
		ui.Text(gutterText, ui.WithStyle(gutterStyle), ui.ItemWidth(50)),
		ui.Text(text, ui.WithStyle(textStyle)),
	}

	return ui.Row(rowArgs...)
}

// diffBackground returns the background style for a diff line.
func diffBackground(op DiffOp, side paneSide) styles.Descriptor {
	switch op {
	case DiffAdded:
		if side == paneRight {
			return ui.NewStyle(ui.Background(ui.RGBA(22, 101, 52, 80)))
		}
		return ui.NewStyle(ui.Background(ui.RGBA(30, 41, 59, 60)))
	case DiffRemoved:
		if side == paneLeft {
			return ui.NewStyle(ui.Background(ui.RGBA(127, 29, 29, 80)))
		}
		return ui.NewStyle(ui.Background(ui.RGBA(30, 41, 59, 60)))
	case DiffHeader:
		return ui.NewStyle(ui.Background(ui.RGBA(30, 58, 138, 70)))
	default:
		return ui.NewStyle(ui.Background(ui.RGBA(15, 23, 42, 60)))
	}
}
