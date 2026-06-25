package components

import (
	"fmt"
	"time"

	"toolkit/core"
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/styles"
	"toolkit/ui"
)

const (
	datePickerDefaultWidth  = 320.0
	datePickerDefaultHeight = 324.0
	datePickerHeaderHeight  = 40.0
	datePickerWeekdayHeight = 24.0
	datePickerDaySize       = 36.0
	datePickerGap           = 6.0
)

// DatePickerStyles customizes datepicker visual states. Nil fields use defaults.
type DatePickerStyles struct {
	Container *Style
	Header    *Style
	Month     *Style
	NavButton *Style
	Weekday   *Style
	Day       *Style
	MutedDay  *Style
	Today     *Style
	Selected  *Style
	Focused   *Style
	Disabled  *Style
}

// DatePickerConfig describes a reusable single-date calendar picker.
type DatePickerConfig struct {
	InstanceKey ui.InstanceKey
	Selected    time.Time
	Focused     time.Time
	ViewMonth   time.Time
	Today       time.Time
	MinDate     time.Time
	MaxDate     time.Time

	DisabledDate func(time.Time) bool

	OnSelect            func(time.Time)
	OnFocusedDateChange func(time.Time)
	OnViewMonthChange   func(time.Time)
	OnClose             func()

	Style   DatePickerStyles
	Options []ui.Option
}

// DatePicker renders a calendar popup body with month navigation, date
// selection, disabled-date handling, and keyboard navigation.
func DatePicker(cfg DatePickerConfig) *ui.Node {
	if cfg.InstanceKey == "" {
		cfg.InstanceKey = "datepicker"
	}
	model := resolveDatePickerModel(cfg)
	resolved := resolveDatePickerStyles(cfg.Style)

	children := make([]ui.NodeChild, 0, 8)
	children = append(children,
		renderDatePickerHeader(cfg, model, resolved),
		renderDatePickerWeekdays(cfg.InstanceKey, resolved),
	)
	children = append(children, renderDatePickerWeeks(cfg, model, resolved)...)

	opts := append([]ui.Option{}, cfg.Options...)
	opts = append(opts,
		ui.WithInstanceKey(cfg.InstanceKey),
		ui.ItemWidth(datePickerDefaultWidth),
		ui.ItemHeight(datePickerDefaultHeight),
		ui.WithStyle(resolved.Container),
		ui.WithFocused(resolved.Focused),
		ui.WithFocusVisible(resolved.Focused),
		ui.WithTabIndex(0),
		ui.WithAutoFocus(),
		ui.OnKeyDown(datePickerKeyHandler(cfg, model)),
	)

	return ui.Col(opts, children...)
}

type datePickerModel struct {
	selected  time.Time
	focused   time.Time
	viewMonth time.Time
	today     time.Time
}

type datePickerCell struct {
	Date           time.Time
	InCurrentMonth bool
	Disabled       bool
	Today          bool
	Selected       bool
	Focused        bool
}

func resolveDatePickerModel(cfg DatePickerConfig) datePickerModel {
	today := normalizeDate(cfg.Today)
	if today.IsZero() {
		today = normalizeDate(time.Now())
	}
	selected := normalizeDate(cfg.Selected)
	focused := normalizeDate(cfg.Focused)
	if focused.IsZero() {
		focused = selected
	}
	if focused.IsZero() {
		focused = today
	}
	viewMonth := firstOfMonth(cfg.ViewMonth)
	if viewMonth.IsZero() {
		viewMonth = firstOfMonth(selected)
	}
	if viewMonth.IsZero() {
		viewMonth = firstOfMonth(focused)
	}
	return datePickerModel{selected: selected, focused: focused, viewMonth: viewMonth, today: today}
}

