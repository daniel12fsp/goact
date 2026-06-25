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

	lastTime int
	cached   *ui.Node
}

// NewDateTime creates a DateTime component.
func NewDateTime(datePickerSvc ...services.DatePickerService) *DateTime {
	var svc services.DatePickerService
	if len(datePickerSvc) > 0 {
		svc = datePickerSvc[0]
	}
	return &DateTime{
		Time:          signal.New("--:--"),
		DatePickerSvc: svc,
	}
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
			if err := d.DatePickerSvc.LaunchDatePicker(); err != nil {
				core.EmitError("datepicker launch", err)
			}
		}),
	}
	d.cached = ui.Row(opts,
		ui.Text(label, ui.WithStyle(dtTextStyle), ui.ItemHeight(16)),
	)
	return d.cached
}
