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
	datePickerDefaultWidth         = 332.0
	datePickerDefaultHeight        = 398.0
	datePickerContentWidth         = 330.0
	datePickerGridWidth            = 330.0
	datePickerGridContentWidth     = 330.0
	datePickerGridHeight           = 292.0
	datePickerHeaderHeight         = 56.0
	datePickerHeaderNavButtonWidth = 36.0
	datePickerHeaderTitleWidth     = datePickerContentWidth - datePickerHeaderNavButtonWidth*2
	datePickerWeekdayHeight        = 30.0
	datePickerDaySize              = 42.0
	datePickerColumnGap            = 6.0
	datePickerRowGap               = 8.0
	datePickerSectionGap           = 10.0

	// Event indicator (color dots) sizing on day cells.
	datePickerDotSize        = 4.0
	datePickerDotStripHeight = 6.0
	datePickerDotGap         = 2.0
	datePickerMaxDots        = 3
)

// DatePickerStyles customizes datepicker visual states. Nil fields use defaults.
type DatePickerStyles struct {
	Container        *Style
	ContainerFocused *Style
	Header           *Style
	Month            *Style
	NavButton        *Style
	Weekday          *Style
	Grid             *Style
	Day              *Style
	MutedDay         *Style
	Today            *Style
	Selected         *Style
	Focused          *Style
	Disabled         *Style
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

	// Events maps a normalized (midnight) date to the event colors rendered as
	// small dots beneath that day's number. A date absent from the map (or with
	// no colors) renders no indicator — the common no-event case keeps the
	// plain day cell unchanged.
	Events map[time.Time][]styles.Color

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

	weekCount := datePickerWeekCount(model.viewMonth)
	children := []ui.NodeChild{
		renderDatePickerHeader(cfg, model, resolved),
		renderDatePickerWeekdays(cfg.InstanceKey, resolved),
		renderDatePickerGrid(cfg, model, resolved, weekCount),
	}

	opts := append([]ui.Option{}, cfg.Options...)
	opts = append(opts,
		ui.WithInstanceKey(cfg.InstanceKey),
		ui.ItemWidth(datePickerDefaultWidth),
		ui.ItemHeight(datePickerHeightForWeeks(weekCount)),
		ui.WithStyle(resolved.Container),
		ui.Gap(datePickerSectionGap),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.WithFocused(resolved.ContainerFocused),
		ui.WithFocusVisible(resolved.ContainerFocused),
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
	viewMonth := model.viewMonth
	changeMonth := func(delta int) {
		viewMonth = firstOfMonth(viewMonth.AddDate(0, delta, 0))
		changeDatePickerMonth(cfg, viewMonth)
	}

	return ui.Row([]ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:header", cfg.InstanceKey))),
		ui.ItemWidth(datePickerContentWidth),
		ui.ItemHeight(datePickerHeaderHeight),
		ui.WithStyle(resolved.Header),
		ui.AlignItems(flex.AlignItemsCenter),
	},
		datePickerNavButton(cfg.InstanceKey, "prev", "<", func() {
			changeMonth(-1)
		}, resolved),
		ui.Row([]ui.Option{
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:month-wrap", cfg.InstanceKey))),
			ui.ItemWidth(datePickerHeaderTitleWidth),
			ui.ItemHeight(datePickerHeaderHeight),
			ui.WithStyle(resolved.Header),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
		},
			ui.Text(model.viewMonth.Format("January 2006"),
				ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:month", cfg.InstanceKey))),
				ui.WithStyle(resolved.Month),
				ui.ItemHeight(20),
			),
		),
		datePickerNavButton(cfg.InstanceKey, "next", ">", func() {
			changeMonth(1)
		}, resolved),
	)
}

