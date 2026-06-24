package app

import (
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// DateTime renders the current time from a signal.
type DateTime struct {
	Time *signal.Signal[string]
}

// NewDateTime creates a DateTime component.
func NewDateTime() *DateTime {
	return &DateTime{
		Time: signal.New("--:--"),
	}
}

// Render returns the datetime render tree.
func (d *DateTime) Render(_ interface{}) *ui.Node {
	label := d.Time.Get()
	return ui.Row([]ui.Option{
		ui.WithStyle(dtSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:datetime"),
	},
		ui.Text(label, ui.WithStyle(dtTextStyle), ui.ItemHeight(16)),
	)
}