func renderDatePickerHeader(cfg DatePickerConfig, model datePickerModel, resolved resolvedDatePickerStyles) *ui.Node {
	return ui.Row([]ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:header", cfg.InstanceKey))),
		ui.ItemHeight(datePickerHeaderHeight),
		ui.WithStyle(resolved.Header),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifySpaceBetween),
	},
		datePickerNavButton(cfg.InstanceKey, "prev", "<", func() {
			changeDatePickerMonth(cfg, model.viewMonth.AddDate(0, -1, 0))
		}, resolved),
		ui.Text(model.viewMonth.Format("January 2006"),
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:month", cfg.InstanceKey))),
			ui.WithStyle(resolved.Month),
			ui.ItemHeight(20),
		),
		datePickerNavButton(cfg.InstanceKey, "next", ">", func() {
			changeDatePickerMonth(cfg, model.viewMonth.AddDate(0, 1, 0))
		}, resolved),
	)
}

func datePickerNavButton(root ui.InstanceKey, suffix, label string, onClick func(), resolved resolvedDatePickerStyles) *ui.Node {
	return ui.Button(label,
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:%s", root, suffix))),
		ui.ItemWidth(36),
		ui.ItemHeight(28),
		ui.WithStyle(resolved.NavButton),
		ui.WithHover(ui.Extend(resolved.NavButton, ui.Background(ui.RGB(51, 65, 85)))),
		ui.WithPressed(ui.Extend(resolved.NavButton, ui.Background(ui.RGB(30, 41, 59)))),
		ui.WithFocused(resolved.Focused),
		ui.WithFocusVisible(resolved.Focused),
		ui.WithCursor(cursor.Hand),
		ui.OnClick(onClick),
		ui.TextAlign(int(core.InputAlignCenter)),
	)
}

func renderDatePickerWeekdays(root ui.InstanceKey, resolved resolvedDatePickerStyles) *ui.Node {
	labels := []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
	children := make([]ui.NodeChild, 0, len(labels))
	for i, label := range labels {
		children = append(children, ui.Text(label,
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:weekday:%d", root, i))),
			ui.WithStyle(resolved.Weekday),
			ui.ItemWidth(datePickerDaySize),
			ui.ItemHeight(datePickerWeekdayHeight),
		))
	}
	return ui.Row([]ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:weekdays", root))),
		ui.ItemHeight(datePickerWeekdayHeight),
		ui.Gap(datePickerGap),
		ui.AlignItems(flex.AlignItemsCenter),
	}, children...)
}

func renderDatePickerWeeks(cfg DatePickerConfig, model datePickerModel, resolved resolvedDatePickerStyles) []ui.NodeChild {
	cells := datePickerCells(cfg, model)
	weeks := make([]ui.NodeChild, 0, 6)
	for week := 0; week < 6; week++ {
		children := make([]ui.NodeChild, 0, 7)
		for day := 0; day < 7; day++ {
			cell := cells[week*7+day]
			children = append(children, renderDatePickerDay(cfg, cell, resolved))
		}
		weeks = append(weeks, ui.Row([]ui.Option{
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:week:%d", cfg.InstanceKey, week))),
			ui.ItemHeight(datePickerDaySize),
			ui.Gap(datePickerGap),
			ui.AlignItems(flex.AlignItemsCenter),
		}, children...))
	}
	return weeks
}

func renderDatePickerDay(cfg DatePickerConfig, cell datePickerCell, resolved resolvedDatePickerStyles) *ui.Node {
	style := resolved.Day
	if !cell.InCurrentMonth {
		style = resolved.MutedDay
	}
	if cell.Today {
		style = resolved.Today
	}
	if cell.Focused {
		style = resolved.Focused
	}
	if cell.Selected {
		style = resolved.Selected
	}
	if cell.Disabled {
		style = resolved.Disabled
	}

	opts := []ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:day:%s", cfg.InstanceKey, cell.Date.Format("2006-01-02")))),
		ui.ItemWidth(datePickerDaySize),
		ui.ItemHeight(datePickerDaySize),
		ui.WithStyle(style),
		ui.WithHover(ui.Extend(style, ui.Background(ui.RGB(51, 65, 85)))),
		ui.WithPressed(ui.Extend(style, ui.Background(ui.RGB(30, 41, 59)))),
		ui.TextAlign(int(core.InputAlignCenter)),
	}
	if !cell.Disabled {
		date := cell.Date
		opts = append(opts, ui.WithCursor(cursor.Hand), ui.OnClick(func() {
			if cfg.OnSelect != nil {
				cfg.OnSelect(date)
			}
		}))
	}
	return ui.Button(fmt.Sprintf("%d", cell.Date.Day()), opts...)
}

