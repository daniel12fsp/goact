package app

import (
	"unicode/utf8"

	"toolkit/apps/bar/calendar"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

// DateTime renders the current time from a signal, and — when calendar sync is
// enabled — a leading sync-status dot plus, while an event is imminent, a
// blinking marquee of the event name. It opens the datepicker popup on click.
//
// When no CalendarService is wired (Status is nil), Render is identical to the
// plain clock segment: a single time-text child.
type DateTime struct {
	Time   *signal.Signal[string]
	Status *signal.Signal[calendar.Status] // nil = calendar disabled, no dot

	anim        *signal.Signal[int]
	imminent    []calendar.Occurrence
	imminentGen int

	onOpen        func(monitorID string)
	monitorFilter string

	lastTime, lastStatus, lastAnim, lastImminent int
	lastMonitorFilter                            string
	cached                                       *ui.Node
}

// NewDateTime creates a DateTime component. Wire onOpen to surface the
// datepicker popup; call EnableCalendarStatus to add the sync-status dot.
func NewDateTime() *DateTime {
	return &DateTime{Time: signal.New("--:--"), anim: signal.New(0)}
}

// EnableCalendarStatus attaches the sync-status dot, initialized to the given
// status. Idempotent.
func (d *DateTime) EnableCalendarStatus(initial calendar.Status) {
	if d.Status == nil {
		d.Status = signal.New(initial)
	} else {
		d.Status.Set(initial)
	}
}

// SetMonitorFilter restricts the datepicker launch to the given monitor.
func (d *DateTime) SetMonitorFilter(monitorID string) {
	d.monitorFilter = monitorID
}

// SetImminent replaces the currently imminent events (reminder window open,
// event not yet started). Drives the marquee/blink.
func (d *DateTime) SetImminent(occs []calendar.Occurrence) {
	d.imminent = occs
	d.imminentGen++
}

// HasImminent reports whether an event is in its reminder window right now.
func (d *DateTime) HasImminent() bool { return len(d.imminent) > 0 }

// Tick advances the animation counter (marquee + blink). The App calls this
// from a frame-rate ticker only while HasImminent is true.
func (d *DateTime) Tick() { d.anim.Set(d.anim.Get() + 1) }

// Render returns the datetime render tree.
func (d *DateTime) Render(_ interface{}) *ui.Node {
	if !d.changed() && d.cached != nil {
		return d.cached
	}
	d.snapshot()
	monitorID := d.monitorFilter

	children := make([]ui.NodeChild, 0, 2)
	if d.Status != nil {
		children = append(children, d.renderDot(statusDotColor(d.Status.Get()), d.blinkOn()))
	}
	children = append(children, d.content())

	d.cached = ui.Row([]ui.Option{
		ui.WithStyle(dtSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:datetime"),
		ui.OnClick(func() {
			if d.onOpen != nil {
				d.onOpen(monitorID)
			}
		}),
	}, children...)
	return d.cached
}

func (d *DateTime) renderDot(color styles.Color, pulse bool) ui.NodeChild {
	size := calDotSize
	if pulse {
		size = calDotPulseSize
	}
	return ui.Col([]ui.Option{
		ui.WithInstanceKey("bar:datetime:dot"),
		ui.ItemWidth(size),
		ui.ItemHeight(size),
		ui.WithStyle(ui.NewStyle(
			ui.Background(color),
			ui.Radius(calDotSize),
		)),
	})
}

// content is the time text, or — when an event is imminent — the marquee name.
func (d *DateTime) content() ui.NodeChild {
	if len(d.imminent) > 0 {
		name := nearestImminent(d.imminent).Event.Summary
		return ui.Text(marquee(name, d.anim.Generation()), ui.WithStyle(calMarqueeStyle), ui.ItemHeight(16))
	}
	return ui.Text(d.Time.Get(), ui.WithStyle(dtTextStyle), ui.ItemHeight(16))
}

// changed reports whether any tracked input advanced since the last snapshot.
func (d *DateTime) changed() bool {
	statusGen := 0
	if d.Status != nil {
		statusGen = d.Status.Generation()
	}
	return d.Time.Generation() != d.lastTime ||
		statusGen != d.lastStatus ||
		d.anim.Generation() != d.lastAnim ||
		d.imminentGen != d.lastImminent ||
		d.monitorFilter != d.lastMonitorFilter
}

func (d *DateTime) snapshot() {
	d.lastTime = d.Time.Generation()
	if d.Status != nil {
		d.lastStatus = d.Status.Generation()
	}
	d.lastAnim = d.anim.Generation()
	d.lastImminent = d.imminentGen
	d.lastMonitorFilter = d.monitorFilter
}

// blinkOn toggles ~2Hz using the animation counter (Tick cadence is ~16ms).
func (d *DateTime) blinkOn() bool {
	if len(d.imminent) == 0 {
		return false
	}
	return (d.anim.Generation()/calBlinkPeriod)%2 == 0
}

func statusDotColor(s calendar.Status) styles.Color {
	switch s {
	case calendar.StatusSyncing, calendar.StatusOK:
		return calDotGreen
	case calendar.StatusDegraded:
		return calDotYellow
	case calendar.StatusFailed:
		return calDotRed
	default:
		return calDotGray
	}
}

func nearestImminent(occs []calendar.Occurrence) calendar.Occurrence {
	nearest := occs[0]
	for _, o := range occs[1:] {
		if o.Start.Before(nearest.Start) {
			nearest = o
		}
	}
	return nearest
}

// marquee scrolls name within a fixed rune window by rotating a padded string.
// Short names render unchanged; long names scroll after a brief hold.
func marquee(name string, tick int) string {
	const width = 18
	if name == "" {
		return ""
	}
	if utf8.RuneCountInString(name) <= width {
		return name
	}
	runes := []rune(name + "   ")
	n := len(runes)
	hold := width
	if tick < hold {
		return string(runes[:width])
	}
	offset := (tick - hold) % n
	out := make([]rune, 0, width)
	for i := 0; i < width; i++ {
		out = append(out, runes[(offset+i)%n])
	}
	return string(out)
}
