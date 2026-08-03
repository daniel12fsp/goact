package app

import (
	"fmt"
	"sync"
	"time"

	"toolkit/apps/notification/internal"

	"toolkit/components"
	"toolkit/core"
	"toolkit/ferror"
	"toolkit/flex"
	toolkitimage "toolkit/image"
	"toolkit/signal"
	"toolkit/ui"
)

const (
	listKey = "notification:list"

	iconSize      = 28
	rowHeight     = 128
	rowSpacing    = 10
	iconGap       = 10
	dotSize       = 7
	rightDotSize  = 9
	scrollRows    = 3
	iconBuffer    = 6
	maxSummaryLen = 60
	maxBodyLen    = 80
)

// NotificationList renders a virtualized scrollable list of notifications.
type NotificationList struct {
	notifications []internal.Notification
	selected      int
	scrollOff     int
	Viewport      *signal.Signal[flex.Rect]

	iconCache map[string]*notifIcon

	// callbacks
	onDirty    func()
	onActivate func(n internal.Notification)
	onDismiss  func(n internal.Notification)

	// daemon state
	daemonDown bool
}

type notifIcon struct {
	mu     sync.RWMutex
	loaded bool
	failed bool
	pixels []byte
	width  int
	height int
}

func (i *notifIcon) snapshot() ([]byte, int, int, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	if !i.loaded || i.failed || len(i.pixels) == 0 {
		return nil, 0, 0, false
	}
	return i.pixels, i.width, i.height, true
}

func (i *notifIcon) set(pixels []byte, width, height int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.pixels = pixels
	i.width = width
	i.height = height
	i.loaded = true
	i.failed = false
}

func (i *notifIcon) fail() {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.failed = true
}

// NewNotificationList creates an empty notification list.
func NewNotificationList() *NotificationList {
	return &NotificationList{
		selected:   -1,
		Viewport:   signal.New(flex.Rect{}),
		iconCache:  make(map[string]*notifIcon),
		daemonDown: true,
	}
}

// SetNotifications replaces all entries. Resets selection to the first item.
func (l *NotificationList) SetNotifications(ns []internal.Notification) {
	l.notifications = ns
	l.daemonDown = false
	if len(ns) > 0 {
		l.selected = 0
	} else {
		l.selected = -1
	}
	l.scrollOff = 0
	l.preloadVisibleIcons()
}

// SetDaemonDown marks the daemon as unreachable.
func (l *NotificationList) SetDaemonDown() {
	l.notifications = nil
	l.selected = -1
	l.scrollOff = 0
	l.daemonDown = true
}

// UnreadCount returns the number of notifications currently shown.
func (l *NotificationList) UnreadCount() int {
	if l.daemonDown {
		return 0
	}
	return len(l.notifications)
}

// Selected returns the currently highlighted notification.
func (l *NotificationList) Selected() (internal.Notification, bool) {
	if l.selected < 0 || l.selected >= len(l.notifications) {
		return internal.Notification{}, false
	}
	return l.notifications[l.selected], true
}

// MoveSelection moves the highlight by delta rows, wrapping.
func (l *NotificationList) MoveSelection(delta int) {
	if len(l.notifications) == 0 {
		return
	}
	n := len(l.notifications)
	newIdx := (l.selected + delta) % n
	if newIdx < 0 {
		newIdx += n
	}
	if newIdx != l.selected {
		l.selected = newIdx
		l.scrollToSelected()
		if l.onDirty != nil {
			l.onDirty()
		}
	}
}

func (l *NotificationList) scrollToSelected() {
	if l.selected < 0 {
		return
	}
	visible := l.visibleRows()
	if l.selected < l.scrollOff {
		l.scrollOff = l.selected
	} else if l.selected >= l.scrollOff+visible {
		l.scrollOff = l.selected - visible + 1
	}
}

func (l *NotificationList) viewportHeight() float64 {
	h := l.Viewport.Get().Height
	if h <= 0 {
		return 0
	}
	return h
}

func (l *NotificationList) visibleRows() int {
	v := int((l.viewportHeight() + rowSpacing) / (rowHeight + rowSpacing))
	if v < 1 {
		v = 1
	}
	return v
}

func (l *NotificationList) maxScrollOffset() int {
	m := len(l.notifications) - l.visibleRows()
	if m < 0 {
		return 0
	}
	return m
}

func (l *NotificationList) clampScrollOffset(off int) int {
	if off < 0 {
		return 0
	}
	if maxOff := l.maxScrollOffset(); off > maxOff {
		return maxOff
	}
	return off
}

func (l *NotificationList) scrollByRows(delta int) {
	next := l.clampScrollOffset(l.scrollOff + delta)
	if next == l.scrollOff {
		return
	}
	l.scrollOff = next
	if l.onDirty != nil {
		l.onDirty()
	}
}

