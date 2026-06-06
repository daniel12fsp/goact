package app

import (
	"toolkit/core"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// MinimapTrack renders a right-hand bird's-eye view of all diff changes.
// It shows colored strips per line and a viewport indicator.
type MinimapTrack struct {
	result   *signal.Signal[*DiffResult]
	offset   *signal.Signal[int]
	viewport int
}

// NewMinimapTrack creates a new minimap component.
func NewMinimapTrack(
	result *signal.Signal[*DiffResult],
	offset *signal.Signal[int],
	viewportHeight int,
) *MinimapTrack {
	return &MinimapTrack{
		result:   result,
		offset:   offset,
		viewport: viewportHeight,
	}
}

// NodeIdentity implements core.Target.
func (mt *MinimapTrack) NodeIdentity() string {
	return "minimap-track"
}

// HandleEvent implements core.Target.
func (mt *MinimapTrack) HandleEvent(evt core.Event) {}

const (
	minimapWidth = 14.0
	minimapLineH = 2.0 // Each diff line = 2px strip
)

// Render returns the minimap UI node.
func (mt *MinimapTrack) Render(props any) *ui.Node {
	res := mt.result.Get()
	if res == nil || len(res.Lines) == 0 {
		return ui.Row(
			ui.WithStyle(ui.NewStyle(ui.Background(ui.RGB(2, 6, 23)))),
			ui.ItemWidth(minimapWidth),
		)
	}

	bg := ui.NewStyle(ui.Background(ui.RGB(2, 6, 23)))

	// Build a column of tiny colored rects, one per diff line.
	children := make([]any, 0, len(res.Lines)+1)
	children = append(children, ui.ItemHeight(float64(len(res.Lines))*minimapLineH))

	for i := range res.Lines {
		color := minimapColor(res.Lines[i].Op)
		children = append(children, ui.Rect(
			ui.WithStyle(ui.NewStyle(
				ui.Background(color),
			)),
			ui.ItemWidth(minimapWidth-2),
			ui.ItemHeight(minimapLineH),
		))
	}

	// Viewport indicator overlay.
	off := mt.offset.Get()
	lineH := 20.0
	visibleCount := mt.viewport / int(lineH)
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
	// Position indicator absolutely via top margin.
	indicator.Item = &ui.FlexItemProps{
		Height: indicatorHeight,
		Width:  minimapWidth - 2,
		Margin: [4]float64{indicatorTop, 0, 0, 0},
	}

	return ui.Stack(
		ui.WithStyle(bg),
		ui.ItemWidth(minimapWidth),
		ui.Col(children...),
		indicator,
	)
}

func minimapColor(op DiffOp) styles.Color {
	switch op {
	case DiffAdded:
		return ui.RGB(22, 101, 52) // green
	case DiffRemoved:
		return ui.RGB(127, 29, 29) // red
	case DiffModified:
		return ui.RGB(30, 58, 138) // blue
	case DiffHeader:
		return ui.RGB(49, 46, 129) // indigo
	default:
		return ui.RGB(30, 41, 59) // slate
	}
}
