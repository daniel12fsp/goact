package app

import (
	"toolkit/render"
	"toolkit/ui"
)

var dtStyle = ui.NewStyle(
	ui.Background(ui.RGB(30, 30, 30)),
	ui.Foreground(ui.RGB(220, 220, 220)),
)

type DatetimeSegment struct {
	timeStr string
}

func NewDatetimeSegment() *DatetimeSegment {
	return &DatetimeSegment{}
}

func (s *DatetimeSegment) Update(timeStr string) {
	s.timeStr = timeStr
}

func (s *DatetimeSegment) TimeStr() string { return s.timeStr }

func (s *DatetimeSegment) renderNode() *ui.Node {
	textNode := ui.Text(s.timeStr, ui.WithStyle(dtStyle))
	return ui.View([]any{textNode})
}

func (s *DatetimeSegment) Render() *render.RenderNode {
	tree := ui.Convert(s.renderNode())
	return &tree.Root
}