func datePickerNavButton(root ui.InstanceKey, suffix, label string, onClick func(), resolved resolvedDatePickerStyles) *ui.Node {
	return ui.Button(label,
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:%s", root, suffix))),
		ui.ItemWidth(datePickerHeaderNavButtonWidth),
		ui.ItemHeight(36),
		ui.WithStyle(resolved.NavButton),
		ui.WithHover(ui.Extend(resolved.NavButton,
			ui.Gradient(ui.RGBA(75, 91, 110, 230), ui.RGBA(18, 27, 39, 230)),
			ui.Border(ui.RGBA(184, 209, 232, 150), 1),
		)),
		ui.WithPressed(ui.Extend(resolved.NavButton,
			ui.Gradient(ui.RGBA(14, 22, 34, 240), ui.RGBA(51, 65, 85, 230)),
		)),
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
		ui.ItemWidth(datePickerGridContentWidth),
		ui.ItemHeight(datePickerWeekdayHeight),
		ui.WithStyle(resolved.Grid),
		ui.Gap(datePickerColumnGap),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
	}, children...)
}

func renderDatePickerGrid(cfg DatePickerConfig, model datePickerModel, resolved resolvedDatePickerStyles, weekCount int) *ui.Node {
	return ui.Col([]ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:grid", cfg.InstanceKey))),
		ui.ItemWidth(datePickerGridWidth),
		ui.ItemHeight(datePickerGridHeightForWeeks(weekCount)),
		ui.WithStyle(resolved.Grid),
		ui.Gap(datePickerRowGap),
	}, renderDatePickerWeeks(cfg, model, resolved, weekCount)...)
}

func renderDatePickerWeeks(cfg DatePickerConfig, model datePickerModel, resolved resolvedDatePickerStyles, weekCount int) []ui.NodeChild {
	cells := datePickerCells(cfg, model)
	weeks := make([]ui.NodeChild, 0, weekCount)
	for week := 0; week < weekCount; week++ {
		children := make([]ui.NodeChild, 0, 7)
		for day := 0; day < 7; day++ {
			cell := cells[week*7+day]
			children = append(children, renderDatePickerDay(cfg, cell, resolved))
		}
		weeks = append(weeks, ui.Row([]ui.Option{
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:week:%d", cfg.InstanceKey, week))),
			ui.ItemWidth(datePickerGridContentWidth),
			ui.ItemHeight(datePickerDaySize),
			ui.WithStyle(resolved.Grid),
			ui.Gap(datePickerColumnGap),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
		}, children...))
	}
	return weeks
}

func datePickerWeekCount(month time.Time) int {
	start := datePickerGridStart(firstOfMonth(month))
	end := firstOfMonth(month).AddDate(0, 1, -1)
	if start.IsZero() || end.IsZero() {
		return 6
	}
	days := int(end.Sub(start).Hours()/24) + 1
	weeks := (days + 6) / 7
	if weeks < 5 {
		return 5
	}
	if weeks > 6 {
		return 6
	}
	return weeks
}

func datePickerGridHeightForWeeks(weeks int) float64 {
	if weeks < 1 {
		weeks = 1
	}
	return float64(weeks)*datePickerDaySize + float64(weeks-1)*datePickerRowGap
}