// OnClickEntry handles click-to-activate on a row.
func (l *NotificationList) OnClickEntry(idx int) {
	if idx < 0 || idx >= len(l.notifications) {
		return
	}
	l.selected = idx
	if l.onDirty != nil {
		l.onDirty()
	}
	if l.onActivate != nil {
		l.onActivate(l.notifications[idx])
	}
}

// Render returns the virtualized notification list node tree.
// Implements ui.Component.
func (l *NotificationList) Render(_ interface{}) *ui.Node {
	// Daemon down state.
	if l.daemonDown {
		return ui.Col([]ui.Option{
			ui.WithInstanceKey(listKey),
			ui.ItemHeight(l.viewportHeight()),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
		},
			ui.Text("Notification daemon not running", ui.WithStyle(daemonDownStyle)),
		)
	}

	// Empty state.
	if len(l.notifications) == 0 {
		return ui.Col([]ui.Option{
			ui.WithInstanceKey(listKey),
			ui.ItemHeight(l.viewportHeight()),
			ui.AlignItems(flex.AlignItemsCenter),
			ui.JustifyContent(flex.JustifyCenter),
		},
			ui.Text("No notifications", ui.WithStyle(emptyStyle)),
		)
	}

	visible := l.visibleRows()
	total := len(l.notifications)
	off := l.clampScrollOffset(l.scrollOff)
	l.scrollOff = off

	end := off + visible
	if end > total {
		end = total
	}
	l.preloadIconRange(off, end+iconBuffer)

	children := make([]ui.NodeChild, 0, end-off)
	for i := off; i < end; i++ {
		isSel := i == l.selected
		children = append(children, l.renderRow(i, l.notifications[i], isSel))
	}

	scrollUp := func() { l.scrollByRows(-scrollRows) }
	scrollDown := func() { l.scrollByRows(scrollRows) }

	listCol := ui.Col([]ui.Option{
		ui.WithInstanceKey(listKey),
		ui.ItemHeight(l.viewportHeight()),
		ui.Grow(1),
		ui.Gap(rowSpacing),
		ui.OnScrollUp(scrollUp),
		ui.OnScrollDown(scrollDown),
	}, children...)

	if total <= visible {
		return listCol
	}

	bar := components.VerticalScrollbar(components.VerticalScrollbarConfig{
		InstanceKey: "notification:scrollbar",
		Total:       total,
		Visible:     visible,
		Offset:      off,
		Height:      l.viewportHeight(),
		LineStep:    scrollRows,
		OnOffsetChange: func(next int) {
			if next == l.scrollOff {
				return
			}
			l.scrollOff = next
			if l.onDirty != nil {
				l.onDirty()
			}
		},
	})
	if bar == nil {
		return listCol
	}
	return ui.Row([]ui.Option{
		ui.ItemHeight(l.viewportHeight()),
		ui.Grow(1),
	}, listCol, bar)
}

func (l *NotificationList) renderRow(idx int, n internal.Notification, selected bool) *ui.Node {
	rowStyle := rowIdle
	if selected {
		rowStyle = rowSelected
	}

	children := make([]ui.NodeChild, 0, 5)
	if selected {
		children = append(children, ui.Rect(ui.WithStyle(rowAccentSelected), ui.ItemWidth(4), ui.ItemHeight(rowHeight-24), ui.AlignSelf(flex.AlignSelfCenter)))
	}

	// Icon. Rows without an icon do not reserve icon space; the reference design
	// starts text near the left accent rail.
	if n.Icon != "" {
		ic := l.iconFor(n.Icon)
		if pixels, w, h, ok := ic.snapshot(); ok {
			children = append(children, iconNode(n.Icon, pixels, w, h))
		} else {
			children = append(children, iconPlaceholder())
		}
	}

	// Text column: metadata, summary, and body.
	textChildren := make([]ui.NodeChild, 0, 3)
	metaChildren := make([]ui.NodeChild, 0, 3)
	if n.Timestamp > 0 {
		t := time.Unix(int64(n.Timestamp), 0)
		metaChildren = append(metaChildren, ui.Text(t.Format("15:04"), ui.WithStyle(tsStyle), ui.ItemHeight(16)))
	}
	if n.Application != "" {
		if len(metaChildren) > 0 {
			metaChildren = append(metaChildren, ui.Text("·", ui.WithStyle(tsStyle), ui.ItemHeight(16)))
		}
		metaChildren = append(metaChildren, ui.Text(truncate(n.Application, 30), ui.WithStyle(appPillStyle), ui.ItemHeight(22)))
	}
	if len(metaChildren) > 0 {
		textChildren = append(textChildren, ui.Row([]ui.Option{
			ui.AlignItems(flex.AlignItemsCenter),
			ui.Gap(2),
			ui.ItemHeight(22),
		}, metaChildren...))
	}

	textChildren = append(textChildren, ui.Text(truncate(n.Summary, maxSummaryLen), ui.WithStyle(summaryStyle), ui.ItemHeight(22)))

	if n.Body != "" {
		textChildren = append(textChildren, ui.Text(truncate(n.Body, maxBodyLen), ui.WithStyle(bodyStyle), ui.ItemHeight(18)))
	}

	textCol := ui.Col([]ui.Option{
		ui.AlignItems(flex.AlignItemsFlexStart),
		ui.Gap(6),
		ui.Grow(1),
	}, textChildren...)
	children = append(children,
		textCol,
		ui.Spacer(ui.Grow(1), ui.ItemHeight(1)),
		l.statusDot(n.Urgency),
	)

	return ui.Row([]ui.Option{
		ui.WithStyle(rowStyle),
		ui.WithHover(rowHover),
		ui.AlignItems(flex.AlignItemsFlexStart),
		ui.Gap(20),
		ui.ItemHeight(rowHeight),
		ui.OnClick(func() { l.OnClickEntry(idx) }),
		ui.OnScrollUp(func() { l.scrollByRows(-scrollRows) }),
		ui.OnScrollDown(func() { l.scrollByRows(scrollRows) }),
	}, children...)
}

