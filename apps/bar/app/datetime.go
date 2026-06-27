package app

import (
	"toolkit/apps/bar/app/services"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// DateTime renders the current time from a signal.
type DateTime struct {
	Time          *signal.Signal[string]
	DatePickerSvc services.DatePickerService

	monitorFilter string
	monitorLookup func(monitorID string) (x, y, w, h int)

	lastTime int
	cached   *ui.Node
}

// MonitorGeomFunc returns the geometry for a given monitor ID.
type MonitorGeomFunc func(monitorID string) (x, y, w, h int)

// NewDateTime creates a DateTime component.
func NewDateTime(datePickerSvc services.DatePickerService, monitorLookup MonitorGeomFunc) *DateTime {
	return &DateTime{
		Time:          signal.New("--:--"),
		DatePickerSvc: datePickerSvc,
		monitorLookup: monitorLookup,
	}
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
			if d.DatePickerSvc == nil {
				return
			}
			mx, my, mw, mh := 0, 0, 0, 0
			if d.monitorLookup != nil {
				mx, my, mw, mh = d.monitorLookup(d.monitorFilter)
			}
			if err := d.DatePickerSvc.LaunchDatePicker(mx, my, mw, mh); err != nil {
				core.EmitError("datepicker launch", err)
			}
		}),
	}
	d.cached = ui.Row(opts,
		ui.Text(label, ui.WithStyle(dtTextStyle), ui.ItemHeight(16)),
	)
	return d.cached
}
