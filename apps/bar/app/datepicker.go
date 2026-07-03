package app

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"sync"
	"time"

	"toolkit/animation"
	"toolkit/apps/bar/calendar"
	"toolkit/components"
	"toolkit/core"
	"toolkit/cursor"
	"toolkit/flex"
	"toolkit/render"
	"toolkit/signal"
	"toolkit/styles"
	"toolkit/ui"
)

var urlRegexp = regexp.MustCompile(`https?://[^\s<>"']+`)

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

	// detailDate tracks the date whose events are shown in the detail panel.
	// Zero value means no detail panel is visible.
	detailDate time.Time

	// openURL opens a URL in the system browser. Override in tests.
	openURL func(url string)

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
		openURL:  openURLWithXDG,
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
			if p.hasEventsOnDate(d) {
				p.detailDate = normalizeDate(d)
			} else {
				p.detailDate = time.Time{}
				p.requestClose()
			}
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
	calendarCol := ui.Col([]ui.Option{
		ui.WithInstanceKey(datepickerSurfaceID + ":calcol"),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyFlexStart),
	}, children...)

	var body ui.NodeChild
	if !p.detailDate.IsZero() {
		body = ui.Row([]ui.Option{
			ui.WithInstanceKey(datepickerSurfaceID + ":body"),
			ui.AlignItems(flex.AlignItemsFlexStart),
			ui.Gap(16),
		},
			p.renderEventDetail(p.detailDate),
			calendarCol,
		)
	} else {
		body = calendarCol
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
	}, body)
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

	p.detailDate = time.Time{}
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

// hasEventsOnDate reports whether the given date has any occurrences.
func (p *datepickerPopup) hasEventsOnDate(date time.Time) bool {
	if p.occurrences == nil {
		return false
	}
	norm := normalizeDate(date)
	for _, o := range p.occurrences() {
		if normalizeDate(o.Start).Equal(norm) {
			return true
		}
	}
	return false
}

// eventsOnDate returns all occurrences whose normalized start matches date.
func (p *datepickerPopup) eventsOnDate(date time.Time) []calendar.Occurrence {
	if p.occurrences == nil {
		return nil
	}
	norm := normalizeDate(date)
	var out []calendar.Occurrence
	for _, o := range p.occurrences() {
		if normalizeDate(o.Start).Equal(norm) {
			out = append(out, o)
		}
	}
	return out
}

// renderEventDetail renders the left-side event detail panel for the given date.
func (p *datepickerPopup) renderEventDetail(date time.Time) *ui.Node {
	occs := p.eventsOnDate(date)
	if len(occs) == 0 {
		return ui.Col([]ui.Option{
			ui.WithInstanceKey(datepickerSurfaceID + ":detail:empty"),
			ui.ItemWidth(datepickerDetailPanelWidth),
		},
			ui.Text("No events",
				ui.WithStyle(datepickerDetailNoEventsStyle),
			),
		)
	}

	eventNodes := make([]ui.NodeChild, 0, len(occs)+1)
	// Date header
	eventNodes = append(eventNodes,
		ui.Text(date.Format("Mon, Jan 2"),
			ui.WithInstanceKey(datepickerSurfaceID+":detail:date"),
			ui.WithStyle(datepickerDetailDateStyle),
			ui.ItemHeight(24),
		),
	)

	for i, o := range occs {
		eventNodes = append(eventNodes, p.renderEventCard(i, o))
	}

	return ui.Col([]ui.Option{
		ui.WithInstanceKey(datepickerSurfaceID + ":detail"),
		ui.ItemWidth(datepickerDetailPanelWidth),
		ui.WithStyle(datepickerDetailPanelStyle),
		ui.Gap(8),
	}, eventNodes...)
}

func (p *datepickerPopup) renderEventCard(idx int, o calendar.Occurrence) *ui.Node {
	timeStr := o.Start.Format("15:04")
	if !o.End.IsZero() && !o.End.Equal(o.Start) {
		timeStr += " \u2013 " + o.End.Format("15:04")
	}
	if o.AllDay {
		timeStr = "All day"
	}

	children := []ui.NodeChild{
		ui.Text(timeStr,
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:time", datepickerSurfaceID, idx))),
			ui.WithStyle(datepickerDetailTimeStyle),
			ui.ItemHeight(16),
		),
		ui.Text(o.Event.Summary,
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:name", datepickerSurfaceID, idx))),
			ui.WithStyle(datepickerDetailNameStyle),
			ui.ItemHeight(18),
		),
	}
	if o.Event.Location != "" {
		children = append(children,
			ui.Text(o.Event.Location,
				ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:loc", datepickerSurfaceID, idx))),
				ui.WithStyle(datepickerDetailLocationStyle),
				ui.ItemHeight(16),
			),
		)
	}
	if o.Event.Description != "" {
		children = append(children, p.renderEventDescription(idx, o.Event.Description)...)
	}
	return ui.Col([]ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d", datepickerSurfaceID, idx))),
		ui.WithStyle(datepickerDetailEventCardStyle),
		ui.Gap(4),
	}, children...)
}

// renderEventDescription renders the description text with clickable URL links.
func (p *datepickerPopup) renderEventDescription(idx int, desc string) []ui.NodeChild {
	matches := urlRegexp.FindAllStringIndex(desc, -1)
	if len(matches) == 0 {
		return []ui.NodeChild{
			ui.Text(desc,
				ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:desc", datepickerSurfaceID, idx))),
				ui.WithStyle(datepickerDetailDescStyle),
			),
		}
	}

	var children []ui.NodeChild
	pos := 0
	for _, m := range matches {
		// Text before the URL
		if m[0] > pos {
			children = append(children,
				ui.Text(desc[pos:m[0]],
					ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:desc:%d", datepickerSurfaceID, idx, pos))),
					ui.WithStyle(datepickerDetailDescStyle),
				),
			)
		}
		url := desc[m[0]:m[1]]
		children = append(children, p.renderLink(url))
		pos = m[1]
	}
	// Remaining text after last URL
	if pos < len(desc) {
		children = append(children,
			ui.Text(desc[pos:],
				ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:desc:%d", datepickerSurfaceID, idx, pos))),
				ui.WithStyle(datepickerDetailDescStyle),
			),
		)
	}
	return children
}

func (p *datepickerPopup) renderLink(url string) *ui.Node {
	return ui.Button(url,
		ui.WithInstanceKey(ui.InstanceKey(datepickerSurfaceID+":link:"+url)),
		ui.WithStyle(datepickerDetailLinkStyle),
		ui.WithHover(datepickerDetailLinkHoverStyle),
		ui.WithCursor(cursor.Hand),
		ui.OnClick(func() {
			if p.openURL != nil {
				p.openURL(url)
			}
		}),
	)
}

// openURLWithXDG opens a URL using xdg-open.
func openURLWithXDG(url string) {
	cmd := exec.Command("xdg-open", url)
	if err := cmd.Start(); err != nil {
		core.EmitError("open url", err)
	}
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