func datePickerHeightForWeeks(weeks int) float64 {
	return datePickerHeaderHeight + datePickerSectionGap + datePickerWeekdayHeight + datePickerSectionGap + datePickerGridHeightForWeeks(weeks)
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

	colors := dayColors(cfg.Events, cell.Date)
	eventSelected := len(colors) > 0 && cell.Selected
	height := datePickerDaySize
	if len(colors) > 0 {
		height = datePickerDaySize - datePickerDotStripHeight - datePickerDotGap
	}
	if eventSelected {
		style = selectedEventDayLabelStyle(resolved.Selected)
	}

	opts := []ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:day:%s", cfg.InstanceKey, cell.Date.Format("2006-01-02")))),
		ui.ItemWidth(datePickerDaySize),
		ui.ItemHeight(height),
		ui.WithStyle(style),
		ui.TextAlign(int(core.InputAlignCenter)),
	}
	if !cell.Disabled {
		date := cell.Date
		inCurrentMonth := cell.InCurrentMonth
		opts = append(opts,
			ui.WithHover(ui.Extend(style, ui.Background(ui.RGBA(50, 76, 99, 115)))),
			ui.WithPressed(ui.Extend(style, ui.Background(ui.RGBA(18, 27, 39, 180)))),
			ui.WithCursor(cursor.Hand),
			ui.OnClick(func() {
				selectDatePickerDate(cfg, date, inCurrentMonth)
			}),
		)
	}
	button := ui.Button(fmt.Sprintf("%d", cell.Date.Day()), opts...)
	if len(colors) == 0 {
		return button
	}
	// Event days wrap the interactive button in a column that appends a color-dot
	// strip. For selected event days the selected background lives on the wrapper
	// so it encloses both the day number and its dot.
	wrapStyle := resolved.Grid
	dotColors := colors
	if eventSelected {
		wrapStyle = resolved.Selected
		dotColors = selectedEventDotColors(colors)
	}
	wrapOpts := []ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:daywrap:%s", cfg.InstanceKey, cell.Date.Format("2006-01-02")))),
		ui.ItemWidth(datePickerDaySize),
		ui.ItemHeight(datePickerDaySize),
		ui.WithStyle(wrapStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(datePickerDotGap),
	}
	if !cell.Disabled {
		date := cell.Date
		inCurrentMonth := cell.InCurrentMonth
		wrapOpts = append(wrapOpts,
			ui.WithHover(ui.Extend(wrapStyle, ui.Background(ui.RGBA(50, 76, 99, 115)))),
			ui.WithPressed(ui.Extend(wrapStyle, ui.Background(ui.RGBA(18, 27, 39, 180)))),
			ui.WithCursor(cursor.Hand),
			ui.OnClick(func() {
				selectDatePickerDate(cfg, date, inCurrentMonth)
			}),
		)
	}
	return ui.Col(wrapOpts, button, renderDayDots(dotColors, wrapStyle))
}

func selectDatePickerDate(cfg DatePickerConfig, date time.Time, inCurrentMonth bool) {
	if cfg.OnSelect != nil {
		cfg.OnSelect(date)
	}
	if !inCurrentMonth {
		changeDatePickerMonth(cfg, firstOfMonth(date))
	}
}

func selectedEventDayLabelStyle(selected styles.Descriptor) styles.Descriptor {
	return ui.NewStyle(
		ui.Background(ui.RGBA(0, 0, 0, 0)),
		ui.Foreground(selected.Foreground),
		ui.FontSize(selected.FontSize),
		ui.Bold,
	)
}

func selectedEventDotColors(colors []styles.Color) []styles.Color {
	out := make([]styles.Color, len(colors))
	for i := range out {
		out[i] = ui.RGBA(255, 255, 255, 230)
	}
	return out
}

// dayColors returns the de-duplicated event colors for a date, or nil.
func dayColors(events map[time.Time][]styles.Color, date time.Time) []styles.Color {
	if len(events) == 0 {
		return nil
	}
	raw := events[normalizeDate(date)]
	if len(raw) == 0 {
		return nil
	}
	seen := make(map[styles.Color]struct{}, len(raw))
	out := make([]styles.Color, 0, len(raw))
	for _, c := range raw {
		if _, ok := seen[c]; ok {
			continue
		}
		seen[c] = struct{}{}
		out = append(out, c)
	}
	return out
}