func datePickerKeyHandler(cfg DatePickerConfig, model datePickerModel) ui.EventHandler {
	return func(event render.Event) {
		ce, ok := event.(core.Event)
		if !ok || ce.Type != core.EventKeyDown {
			return
		}
		data, ok := ce.Data.(core.KeyEventData)
		if !ok {
			return
		}

		switch data.Key {
		case "ArrowLeft":
			changeDatePickerFocus(cfg, model, model.focused.AddDate(0, 0, -1))
		case "ArrowRight":
			changeDatePickerFocus(cfg, model, model.focused.AddDate(0, 0, 1))
		case "ArrowUp":
			changeDatePickerFocus(cfg, model, model.focused.AddDate(0, 0, -7))
		case "ArrowDown":
			changeDatePickerFocus(cfg, model, model.focused.AddDate(0, 0, 7))
		case "PageUp":
			changeDatePickerMonth(cfg, model.viewMonth.AddDate(0, -1, 0))
		case "PageDown":
			changeDatePickerMonth(cfg, model.viewMonth.AddDate(0, 1, 0))
		case "Enter":
			if !datePickerDateDisabled(cfg, model.focused, model.viewMonth) && cfg.OnSelect != nil {
				cfg.OnSelect(model.focused)
			}
		case "Escape":
			if cfg.OnClose != nil {
				cfg.OnClose()
			}
		}
	}
}

func changeDatePickerFocus(cfg DatePickerConfig, model datePickerModel, next time.Time) {
	next = normalizeDate(next)
	if cfg.OnFocusedDateChange != nil {
		cfg.OnFocusedDateChange(next)
	}
	if !sameMonth(next, model.viewMonth) {
		changeDatePickerMonth(cfg, firstOfMonth(next))
	}
}

func changeDatePickerMonth(cfg DatePickerConfig, next time.Time) {
	if cfg.OnViewMonthChange != nil {
		cfg.OnViewMonthChange(firstOfMonth(next))
	}
}

func datePickerCells(cfg DatePickerConfig, model datePickerModel) []datePickerCell {
	start := datePickerGridStart(model.viewMonth)
	cells := make([]datePickerCell, 42)
	for i := range cells {
		date := start.AddDate(0, 0, i)
		cells[i] = datePickerCell{
			Date:           date,
			InCurrentMonth: sameMonth(date, model.viewMonth),
			Disabled:       datePickerDateDisabled(cfg, date, model.viewMonth),
			Today:          sameDate(date, model.today),
			Selected:       sameDate(date, model.selected),
			Focused:        sameDate(date, model.focused),
		}
	}
	return cells
}

func datePickerDateDisabled(cfg DatePickerConfig, date, viewMonth time.Time) bool {
	date = normalizeDate(date)
	if !sameMonth(date, viewMonth) {
		return true
	}
	if minDate := normalizeDate(cfg.MinDate); !minDate.IsZero() && date.Before(minDate) {
		return true
	}
	if maxDate := normalizeDate(cfg.MaxDate); !maxDate.IsZero() && date.After(maxDate) {
		return true
	}
	if cfg.DisabledDate != nil && cfg.DisabledDate(date) {
		return true
	}
	return false
}

func datePickerGridStart(viewMonth time.Time) time.Time {
	first := firstOfMonth(viewMonth)
	mondayOffset := (int(first.Weekday()) + 6) % 7
	return first.AddDate(0, 0, -mondayOffset)
}

