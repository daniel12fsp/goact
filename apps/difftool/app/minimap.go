package app

import (
	"toolkit/core"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// MinimapTrack renders a right-hand bird's-eye view of all diff changes
// with a scrollbar and selected chunk highlight.
type MinimapTrack struct {
	result   *signal.Signal[*DiffResult]
	offset   *signal.Signal[int]
	viewport int
	state    *DiffState
}

// NewMinimapTrack creates a new minimap component.
func NewMinimapTrack(
	result *signal.Signal[*DiffResult],
	offset *signal.Signal[int],
	viewportHeight int,
	state *DiffState,
) *MinimapTrack {
	return &MinimapTrack{
		result:   result,
		offset:   offset,
		viewport: viewportHeight,
		state:    state,
	}
}

// NodeIdentity implements core.Target.
func (mt *MinimapTrack) NodeIdentity() string {
	return "minimap-track"
}

// HandleEvent implements core.Target.
func (mt *MinimapTrack) HandleEvent(evt core.Event) {}

const (
	minimapWidth     = 14.0
	scrollbarWidth   = 8.0
	minimapLineH     = 2.0
	rightColumnWidth = 14.0
)

// Render returns the minimap + scrollbar UI node.
func (mt *MinimapTrack) Render(props any) *ui.Node {
	res := mt.result.Get()
	// Reactive reads.
	_ = mt.state.ChunksVersion().Get()
	_ = mt.state.SelectedVersion().Get()

	bg := ui.NewStyle(ui.Background(ui.RGB(2, 6, 23)))

	if res == nil || len(res.Lines) == 0 {
		return ui.Col(
			ui.WithStyle(bg),
			ui.ItemWidth(rightColumnWidth),
		)
	}

	lines := res.Lines
	totalLines := len(lines)
	inChunk := mt.selectedLines(lines)

	// Colored strips.
	children := make([]any, 0, totalLines+1)
	children = append(children, ui.ItemHeight(float64(totalLines)*minimapLineH))

	for i, line := range lines {
		color := minimapColor(line.Op)
		if inChunk[i] {
			cr, cg, cb, ca := color.RGBA()
			r := int(cr) + 60
			g := int(cg) + 60
			b := int(cb) + 60
			if r > 255 {
				r = 255
			}
			if g > 255 {
				g = 255
			}
			if b > 255 {
				b = 255
			}
			color = ui.RGBA(uint8(r), uint8(g), uint8(b), ca)
		}
		children = append(children, ui.Rect(
			ui.WithStyle(ui.NewStyle(ui.Background(color))),
			ui.ItemWidth(minimapWidth-2),
			ui.ItemHeight(minimapLineH),
		))
	}

	// Viewport indicator.
	off := mt.offset.Get()
	visibleCount := mt.viewport / int(diffLineHeight)
	if visibleCount < 1 {
		visibleCount = 1
	}
	if off < 0 {
		off = 0
	}

	indicatorTop := float64(off) * minimapLineH
	indicatorHeight := float64(visibleCount) * minimapLineH

	indicator := ui.Rect(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGBA(255, 255, 255, 30)),
			ui.Border(ui.RGBA(255, 255, 255, 50), 1),
		)),
		ui.ItemWidth(minimapWidth-2),
		ui.ItemHeight(indicatorHeight),
	)
	indicator.Item = &ui.FlexItemProps{
		Height: indicatorHeight,
		Width:  minimapWidth - 2,
		Margin: [4]float64{indicatorTop, 0, 0, 0},
	}

	minimapNode := ui.Stack(
		ui.WithStyle(bg),
		ui.ItemWidth(minimapWidth),
		ui.Col(children...),
		indicator,
	)

	scrollbarNode := mt.renderScrollbar(totalLines)

	return ui.Col(
		ui.WithStyle(bg),
		ui.ItemWidth(rightColumnWidth),
		minimapNode,
		scrollbarNode,
	)
}

func (mt *MinimapTrack) renderScrollbar(totalLines int) *ui.Node {
	off := mt.offset.Get()
	visibleCount := mt.viewport / int(diffLineHeight)
	if visibleCount < 1 {
		visibleCount = 1
	}
	maxOff := totalLines - visibleCount
	if maxOff < 0 {
		maxOff = 0
	}

	minimapHeight := float64(totalLines) * minimapLineH
	scrollbarH := float64(mt.viewport) - minimapHeight
	if scrollbarH < 20 {
		scrollbarH = 20
	}

	thumbRatio := float64(visibleCount) / float64(totalLines)
	if thumbRatio > 1 {
		thumbRatio = 1
	}
	thumbH := scrollbarH * thumbRatio
	if thumbH < 8 {
		thumbH = 8
	}

	var thumbTop float64
	if maxOff > 0 {
		thumbTop = (scrollbarH - thumbH) * float64(off) / float64(maxOff)
	}

	track := ui.Rect(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGBA(30, 41, 59, 180)),
		)),
		ui.ItemWidth(scrollbarWidth),
		ui.ItemHeight(scrollbarH),
	)

	thumb := ui.Rect(
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGBA(100, 116, 139, 200)),
			ui.Border(ui.RGBA(148, 163, 184, 100), 1),
		)),
		ui.ItemWidth(scrollbarWidth-2),
		ui.ItemHeight(thumbH),
	)
	thumb.Item = &ui.FlexItemProps{
		Height: thumbH,
		Width:  scrollbarWidth - 2,
		Margin: [4]float64{thumbTop, 0, 0, 0},
	}

	return ui.Stack(
		ui.ItemWidth(scrollbarWidth),
		ui.ItemHeight(scrollbarH),
		track,
		thumb,
	)
}

func (mt *MinimapTrack) selectedLines(lines []DiffLine) []bool {
	selected := make([]bool, len(lines))
	chunks := mt.state.GetChunks()
	idx := mt.state.GetSelectedChunk()
	if idx < 0 || idx >= len(chunks) {
		return selected
	}
	chunk := chunks[idx]
	for i := chunk.StartLine; i < chunk.EndLine && i < len(lines); i++ {
		selected[i] = true
	}
	return selected
}

func minimapColor(op DiffOp) styles.Color {
	switch op {
	case DiffAdded:
		return ui.RGB(22, 101, 52)
	case DiffRemoved:
		return ui.RGB(127, 29, 29)
	case DiffModified:
		return ui.RGB(30, 58, 138)
	case DiffHeader:
		return ui.RGB(49, 46, 129)
	default:
		return ui.RGB(30, 41, 59)
	}
}
