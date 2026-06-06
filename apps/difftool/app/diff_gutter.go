package app

import (
	"toolkit/core"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// DiffGutter renders the center column between the two diff panes.
// It shows visual connectors for changed blocks and merge action buttons.
type DiffGutter struct {
	result    *signal.Signal[*DiffResult]
	offset    *signal.Signal[int]
	viewport  int
	onMergeLR func(rowIndex int) // copy left → right
	onMergeRL func(rowIndex int) // copy right → left
}

// NewDiffGutter creates a new gutter component.
func NewDiffGutter(
	result *signal.Signal[*DiffResult],
	offset *signal.Signal[int],
	viewportHeight int,
	mergeLR func(int),
	mergeRL func(int),
) *DiffGutter {
	return &DiffGutter{
		result:    result,
		offset:    offset,
		viewport:  viewportHeight,
		onMergeLR: mergeLR,
		onMergeRL: mergeRL,
	}
}

// NodeIdentity implements core.Target.
func (dg *DiffGutter) NodeIdentity() string {
	return "diff-gutter"
}

// HandleEvent implements core.Target.
func (dg *DiffGutter) HandleEvent(evt core.Event) {}

// gutter constants.
const (
	gutterWidth          = 64.0
	gutterConnectorWidth = 24.0
	gutterButtonWidth    = 18.0
	lineH                = diffLineHeight
)

// Render returns the gutter UI node.
func (dg *DiffGutter) Render(props any) *ui.Node {
	res := dg.result.Get()
	if res == nil || len(res.Lines) == 0 {
		return ui.Row(
			ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(15, 23, 42)))),
			ui.ItemWidth(gutterWidth),
		)
	}

	off := dg.offset.Get()
	visibleCount := dg.viewport / int(lineH)
	if visibleCount < 1 {
		visibleCount = 1
	}

	maxOff := len(res.Lines) - visibleCount
	if maxOff < 0 {
		maxOff = 0
	}
	if off < 0 {
		off = 0
	}
	if off > maxOff {
		off = maxOff
	}

	start := off
	end := start + visibleCount
	if end > len(res.Lines) {
		end = len(res.Lines)
	}

	// Build children: one row per visible line.
	children := make([]any, 0, visibleCount+1)
	children = append(children, ui.ItemHeight(float64(dg.viewport)))

	for i := start; i < end; i++ {
		children = append(children, dg.renderGutterRow(res.Lines[i], i))
	}

	bg := ui.NewStyle(ui.Background(ui.RGB(15, 23, 42)))
	return ui.Col(
		append([]any{ui.WithStyle(bg), ui.ItemWidth(gutterWidth)}, children...)...,
	)
}

func (dg *DiffGutter) renderGutterRow(line DiffLine, rowIdx int) *ui.Node {
	connector := gutterConnector(line.Op)

	rowStyle := ui.NewStyle(
		ui.Background(ui.RGBA(15, 23, 42, 60)),
		ui.Foreground(ui.RGB(71, 85, 105)),
		ui.FontSize(11),
	)

	rowArgs := []any{
		ui.WithStyle(rowStyle),
		ui.ItemHeight(lineH),
		ui.Text(connector,
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(gutterConnectorColor(line.Op)),
				ui.FontSize(10),
			)),
			ui.ItemWidth(gutterConnectorWidth),
		),
	}

	// Merge buttons for changed lines.
	switch line.Op {
	case DiffModified:
		rowArgs = append(rowArgs,
			ui.Button("→",
				ui.WithStyle(ui.NewStyle(
					ui.Background(ui.RGB(37, 99, 235)),
					ui.Foreground(ui.RGB(219, 234, 254)),
					ui.FontSize(9),
				)),
				ui.OnClick(func() {
					if dg.onMergeLR != nil {
						dg.onMergeLR(rowIdx)
					}
				}),
				ui.ItemWidth(gutterButtonWidth),
			),
			ui.Button("←",
				ui.WithStyle(ui.NewStyle(
					ui.Background(ui.RGB(37, 99, 235)),
					ui.Foreground(ui.RGB(219, 234, 254)),
					ui.FontSize(9),
				)),
				ui.OnClick(func() {
					if dg.onMergeRL != nil {
						dg.onMergeRL(rowIdx)
					}
				}),
				ui.ItemWidth(gutterButtonWidth),
			),
		)
	case DiffRemoved:
		rowArgs = append(rowArgs,
			ui.Button("→",
				ui.WithStyle(ui.NewStyle(
					ui.Background(ui.RGB(37, 99, 235)),
					ui.Foreground(ui.RGB(219, 234, 254)),
					ui.FontSize(9),
				)),
				ui.OnClick(func() {
					if dg.onMergeLR != nil {
						dg.onMergeLR(rowIdx)
					}
				}),
				ui.ItemWidth(gutterButtonWidth),
			),
		)
	case DiffAdded:
		rowArgs = append(rowArgs,
			ui.Button("←",
				ui.WithStyle(ui.NewStyle(
					ui.Background(ui.RGB(37, 99, 235)),
					ui.Foreground(ui.RGB(219, 234, 254)),
					ui.FontSize(9),
				)),
				ui.OnClick(func() {
					if dg.onMergeRL != nil {
						dg.onMergeRL(rowIdx)
					}
				}),
				ui.ItemWidth(gutterButtonWidth),
			),
		)
	default:
	}

	return ui.Row(rowArgs...)
}

// gutterConnector returns a text glyph representing the connector for this op.
func gutterConnector(op DiffOp) string {
	switch op {
	case DiffRemoved:
		return "╌╌╌"
	case DiffAdded:
		return "╌╌╌"
	case DiffModified:
		return " ○ "
	case DiffHeader:
		return " ─ "
	default:
		return " │ "
	}
}

func gutterConnectorColor(op DiffOp) styles.Color {
	switch op {
	case DiffRemoved:
		return ui.RGB(239, 68, 68)
	case DiffAdded:
		return ui.RGB(34, 197, 94)
	case DiffModified:
		return ui.RGB(96, 165, 250)
	case DiffHeader:
		return ui.RGB(129, 140, 248)
	default:
		return ui.RGB(71, 85, 105)
	}
}
