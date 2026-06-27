// Package app provides the standalone datepicker popup application.
package app

import (
	"time"

	"toolkit/components"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/ui"
)

const appKey = "datepicker"

// Config configures the standalone datepicker popup.
type Config struct {
	Today    time.Time
	Selected time.Time
	MinDate  time.Time
	MaxDate  time.Time

	// MonitorX, MonitorY, MonitorW, MonitorH identify the display
	// where the popup should appear (from the bar's SurfaceGeometry).
	// When MonitorW <= 0 the popup defaults to the primary screen.
	MonitorX, MonitorY, MonitorW, MonitorH int
}

// DefaultConfig returns datepicker defaults.
func DefaultConfig() Config { return Config{} }

// App is a floating popup datepicker application.
type App struct {
	today    time.Time
	minDate  time.Time
	maxDate  time.Time
	selected *signal.Signal[time.Time]
	focused  *signal.Signal[time.Time]
	month    *signal.Signal[time.Time]

	monitorX, monitorY, monitorW, monitorH int

	requestStop func()
}

// New creates a datepicker popup app.
func New(cfg Config) (*App, error) {
	today := normalizeDate(cfg.Today)
	if today.IsZero() {
		today = normalizeDate(time.Now())
	}
	selected := normalizeDate(cfg.Selected)
	if selected.IsZero() {
		selected = today
	}
	return &App{
		today:    today,
		minDate:  normalizeDate(cfg.MinDate),
		maxDate:  normalizeDate(cfg.MaxDate),
		selected: signal.New(selected),
		focused:  signal.New(selected),
		month:    signal.New(firstOfMonth(selected)),
		monitorX: cfg.MonitorX,
		monitorY: cfg.MonitorY,
		monitorW: cfg.MonitorW,
		monitorH: cfg.MonitorH,
	}, nil
}

// NodeIdentity returns the app identity for event routing.
func (a *App) NodeIdentity() string { return appKey }

// DefaultSize returns default popup dimensions.
func (a *App) DefaultSize() (string, string) { return "360px", "380px" }

// WindowPlacement returns a floating popup anchored at the bottom-right
// of the target monitor, near the bar's datetime component.
func (a *App) WindowPlacement() core.WindowPlacement { return core.PlaceFloatingBottomRight }

// CustomizeWindowConfig sets monitor geometry on the window config so the
// driver positions the popup on the correct display.
func (a *App) CustomizeWindowConfig(cfg *core.WindowConfig) {
	if a.monitorW > 0 {
		cfg.MonitorX = a.monitorX
		cfg.MonitorY = a.monitorY
		cfg.MonitorW = a.monitorW
		cfg.MonitorH = a.monitorH
	}
}

// CloseOnOutsideClick requests close only for real outside pointer clicks.
func (a *App) CloseOnOutsideClick() bool { return true }

// SetRequestClose receives the runtime close callback.
func (a *App) SetRequestClose(fn func()) { a.requestStop = fn }

// Close releases resources.
func (a *App) Close() error { return nil }

// SelectedDate returns the selected date.
func (a *App) SelectedDate() time.Time { return a.selected.Get() }

// Render returns the current datepicker UI tree.
func (a *App) Render(_ flex.Rect) *ui.Node {
	picker := components.DatePicker(components.DatePickerConfig{
		InstanceKey: "datepicker:calendar",
		Selected:    a.selected.Get(),
		Focused:     a.focused.Get(),
		ViewMonth:   a.month.Get(),
		Today:       a.today,
		MinDate:     a.minDate,
		MaxDate:     a.maxDate,
		OnSelect: func(d time.Time) {
			a.selected.Set(normalizeDate(d))
			a.requestClose()
		},
		OnFocusedDateChange: func(d time.Time) {
			a.focused.Set(normalizeDate(d))
		},
		OnViewMonthChange: func(d time.Time) {
			a.month.Set(firstOfMonth(d))
		},
		OnClose: func() {
			a.requestClose()
		},
		Options: []ui.Option{ui.OnClick(func() {})},
	})

	return ui.Row([]ui.Option{
		ui.WithInstanceKey(appKey),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.WithStyle(ui.NewStyle(ui.Background(ui.RGBA(0, 0, 0, 0)))),
		ui.OnClick(func() { a.requestClose() }),
		ui.OnClose(func(_ render.Event) { a.requestClose() }),
	}, picker)
}

func (a *App) requestClose() {
	if a.requestStop != nil {
		a.requestStop()
	}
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