func normalizeDate(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func firstOfMonth(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func sameDate(a, b time.Time) bool {
	a = normalizeDate(a)
	b = normalizeDate(b)
	return !a.IsZero() && !b.IsZero() && a.Equal(b)
}

func sameMonth(a, b time.Time) bool {
	a = firstOfMonth(a)
	b = firstOfMonth(b)
	return !a.IsZero() && !b.IsZero() && a.Equal(b)
}

type resolvedDatePickerStyles struct {
	Container styles.Descriptor
	Header    styles.Descriptor
	Month     styles.Descriptor
	NavButton styles.Descriptor
	Weekday   styles.Descriptor
	Day       styles.Descriptor
	MutedDay  styles.Descriptor
	Today     styles.Descriptor
	Selected  styles.Descriptor
	Focused   styles.Descriptor
	Disabled  styles.Descriptor
}

func resolveDatePickerStyles(custom DatePickerStyles) resolvedDatePickerStyles {
	defaults := defaultDatePickerStyles()
	return resolvedDatePickerStyles{
		Container: resolveStyle(defaults.Container, custom.Container),
		Header:    resolveStyle(defaults.Header, custom.Header),
		Month:     resolveStyle(defaults.Month, custom.Month),
		NavButton: resolveStyle(defaults.NavButton, custom.NavButton),
		Weekday:   resolveStyle(defaults.Weekday, custom.Weekday),
		Day:       resolveStyle(defaults.Day, custom.Day),
		MutedDay:  resolveStyle(defaults.MutedDay, custom.MutedDay),
		Today:     resolveStyle(defaults.Today, custom.Today),
		Selected:  resolveStyle(defaults.Selected, custom.Selected),
		Focused:   resolveStyle(defaults.Focused, custom.Focused),
		Disabled:  resolveStyle(defaults.Disabled, custom.Disabled),
	}
}

func defaultDatePickerStyles() resolvedDatePickerStyles {
	baseDay := ui.NewStyle(
		ui.Background(ui.RGB(15, 23, 42)),
		ui.Foreground(ui.RGB(226, 232, 240)),
		ui.Border(ui.RGBA(100, 116, 139, 90), 1),
		ui.Radius(6),
		ui.FontSize(12),
	)
	return resolvedDatePickerStyles{
		Container: ui.NewStyle(
			ui.Background(ui.RGB(2, 6, 23)),
			ui.Border(ui.RGBA(148, 163, 184, 140), 1),
			ui.Radius(10),
			ui.Padding(12),
			ui.Shadow(0, 8, 28, ui.RGBA(0, 0, 0, 180)),
		),
		Header: ui.NewStyle(ui.Background(ui.RGBA(0, 0, 0, 0))),
		Month: ui.NewStyle(
			ui.Foreground(ui.RGB(248, 250, 252)),
			ui.FontSize(14),
			ui.Bold,
		),
		NavButton: ui.NewStyle(
			ui.Background(ui.RGB(30, 41, 59)),
			ui.Foreground(ui.RGB(226, 232, 240)),
			ui.Border(ui.RGBA(148, 163, 184, 100), 1),
			ui.Radius(6),
			ui.FontSize(16),
		),
		Weekday: ui.NewStyle(
			ui.Foreground(ui.RGB(148, 163, 184)),
			ui.FontSize(11),
			ui.Bold,
		),
		Day:      baseDay,
		MutedDay: ui.Extend(baseDay, ui.Foreground(ui.RGBA(100, 116, 139, 180))),
		Today: ui.Extend(baseDay,
			ui.Border(ui.RGB(45, 212, 191), 1),
			ui.Foreground(ui.RGB(153, 246, 228)),
		),
		Selected: ui.Extend(baseDay,
			ui.Background(ui.RGB(20, 184, 166)),
			ui.Foreground(ui.RGB(2, 6, 23)),
			ui.Border(ui.RGB(94, 234, 212), 1),
		),
		Focused: ui.Extend(baseDay,
			ui.Border(ui.RGB(96, 165, 250), 2),
		),
		Disabled: ui.Extend(baseDay,
			ui.Background(ui.RGB(15, 23, 42)),
			ui.Foreground(ui.RGBA(71, 85, 105, 180)),
			ui.Border(ui.RGBA(51, 65, 85, 80), 1),
		),
	}
}
