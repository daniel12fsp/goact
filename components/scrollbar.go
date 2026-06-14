package components

import (
	"toolkit/core"
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
	"toolkit/ui"
)

const (
	defaultScrollbarTrackWidth   = 10
	defaultScrollbarThumbWidth   = 6
	defaultScrollbarThumbMinSize = 24
	defaultScrollbarLineStep     = 3
)

// VerticalScrollbarStyles customizes scrollbar visual states. Nil fields use defaults.
type VerticalScrollbarStyles struct {
	Track *Style
	Thumb *Style
}

// VerticalScrollbarConfig describes a reusable vertical item scrollbar.
// Total and Visible are item counts, Offset is the first visible item index.
type VerticalScrollbarConfig struct {
	InstanceKey ui.InstanceKey
	Total       int
	Visible     int
	Offset      int
	Height      float64

	TrackWidth   float64
	ThumbWidth   float64
	MinThumbSize float64
	LineStep     int

	Style VerticalScrollbarStyles

	OnOffsetChange func(offset int)
}

// VerticalScrollbar renders a browser-like vertical scrollbar.
// It returns nil when content does not overflow.
func VerticalScrollbar(cfg VerticalScrollbarConfig) *ui.Node {
	cfg = normalizeVerticalScrollbarConfig(cfg)
	trackStyle, thumbStyle := resolveVerticalScrollbarStyles(cfg.Style)
	model := NewScrollModel(cfg.Total, cfg.Visible, cfg.Offset, cfg.LineStep)
	maxOffset := model.MaxOffset()
	if cfg.Total <= cfg.Visible || maxOffset <= 0 || cfg.Height <= 0 {
		return nil
	}

	currentOffset := model.Offset
	thumbHeight := scrollbarThumbHeight(cfg.Height, cfg.Visible, cfg.Total, cfg.MinThumbSize)
	thumbTravel := cfg.Height - thumbHeight
	thumbTop := 0.0
	if thumbTravel > 0 {
		thumbTop = thumbTravel * float64(currentOffset) / float64(maxOffset)
	}
	thumbBottom := cfg.Height - thumbTop - thumbHeight
	if thumbBottom < 0 {
		thumbBottom = 0
	}

	setOffset := func(next int) {
		events := model.SetOffset(next)
		if len(events) == 0 {
			return
		}
		currentOffset = model.Offset
		if cfg.OnOffsetChange != nil {
			cfg.OnOffsetChange(events[0].Offset)
		}
	}
	scrollUp := func() { setOffset(currentOffset - cfg.LineStep) }
	scrollDown := func() { setOffset(currentOffset + cfg.LineStep) }
	pageUp := func() { setOffset(currentOffset - cfg.Visible) }
	pageDown := func() { setOffset(currentOffset + cfg.Visible) }

	dragCarry := 0.0
	dragBy := func(dy float64) {
		if thumbTravel <= 0 {
			return
		}
		dragCarry += dy * float64(maxOffset) / thumbTravel
		delta := int(dragCarry)
		if delta == 0 {
			return
		}
		dragCarry -= float64(delta)
		before := currentOffset
		setOffset(currentOffset + delta)
		if currentOffset == before {
			dragCarry = 0
		}
	}

	children := make([]ui.NodeChild, 0, 3)
	if thumbTop > 0 {
		children = append(children, ui.Rect(
			ui.ItemWidth(cfg.TrackWidth),
			ui.ItemHeight(thumbTop),
			ui.OnClick(pageUp),
			ui.OnScrollUp(scrollUp),
			ui.OnScrollDown(scrollDown),
			ui.WithCursor(cursor.Pointer),
			ui.WithInstanceKey(cfg.InstanceKey+":track-before"),
		))
	}

	children = append(children, ui.Rect(
		ui.WithStyle(thumbStyle),
		ui.ItemWidth(cfg.ThumbWidth),
		ui.ItemHeight(thumbHeight),
		ui.OnClick(func() {}),
		ui.OnScrollUp(scrollUp),
		ui.OnScrollDown(scrollDown),
		ui.OnDrag(scrollbarDragHandler(dragBy)),
		ui.WithCursor(cursor.Pointer),
		ui.WithInstanceKey(cfg.InstanceKey+":thumb"),
	))

	if thumbBottom > 0 {
		children = append(children, ui.Rect(
			ui.ItemWidth(cfg.TrackWidth),
			ui.ItemHeight(thumbBottom),
			ui.OnClick(pageDown),
			ui.OnScrollUp(scrollUp),
			ui.OnScrollDown(scrollDown),
			ui.WithCursor(cursor.Pointer),
			ui.WithInstanceKey(cfg.InstanceKey+":track-after"),
		))
	}

	return ui.Col([]ui.Option{
		ui.WithStyle(trackStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.ItemWidth(cfg.TrackWidth),
		ui.ItemHeight(cfg.Height),
		ui.OnScrollUp(scrollUp),
		ui.OnScrollDown(scrollDown),
		ui.WithInstanceKey(cfg.InstanceKey),
	}, children...)
}

func normalizeVerticalScrollbarConfig(cfg VerticalScrollbarConfig) VerticalScrollbarConfig {
	if cfg.InstanceKey == "" {
		cfg.InstanceKey = "vertical-scrollbar"
	}
	if cfg.Visible < 1 {
		cfg.Visible = 1
	}
	if cfg.TrackWidth <= 0 {
		cfg.TrackWidth = defaultScrollbarTrackWidth
	}
	if cfg.ThumbWidth <= 0 {
		cfg.ThumbWidth = defaultScrollbarThumbWidth
	}
	if cfg.MinThumbSize <= 0 {
		cfg.MinThumbSize = defaultScrollbarThumbMinSize
	}
	if cfg.LineStep <= 0 {
		cfg.LineStep = defaultScrollbarLineStep
	}
	return cfg
}

func scrollbarThumbHeight(height float64, visible, total int, minThumb float64) float64 {
	if height <= 0 || total <= 0 || visible <= 0 {
		return 0
	}
	thumb := height * float64(visible) / float64(total)
	if thumb < minThumb {
		thumb = minThumb
	}
	if thumb > height {
		thumb = height
	}
	return thumb
}

func resolveVerticalScrollbarStyles(custom VerticalScrollbarStyles) (track, thumb styles.Descriptor) {
	trackDefault := ui.NewStyle(
		ui.Background(ui.RGBA(15, 18, 27, 210)),
		ui.Border(ui.RGBA(71, 85, 105, 90), 1),
		ui.Radius(5),
	)
	thumbDefault := ui.NewStyle(
		ui.Background(ui.RGBA(100, 116, 139, 230)),
		ui.Border(ui.RGBA(148, 163, 184, 240), 1),
		ui.Radius(4),
	)
	return resolveStyle(trackDefault, custom.Track), resolveStyle(thumbDefault, custom.Thumb)
}

func scrollbarDragHandler(dragBy func(float64)) ui.EventHandler {
	return func(event render.Event) {
		ce, ok := event.(core.Event)
		if !ok {
			return
		}
		data, ok := ce.Data.(core.DragEventData)
		if !ok {
			return
		}
		dragBy(data.DY)
	}
}
