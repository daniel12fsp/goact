package app

import (
	"context"
	"sync"
	"time"

	"toolkit/animation"
	"toolkit/apps/bar/calendar"
	"toolkit/components"
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// Datepicker surface id. Surfaced as an extra bar window while open.
const datepickerSurfaceID = "datepicker"

// Animation parameters for the popup appear transition.
const (
	// datepickerCalendarHeight is the calendar component's intrinsic height.
	datepickerCalendarHeight = 560.0
	// datepickerFooterHeight is the sync-status / force-sync row beneath the calendar.
	datepickerFooterHeight = 28.0
	// datepickerSlidePx is the vertical slide distance for the appear animation.
	datepickerSlidePx = 32.0
	// datepickerSurfaceHeight = calendarHeight + footerHeight + slidePx. The extra
	// space absorbs the slide so content is never clipped at any animation
	// progress; the slack is transparent and sits below the calendar when settled.
	datepickerSurfaceHeight = datepickerCalendarHeight + datepickerFooterHeight + datepickerSlidePx // 620
	datepickerDuration      = 160 * time.Millisecond
	datepickerInterval      = 16 * time.Millisecond // ~60fps cadence
)

// datepickerPopup is the in-process datepicker surface. It renders the shared
// calendar component and plays a slide-up appear animation when opened.
type datepickerPopup struct {
	today    time.Time
	minDate  time.Time
	maxDate  time.Time
	selected *signal.Signal[time.Time]
	focused  *signal.Signal[time.Time]
	month    *signal.Signal[time.Time]

	// progress drives the appear animation: 0 = just opened, 1 = settled.
	progress *signal.Signal[float64]

	monitorX, monitorY, monitorW, monitorH int

	// Calendar integration (optional; nil when no CalendarService is wired).
	occurrences func() []calendar.Occurrence
	lastSync    func() time.Time
	forceSync   func()

	clock   animation.Clock
	onClose func()

	// mu guards cancel while the tween goroutine runs.
	mu     sync.Mutex
	cancel context.CancelFunc
}

// newDatepickerPopup constructs the popup with the given calendar defaults and
// clock (nil falls back to wall-clock time).
func newDatepickerPopup(today time.Time, clock animation.Clock) *datepickerPopup {
	today = normalizeDate(today)
	if today.IsZero() {
		today = normalizeDate(time.Now())
	}
	return &datepickerPopup{
		today:    today,
		minDate:  normalizeDate(time.Time{}),
		maxDate:  normalizeDate(time.Time{}),
		selected: signal.New(today),
		focused:  signal.New(today),
		month:    signal.New(firstOfMonth(today)),
		progress: signal.New(1.0), // settled by default; animated on Open
		clock:    clock,
	}
}

// Render returns the popup UI tree for the datepicker surface.
func (p *datepickerPopup) Render(_ flex.Rect) *ui.Node {
	picker := components.DatePicker(components.DatePickerConfig{
		InstanceKey: "datepicker:calendar",
		Selected:    p.selected.Get(),
		Focused:     p.focused.Get(),
		ViewMonth:   p.month.Get(),
		Today:       p.today,
		MinDate:     p.minDate,
		MaxDate:     p.maxDate,
		OnSelect: func(d time.Time) {
			p.selected.Set(normalizeDate(d))
			p.requestClose()
		},
		OnFocusedDateChange: func(d time.Time) {
			p.focused.Set(normalizeDate(d))
		},
		OnViewMonthChange: func(d time.Time) {
			p.month.Set(firstOfMonth(d))
		},
		OnClose: func() {
			p.requestClose()
		},
		Events: p.eventsForView(),
		// Absorb clicks on the calendar card so the backdrop close does not fire.
		Options: []ui.Option{ui.OnClick(func() {})},
	})

	// Shrinking top padding slides the calendar up into place as progress → 1.
	// The calendar is a direct child of the surface (no wrapper) so its height
	// is measured correctly; the surface is calendarHeight + slidePx tall so the
	// calendar is never clipped at any progress.
	offset := (1.0 - p.progress.Get()) * datepickerSlidePx

	children := []ui.NodeChild{picker}
	if footer := p.renderFooter(); footer != nil {
		children = append(children, footer)
	}

	return ui.Col([]ui.Option{
		ui.WithInstanceKey(datepickerSurfaceID),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyFlexStart),
		ui.WithStyle(ui.NewStyle(
			ui.Background(ui.RGBA(0, 0, 0, 0)),
			styles.WithPaddingTRBL(offset, 0, 0, 0),
		)),
		ui.OnClick(func() { p.requestClose() }),
		ui.OnClose(func(_ render.Event) { p.requestClose() }),
	}, children...)
}

