package app

import (
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// DateTime renders the current time from a signal.
type DateTime struct {
	Time   *signal.Signal[string]
	onOpen func(monitorID string)

	monitorFilter string
	lastTime      int
	cached        *ui.Node
}

// NewDateTime creates a DateTime component. Wire onOpen to surface the
// datepicker popup.
func NewDateTime() *DateTime {
	return &DateTime{Time: signal.New("--:--")}
}

// SetMonitorFilter restricts the datepicker launch to the given monitor.
func (d *DateTime) SetMonitorFilter(monitorID string) {
	d.monitorFilter = monitorID
}

// Render returns the datetime render tree.
func (d *DateTime) Render(_ interface{}) *ui.Node {
	if d.Time.Generation() == d.lastTime && d.cached != nil {
		return d.cached
	}
	d.lastTime = d.Time.Generation()

	label := d.Time.Get()
	opts := []ui.Option{
		ui.WithStyle(dtSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:datetime"),
		ui.OnClick(func() {
			if d.onOpen != nil {
				d.onOpen(d.monitorFilter)
			}
		}),
	}
	d.cached = ui.Row(opts,
		ui.Text(label, ui.WithStyle(dtTextStyle), ui.ItemHeight(16)),
	)
	return d.cached
}
