package app

import (
	"toolkit/core"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// DiffGutter renders the center column between the two diff panes.
// Shows visual connectors and merge buttons on the selected chunk.
type DiffGutter struct {
	result    *signal.Signal[*DiffResult]
	offset    *signal.Signal[int]
	viewport  int
	state     *DiffState
	onMergeLR func()
	onMergeRL func()
}

// NewDiffGutter creates a new gutter component.
func NewDiffGutter(
	result *signal.Signal[*DiffResult],
	offset *signal.Signal[int],
	viewportHeight int,
	state *DiffState,
	mergeLR func(),
	mergeRL func(),
) *DiffGutter {
	return &DiffGutter{
		result:    result,
		offset:    offset,
		viewport:  viewportHeight,
		state:     state,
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

	// Reactive reads.
	_ = dg.state.ChunksVersion().Get()
	_ = dg.state.SelectedVersion().Get()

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

	inSelectedChunk := dg.selectedLines(res.Lines)

	children := make([]any, 0, visibleCount+1)
	children = append(children, ui.ItemHeight(float64(dg.viewport)))

	for i := start; i < end; i++ {
		children = append(children, dg.renderGutterRow(res.Lines[i], inSelectedChunk[i]))
	}

	bg := ui.NewStyle(ui.Background(ui.RGB(15, 23, 42)))
	return ui.Col(
		append([]any{ui.WithStyle(bg), ui.ItemWidth(gutterWidth)}, children...)...,
	)
}

func (dg *DiffGutter) selectedLines(lines []DiffLine) []bool {
	selected := make([]bool, len(lines))
	chunks := dg.state.GetChunks()
	idx := dg.state.GetSelectedChunk()
	if idx < 0 || idx >= len(chunks) {
		return selected
	}
	chunk := chunks[idx]
	for i := chunk.StartLine; i < chunk.EndLine && i < len(lines); i++ {
		selected[i] = true
	}
	return selected
}

func (dg *DiffGutter) renderGutterRow(line DiffLine, inSelectedChunk bool) *ui.Node {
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

	if inSelectedChunk {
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
							dg.onMergeLR()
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
							dg.onMergeRL()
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
							dg.onMergeLR()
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
							dg.onMergeRL()
						}
					}),
					ui.ItemWidth(gutterButtonWidth),
				),
			)
		default:
		}
	}

	return ui.Row(rowArgs...)
}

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