// Open starts the appear animation. Cancels any in-flight tween first so rapid
// reopens replace rather than stack.
func (p *datepickerPopup) Open(ctx context.Context) {
	p.mu.Lock()
	if p.cancel != nil {
		p.cancel()
	}
	tweenCtx, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	p.mu.Unlock()

	p.progress.Set(0)
	go animation.Run(tweenCtx, p.clockOrDefault(), datepickerDuration, datepickerInterval,
		animation.EaseOutCubic, func(v float64) {
			p.progress.Set(v)
			if v >= 1 {
				p.mu.Lock()
				p.cancel = nil
				p.mu.Unlock()
			}
		})
}

// Stop cancels the in-flight appear tween (called when the popup closes).
func (p *datepickerPopup) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
}

// SetMonitor anchors the popup to the given display geometry.
func (p *datepickerPopup) SetMonitor(x, y, w, h int) {
	p.monitorX, p.monitorY, p.monitorW, p.monitorH = x, y, w, h
}

// SelectedDate returns the chosen date.
func (p *datepickerPopup) SelectedDate() time.Time { return p.selected.Get() }

func (p *datepickerPopup) clockOrDefault() animation.Clock {
	if p.clock != nil {
		return p.clock
	}
	return realAnimationClock{}
}

func (p *datepickerPopup) requestClose() {
	if p.onClose != nil {
		p.onClose()
	}
}

// eventsForView builds the per-date event-color map for the calendar component
// from the current display occurrences. Only dates with events get entries.
func (p *datepickerPopup) eventsForView() map[time.Time][]styles.Color {
	if p.occurrences == nil {
		return nil
	}
	return eventsForMonth(p.occurrences(), p.month.Get())
}

// renderFooter renders the last-sync label and force-sync button. Returns nil
// when no CalendarService is wired, leaving the popup calendar-only.
func (p *datepickerPopup) renderFooter() ui.NodeChild {
	if p.forceSync == nil {
		return nil
	}
	label := "last sync: never"
	if p.lastSync != nil {
		if last := p.lastSync(); !last.IsZero() {
			label = "last sync: " + last.Format("2006-01-02 15:04:05")
		}
	}
	return ui.Row([]ui.Option{
		ui.WithInstanceKey(datepickerSurfaceID + ":footer"),
		ui.ItemWidth(datepickerFooterWidth),
		ui.ItemHeight(datepickerFooterHeight),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifySpaceBetween),
	},
		ui.Text(label, ui.WithStyle(datepickerFooterTextStyle), ui.ItemHeight(16)),
		ui.Button("\u27f3 Sync now",
			ui.WithInstanceKey(datepickerSurfaceID+":syncbtn"),
			ui.WithStyle(datepickerSyncButtonStyle),
			ui.WithHover(ui.Extend(datepickerSyncButtonStyle, ui.Background(ui.RGBA(50, 76, 99, 160)))),
			ui.WithCursor(cursor.Hand),
			ui.ItemHeight(22),
			ui.OnClick(func() {
				if p.forceSync != nil {
					p.forceSync()
				}
			}),
		),
	)
}

// eventsForMonth maps occurrences to per-date color lists for the calendar grid.
func eventsForMonth(occs []calendar.Occurrence, _ time.Time) map[time.Time][]styles.Color {
	if len(occs) == 0 {
		return nil
	}
	out := make(map[time.Time][]styles.Color)
	for _, o := range occs {
		d := normalizeDate(o.Start)
		out[d] = append(out[d], calendarColorToStyles(o.Event.Color))
	}
	return out
}

func calendarColorToStyles(c calendar.Color) styles.Color {
	return styles.NewColor(c.R, c.G, c.B, c.A)
}

// realAnimationClock is the wall-clock fallback for the appear tween.
type realAnimationClock struct{}

func (realAnimationClock) Now() time.Time                  { return time.Now() }
func (realAnimationClock) Since(t time.Time) time.Duration { return time.Since(t) }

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