// renderDayDots builds the color-dot strip for a day cell. At most
// datePickerMaxDots dots are shown; surplus events collapse into a "+N" label.
func renderDayDots(colors []styles.Color, stripStyle styles.Descriptor) *ui.Node {
	shown := colors
	extra := 0
	if len(colors) > datePickerMaxDots {
		shown = colors[:datePickerMaxDots]
		extra = len(colors) - datePickerMaxDots
	}
	children := make([]ui.NodeChild, 0, len(shown)+1)
	for i, c := range shown {
		dot := ui.Col([]ui.Option{
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("dot:%d", i))),
			ui.ItemWidth(datePickerDotSize),
			ui.ItemHeight(datePickerDotSize),
			ui.WithStyle(ui.NewStyle(
				ui.Background(c),
				ui.Radius(datePickerDotSize),
			)),
		})
		children = append(children, dot)
	}
	if extra > 0 {
		children = append(children, ui.Text(fmt.Sprintf("+%d", extra),
			ui.WithStyle(ui.NewStyle(
				ui.Foreground(ui.RGBA(150, 166, 185, 255)),
				ui.FontSize(9),
			)),
			ui.ItemHeight(datePickerDotStripHeight),
		))
	}
	return ui.Row([]ui.Option{
		ui.WithStyle(stripStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(3),
		ui.ItemHeight(datePickerDotStripHeight),
	}, children...)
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

func datePickerDateDisabled(cfg DatePickerConfig, date, _ time.Time) bool {
	date = normalizeDate(date)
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
	Container        styles.Descriptor
	ContainerFocused styles.Descriptor
	Header           styles.Descriptor
	Month            styles.Descriptor
	NavButton        styles.Descriptor
	Weekday          styles.Descriptor
	Grid             styles.Descriptor
	Day              styles.Descriptor
	MutedDay         styles.Descriptor
	Today            styles.Descriptor
	Selected         styles.Descriptor
	Focused          styles.Descriptor
	Disabled         styles.Descriptor
}

func resolveDatePickerStyles(custom DatePickerStyles) resolvedDatePickerStyles {
	defaults := defaultDatePickerStyles()
	container := resolveStyle(defaults.Container, custom.Container)
	containerFocused := resolveStyle(defaultDatePickerContainerFocused(container), custom.ContainerFocused)
	return resolvedDatePickerStyles{
		Container:        container,
		ContainerFocused: containerFocused,
		Header:           resolveStyle(defaults.Header, custom.Header),
		Month:            resolveStyle(defaults.Month, custom.Month),
		NavButton:        resolveStyle(defaults.NavButton, custom.NavButton),
		Weekday:          resolveStyle(defaults.Weekday, custom.Weekday),
		Grid:             resolveStyle(defaults.Grid, custom.Grid),
		Day:              resolveStyle(defaults.Day, custom.Day),
		MutedDay:         resolveStyle(defaults.MutedDay, custom.MutedDay),
		Today:            resolveStyle(defaults.Today, custom.Today),
		Selected:         resolveStyle(defaults.Selected, custom.Selected),
		Focused:          resolveStyle(defaults.Focused, custom.Focused),
		Disabled:         resolveStyle(defaults.Disabled, custom.Disabled),
	}
}

func defaultDatePickerContainerFocused(container styles.Descriptor) styles.Descriptor {
	return ui.Extend(container, ui.Border(ui.RGBA(144, 205, 244, 120), 1))
}

func defaultDatePickerStyles() resolvedDatePickerStyles {
	baseDay := ui.NewStyle(
		ui.Background(ui.RGBA(0, 0, 0, 0)),
		ui.Foreground(ui.RGB(166, 188, 214)),
		ui.Radius(8),
		ui.FontSize(15),
	)
	return resolvedDatePickerStyles{
		Container: ui.NewStyle(
			ui.Background(ui.RGBA(31, 44, 64, 255)),
			ui.Padding(0),
		),
		Header: ui.NewStyle(ui.Background(ui.RGBA(31, 44, 64, 255))),
		Month: ui.NewStyle(
			ui.Foreground(ui.RGB(245, 247, 251)),
			ui.FontSize(24),
			ui.Bold,
		),
		NavButton: ui.NewStyle(
			ui.Background(ui.RGBA(56, 76, 100, 170)),
			ui.Foreground(ui.RGB(154, 178, 205)),
			ui.Radius(8),
			ui.FontSize(18),
		),
		Weekday: ui.NewStyle(
			ui.Foreground(ui.RGB(116, 139, 169)),
			ui.FontSize(12),
			ui.Bold,
		),
		Grid: ui.NewStyle(
			ui.Background(ui.RGBA(31, 44, 64, 255)),
			ui.Padding(0),
		),
		Day:      baseDay,
		MutedDay: ui.Extend(baseDay, ui.Foreground(ui.RGBA(90, 108, 132, 145))),
		Today: ui.Extend(baseDay,
			ui.Foreground(ui.RGB(185, 230, 255)),
		),
		Selected: ui.Extend(baseDay,
			ui.Background(ui.RGBA(82, 174, 245, 255)),
			ui.Foreground(ui.RGB(255, 255, 255)),
			ui.Bold,
		),
		Focused: ui.Extend(baseDay,
			ui.Border(ui.RGBA(144, 205, 244, 150), 1),
		),
		Disabled: ui.Extend(baseDay,
			ui.Foreground(ui.RGBA(92, 112, 132, 130)),
		),
	}
}
