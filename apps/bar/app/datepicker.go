package app

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"sort"
	"strings"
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
	// datepickerBodyWidth is detail panel (280) + body gap (16) + calendar (558).
	datepickerBodyWidth = 854.0
	datepickerBodyGap   = 16.0
	datepickerDuration  = 160 * time.Millisecond
	datepickerInterval  = 16 * time.Millisecond // ~60fps cadence

	datepickerDetailPadding       = 16.0
	datepickerDetailGap           = 8.0
	datepickerDetailScrollbarW    = 10.0
	datepickerDetailTextLineH     = 16.0
	datepickerDetailNameLineH     = 18.0
	datepickerDetailEventCardPad  = 10.0
	datepickerDetailEventCardGap  = 4.0
	datepickerDetailInnerWidth    = 248.0 // detail panel width (280) minus 16px horizontal padding
	datepickerDetailViewportH     = datepickerCalendarHeight - datepickerDetailPadding*2 - 24.0 - datepickerDetailGap
	datepickerDetailWrapRuneWidth = 7.0
)

// datepickerPopup is the in-process datepicker surface. It renders the shared
// calendar component and plays a slide-up appear animation when opened.
type datepickerPopup struct {
	today        time.Time
	minDate      time.Time
	maxDate      time.Time
	selected     *signal.Signal[time.Time]
	focused      *signal.Signal[time.Time]
	month        *signal.Signal[time.Time]
	detailScroll *signal.Signal[int]

	// progress drives the appear animation: 0 = just opened, 1 = settled.
	progress *signal.Signal[float64]

	monitorX, monitorY, monitorW, monitorH int

	// Calendar integration (optional; nil when no CalendarService is wired).
	occurrences func() []calendar.Occurrence
	lastSync    func() time.Time
	forceSync   func()
	location    *time.Location

	clock   animation.Clock
	onClose func()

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
		today:        today,
		minDate:      normalizeDate(time.Time{}),
		maxDate:      normalizeDate(time.Time{}),
		selected:     signal.New(today),
		focused:      signal.New(today),
		month:        signal.New(firstOfMonth(today)),
		detailScroll: signal.New(0),
		progress:     signal.New(1.0), // settled by default; animated on Open
		location:     today.Location(),
		clock:        clock,
		openURL:      openURLWithXDG,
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
			next := normalizeDate(d)
			if !p.selected.Get().Equal(next) {
				p.detailScroll.Set(0)
			}
			p.selected.Set(next)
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

	body := ui.Row([]ui.Option{
		ui.WithInstanceKey(datepickerSurfaceID + ":body"),
		ui.ItemWidth(datepickerBodyWidth),
		ui.AlignItems(flex.AlignItemsFlexStart),
		ui.Gap(datepickerBodyGap),
	},
		p.renderEventDetail(p.selected.Get()),
		calendarCol,
	)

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

func (p *datepickerPopup) setLocation(loc *time.Location) {
	if loc == nil {
		loc = time.Local
	}
	p.location = loc
	today := normalizeDate(time.Now().In(loc))
	p.today = today
	p.selected.Set(today)
	p.focused.Set(today)
	p.month.Set(firstOfMonth(today))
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

// eventsOnDate returns all occurrences whose normalized start matches date.
func (p *datepickerPopup) eventsOnDate(date time.Time) []calendar.Occurrence {
	if p.occurrences == nil {
		return nil
	}
	norm := normalizeDate(date)
	loc := p.displayLocation()
	var out []calendar.Occurrence
	for _, o := range p.occurrences() {
		if occurrenceDisplayDate(o, loc).Equal(norm) {
			out = append(out, o)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		left := out[i]
		right := out[j]
		if left.AllDay != right.AllDay {
			return left.AllDay
		}
		leftStart := left.Start.In(loc)
		rightStart := right.Start.In(loc)
		if !leftStart.Equal(rightStart) {
			return leftStart.Before(rightStart)
		}
		leftEnd := left.End.In(loc)
		rightEnd := right.End.In(loc)
		if !leftEnd.Equal(rightEnd) {
			return leftEnd.Before(rightEnd)
		}
		if left.Event.Summary != right.Event.Summary {
			return left.Event.Summary < right.Event.Summary
		}
		return left.Event.UID < right.Event.UID
	})
	return out
}

// renderEventDetail renders the left-side event detail panel for the given date.
func (p *datepickerPopup) renderEventDetail(date time.Time) *ui.Node {
	occs := p.eventsOnDate(date)
	eventNodes := []ui.NodeChild{
		ui.Text(date.Format("2006-Jan-02"),
			ui.WithInstanceKey(datepickerSurfaceID+":detail:date"),
			ui.WithStyle(datepickerDetailDateStyle),
			ui.ItemHeight(24),
		),
	}
	if len(occs) == 0 {
		eventNodes = append(eventNodes,
			ui.Text("No events",
				ui.WithInstanceKey(datepickerSurfaceID+":detail:empty"),
				ui.WithStyle(datepickerDetailNoEventsStyle),
			),
		)
	} else {
		eventNodes = append(eventNodes, p.renderScrollableEvents(occs))
	}

	return ui.Col([]ui.Option{
		ui.WithInstanceKey(datepickerSurfaceID + ":detail"),
		ui.ItemWidth(datepickerDetailPanelWidth),
		ui.ItemHeight(datepickerCalendarHeight),
		ui.WithStyle(datepickerDetailPanelStyle),
		ui.Gap(datepickerDetailGap),
		ui.OnClick(func() {}),
	}, eventNodes...)
}

func (p *datepickerPopup) renderScrollableEvents(occs []calendar.Occurrence) *ui.Node {
	contentWidth := datepickerDetailInnerWidth
	visible := visibleEventCount(occs, 0, contentWidth, datepickerDetailViewportH)
	overflow := len(occs) > visible
	if overflow {
		contentWidth -= datepickerDetailScrollbarW + datepickerDetailGap
		visible = visibleEventCount(occs, 0, contentWidth, datepickerDetailViewportH)
	}
	if visible < 1 {
		visible = 1
	}

	offset := p.detailScroll.Get()
	maxOffset := len(occs) - visible
	if maxOffset < 0 {
		maxOffset = 0
	}
	if offset < 0 {
		offset = 0
	}
	if offset > maxOffset {
		offset = maxOffset
	}
	end := offset + visible
	if end > len(occs) {
		end = len(occs)
	}

	children := make([]ui.NodeChild, 0, end-offset)
	for i := offset; i < end; i++ {
		children = append(children, p.renderEventCard(i, occs[i], contentWidth))
	}

	scrollUp := func() { p.setDetailScroll(offset - 1) }
	scrollDown := func() { p.setDetailScroll(offset + 1) }
	content := ui.Col([]ui.Option{
		ui.WithInstanceKey(datepickerSurfaceID + ":detail:events"),
		ui.ItemWidth(contentWidth),
		ui.ItemHeight(datepickerDetailViewportH),
		ui.Gap(datepickerDetailGap),
		ui.OnScrollUp(scrollUp),
		ui.OnScrollDown(scrollDown),
	}, children...)
	if !overflow {
		return content
	}

	scrollbar := components.VerticalScrollbar(components.VerticalScrollbarConfig{
		InstanceKey: datepickerSurfaceID + ":detail:scrollbar",
		Total:       len(occs),
		Visible:     visible,
		Offset:      offset,
		Height:      datepickerDetailViewportH,
		LineStep:    1,
		OnOffsetChange: func(next int) {
			p.setDetailScroll(next)
		},
	})
	return ui.Row([]ui.Option{
		ui.WithInstanceKey(datepickerSurfaceID + ":detail:events-row"),
		ui.ItemWidth(datepickerDetailInnerWidth),
		ui.ItemHeight(datepickerDetailViewportH),
		ui.Gap(datepickerDetailGap),
		ui.OnScrollUp(scrollUp),
		ui.OnScrollDown(scrollDown),
	}, content, scrollbar)
}

func (p *datepickerPopup) setDetailScroll(next int) {
	if next < 0 {
		next = 0
	}
	p.detailScroll.Set(next)
}

func (p *datepickerPopup) renderEventCard(idx int, o calendar.Occurrence, width float64) *ui.Node {
	start := o.Start.In(p.displayLocation())
	end := o.End.In(p.displayLocation())
	timeStr := start.Format("15:04")
	if !o.End.IsZero() && !o.End.Equal(o.Start) {
		timeStr += " \u2013 " + end.Format("15:04")
	}
	if o.AllDay {
		timeStr = "All day"
	}

	textWidth := width - datepickerDetailEventCardPad*2
	children := []ui.NodeChild{
		ui.Text(timeStr,
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:time", datepickerSurfaceID, idx))),
			ui.WithStyle(datepickerDetailTimeStyle),
			ui.ItemWidth(textWidth),
			ui.ItemHeight(datepickerDetailTextLineH),
		),
		ui.Text(o.Event.Summary,
			ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:name", datepickerSurfaceID, idx))),
			ui.WithStyle(datepickerDetailNameStyle),
			ui.ItemWidth(textWidth),
			ui.ItemHeight(wrappedTextHeight(o.Event.Summary, textWidth, datepickerDetailNameLineH)),
		),
	}
	if o.Event.Location != "" {
		children = append(children,
			ui.Text(o.Event.Location,
				ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:loc", datepickerSurfaceID, idx))),
				ui.WithStyle(datepickerDetailLocationStyle),
				ui.ItemWidth(textWidth),
				ui.ItemHeight(wrappedTextHeight(o.Event.Location, textWidth, datepickerDetailTextLineH)),
			),
		)
	}
	if o.Event.Description != "" {
		children = append(children, p.renderEventDescription(idx, o.Event.Description, textWidth)...)
	}
	return ui.Col([]ui.Option{
		ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d", datepickerSurfaceID, idx))),
		ui.ItemWidth(width),
		ui.ItemHeight(eventCardHeight(o, width)),
		ui.WithStyle(datepickerDetailEventCardStyle),
		ui.Gap(datepickerDetailEventCardGap),
	}, children...)
}

// renderEventDescription renders the description text with clickable URL links.
func (p *datepickerPopup) renderEventDescription(idx int, desc string, width float64) []ui.NodeChild {
	matches := urlRegexp.FindAllStringIndex(desc, -1)
	if len(matches) == 0 {
		return []ui.NodeChild{
			ui.Text(desc,
				ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:desc", datepickerSurfaceID, idx))),
				ui.WithStyle(datepickerDetailDescStyle),
				ui.ItemWidth(width),
				ui.ItemHeight(wrappedTextHeight(desc, width, datepickerDetailTextLineH)),
			),
		}
	}

	var children []ui.NodeChild
	pos := 0
	for _, m := range matches {
		// Text before the URL
		if m[0] > pos {
			text := desc[pos:m[0]]
			children = append(children,
				ui.Text(text,
					ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:desc:%d", datepickerSurfaceID, idx, pos))),
					ui.WithStyle(datepickerDetailDescStyle),
					ui.ItemWidth(width),
					ui.ItemHeight(wrappedTextHeight(text, width, datepickerDetailTextLineH)),
				),
			)
		}
		url := desc[m[0]:m[1]]
		children = append(children, p.renderLink(url, width))
		pos = m[1]
	}
	// Remaining text after last URL
	if pos < len(desc) {
		text := desc[pos:]
		children = append(children,
			ui.Text(text,
				ui.WithInstanceKey(ui.InstanceKey(fmt.Sprintf("%s:event:%d:desc:%d", datepickerSurfaceID, idx, pos))),
				ui.WithStyle(datepickerDetailDescStyle),
				ui.ItemWidth(width),
				ui.ItemHeight(wrappedTextHeight(text, width, datepickerDetailTextLineH)),
			),
		)
	}
	return children
}

func (p *datepickerPopup) renderLink(url string, width float64) *ui.Node {
	return ui.Button(url,
		ui.WithInstanceKey(ui.InstanceKey(datepickerSurfaceID+":link:"+url)),
		ui.WithStyle(datepickerDetailLinkStyle),
		ui.WithHover(datepickerDetailLinkHoverStyle),
		ui.WithCursor(cursor.Hand),
		ui.ItemWidth(width),
		ui.ItemHeight(wrappedTextHeight(url, width, datepickerDetailTextLineH)),
		ui.OnClick(func() {
			if p.openURL != nil {
				p.openURL(url)
			}
		}),
	)
}

func visibleEventCount(occs []calendar.Occurrence, offset int, width, maxHeight float64) int {
	if offset >= len(occs) {
		return 0
	}
	used := 0.0
	visible := 0
	for i := offset; i < len(occs); i++ {
		h := eventCardHeight(occs[i], width)
		if visible > 0 {
			h += datepickerDetailGap
		}
		if visible > 0 && used+h > maxHeight {
			break
		}
		used += h
		visible++
	}
	if visible < 1 {
		return 1
	}
	return visible
}

func eventCardHeight(o calendar.Occurrence, width float64) float64 {
	textWidth := width - datepickerDetailEventCardPad*2
	parts := []float64{
		datepickerDetailTextLineH,
		wrappedTextHeight(o.Event.Summary, textWidth, datepickerDetailNameLineH),
	}
	if o.Event.Location != "" {
		parts = append(parts, wrappedTextHeight(o.Event.Location, textWidth, datepickerDetailTextLineH))
	}
	if o.Event.Description != "" {
		parts = append(parts, descriptionHeight(o.Event.Description, textWidth))
	}
	height := datepickerDetailEventCardPad * 2
	for i, part := range parts {
		height += part
		if i > 0 {
			height += datepickerDetailEventCardGap
		}
	}
	return height
}

func descriptionHeight(desc string, width float64) float64 {
	matches := urlRegexp.FindAllStringIndex(desc, -1)
	if len(matches) == 0 {
		return wrappedTextHeight(desc, width, datepickerDetailTextLineH)
	}
	height := 0.0
	pos := 0
	parts := 0
	for _, m := range matches {
		if m[0] > pos {
			height += wrappedTextHeight(desc[pos:m[0]], width, datepickerDetailTextLineH)
			parts++
		}
		height += wrappedTextHeight(desc[m[0]:m[1]], width, datepickerDetailTextLineH)
		parts++
		pos = m[1]
	}
	if pos < len(desc) {
		height += wrappedTextHeight(desc[pos:], width, datepickerDetailTextLineH)
		parts++
	}
	if parts > 1 {
		height += datepickerDetailEventCardGap * float64(parts-1)
	}
	return height
}

func wrappedTextHeight(text string, width, lineHeight float64) float64 {
	return float64(wrappedTextLineCount(text, width)) * lineHeight
}

func wrappedTextLineCount(text string, width float64) int {
	charsPerLine := int(width / datepickerDetailWrapRuneWidth)
	if charsPerLine < 1 {
		charsPerLine = 1
	}
	lines := 0
	for _, paragraph := range strings.Split(text, "\n") {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			lines++
			continue
		}
		lineLen := 0
		for _, word := range words {
			wordLen := len([]rune(word))
			if wordLen > charsPerLine {
				if lineLen > 0 {
					lines++
					lineLen = 0
				}
				lines += (wordLen + charsPerLine - 1) / charsPerLine
				continue
			}
			space := 0
			if lineLen > 0 {
				space = 1
			}
			if lineLen > 0 && lineLen+space+wordLen > charsPerLine {
				lines++
				lineLen = wordLen
				continue
			}
			lineLen += space + wordLen
		}
		if lineLen > 0 {
			lines++
		}
	}
	if lines < 1 {
		return 1
	}
	return lines
}

// openURLWithXDG opens a URL using xdg-open.
func openURLWithXDG(url string) {
	cmd := exec.Command("xdg-open", url)
	if err := cmd.Start(); err != nil {
		core.EmitError("open url", err)
	}
}

// eventsForMonth maps occurrences to per-date color lists for the calendar grid.
func (p *datepickerPopup) displayLocation() *time.Location {
	if p.location == nil {
		return time.Local
	}
	return p.location
}

func eventsForMonth(occs []calendar.Occurrence, month time.Time) map[time.Time][]styles.Color {
	if len(occs) == 0 {
		return nil
	}
	loc := month.Location()
	out := make(map[time.Time][]styles.Color)
	for _, o := range occs {
		d := occurrenceDisplayDate(o, loc)
		out[d] = append(out[d], calendarColorToStyles(o.Event.Color))
	}
	return out
}

func occurrenceDisplayDate(o calendar.Occurrence, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.Local
	}
	start := o.Start
	if !o.AllDay {
		start = start.In(loc)
	}
	return time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, loc)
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