func (l *NotificationList) statusDot(_ internal.Urgency) *ui.Node {
	return ui.Rect(
		ui.WithStyle(statusDot),
		ui.ItemWidth(rightDotSize),
		ui.ItemHeight(rightDotSize),
		ui.AlignSelf(flex.AlignSelfFlexStart),
	)
}

func iconPlaceholder() *ui.Node {
	return ui.Spacer(ui.ItemWidth(iconSize), ui.ItemHeight(iconSize), ui.AlignSelf(flex.AlignSelfCenter))
}

func iconNode(source string, pixels []byte, width, height int) *ui.Node {
	alignCenter := flex.AlignSelfCenter
	return &ui.Node{
		Kind: ui.KindImage,
		Props: &ui.ImageProps{
			Source:    source,
			Pixels:    pixels,
			ImgWidth:  width,
			ImgHeight: height,
		},
		Item: &flex.Item{Width: iconSize, Height: iconSize, AlignSelf: &alignCenter},
	}
}

func (l *NotificationList) preloadVisibleIcons() {
	visible := l.visibleRows()
	off := l.clampScrollOffset(l.scrollOff)
	l.preloadIconRange(off, off+visible+iconBuffer)
}

func (l *NotificationList) preloadIconRange(start, end int) {
	if start < 0 {
		start = 0
	}
	if end > len(l.notifications) {
		end = len(l.notifications)
	}
	for i := start; i < end; i++ {
		if l.notifications[i].Icon != "" {
			l.iconFor(l.notifications[i].Icon)
		}
	}
}

func (l *NotificationList) iconFor(source string) *notifIcon {
	ic := l.iconCache[source]
	if ic != nil {
		return ic
	}
	ic = &notifIcon{}
	l.iconCache[source] = ic
	go l.loadIcon(source, ic)
	return ic
}

func (l *NotificationList) loadIcon(source string, ic *notifIcon) {
	pixels, width, height, err := toolkitimage.DefaultProvider().Load(source)
	if err != nil {
		ic.fail()
		core.EmitError("notification icon load", &ferror.FrameError{
			Op:       "load icon",
			Cause:    err,
			Input:    source,
			Severity: ferror.SevWarn,
			Source:   "notification",
		})
		return
	}
	thumb, ok := scaleIconPixels(pixels, width, height, iconSize, iconSize)
	if !ok {
		ic.fail()
		core.EmitError("notification icon load", &ferror.FrameError{
			Op:       "thumbnail icon",
			Cause:    fmt.Errorf("invalid pixel buffer: len=%d width=%d height=%d", len(pixels), width, height),
			Input:    source,
			Severity: ferror.SevWarn,
			Source:   "notification",
		})
		return
	}
	ic.set(thumb, iconSize, iconSize)
	if l.onDirty != nil {
		l.onDirty()
	}
}

func scaleIconPixels(src []byte, srcW, srcH, dstW, dstH int) ([]byte, bool) {
	if srcW <= 0 || srcH <= 0 || dstW <= 0 || dstH <= 0 {
		return nil, false
	}
	if len(src) < srcW*srcH*4 {
		return nil, false
	}
	dst := make([]byte, dstW*dstH*4)
	for y := 0; y < dstH; y++ {
		sy := y * srcH / dstH
		for x := 0; x < dstW; x++ {
			sx := x * srcW / dstW
			si := (sy*srcW + sx) * 4
			di := (y*dstW + x) * 4
			copy(dst[di:di+4], src[si:si+4])
		}
	}
	return dst, true
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-1] + "…"
}
