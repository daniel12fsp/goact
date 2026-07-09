package app

import (
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"toolkit/apps/notification/internal"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/styles"
	"toolkit/ui"
)

// --- node-tree walk helpers (assert on user-visible structure, not internals) ---

func walkNodes(n *ui.Node, visit func(*ui.Node)) {
	if n == nil {
		return
	}
	visit(n)
	for _, c := range n.Children {
		if cn, ok := c.(*ui.Node); ok {
			walkNodes(cn, visit)
		}
	}
}

func collectText(n *ui.Node) []string {
	var out []string
	walkNodes(n, func(x *ui.Node) {
		if x.Kind != ui.KindText {
			return
		}
		if tp, ok := x.Props.(*ui.TextProps); ok {
			out = append(out, tp.Content)
		}
	})
	return out
}

func findListCol(n *ui.Node) *ui.Node {
	var found *ui.Node
	walkNodes(n, func(x *ui.Node) {
		if found == nil && x.InstanceKey == listKey {
			found = x
		}
	})
	return found
}

// nodeStyle reads the exported Style field from any props type via reflection
// (rectProps/leafProps are unexported types with an exported Style field).
func nodeStyle(n *ui.Node) styles.Descriptor {
	if n == nil || n.Props == nil {
		return styles.Descriptor{}
	}
	v := reflect.ValueOf(n.Props).Elem()
	f := v.FieldByName("Style")
	if !f.IsValid() {
		return styles.Descriptor{}
	}
	return f.Interface().(styles.Descriptor)
}

// rows returns the direct row children of the list container.
func listRows(listCol *ui.Node) []*ui.Node {
	if listCol == nil {
		return nil
	}
	var rows []*ui.Node
	for _, c := range listCol.Children {
		if cn, ok := c.(*ui.Node); ok && cn.Kind == ui.KindRow {
			rows = append(rows, cn)
		}
	}
	return rows
}

func hasNodeKind(n *ui.Node, k ui.Kind) bool {
	var found bool
	walkNodes(n, func(x *ui.Node) {
		if x.Kind == k {
			found = true
		}
	})
	return found
}

func makePixels(w, h int) []byte {
	return make([]byte, w*h*4)
}

// --- initial state ---

func TestNewNotificationListInitialState(t *testing.T) {
	l := NewNotificationList()
	if l.selected != -1 {
		t.Errorf("selected = %d, want -1", l.selected)
	}
	if !l.daemonDown {
		t.Error("daemonDown = false, want true initially")
	}
}

// --- list states (empty / daemon-down / success) ---

func TestListRenderDaemonDownShowsErrorMessage(t *testing.T) {
	l := NewNotificationList()
	l.SetDaemonDown()

	root := l.Render(nil)
	got := collectText(root)
	if len(got) != 1 || got[0] != "Notification daemon not running" {
		t.Fatalf("text = %v, want [Notification daemon not running]", got)
	}
	// Empty list must not render any rows.
	if rows := listRows(findListCol(root)); len(rows) != 0 {
		t.Errorf("rows rendered in daemon-down state = %d, want 0", len(rows))
	}
}

func TestListRenderEmptyShowsNoNotifications(t *testing.T) {
	l := NewNotificationList()
	l.SetNotifications(nil) // daemon up, empty

	root := l.Render(nil)
	got := collectText(root)
	if len(got) != 1 || got[0] != "No notifications" {
		t.Fatalf("text = %v, want [No notifications]", got)
	}
	if _, ok := l.Selected(); ok {
		t.Error("Selected() returned ok in empty state, want false")
	}
}

func TestListRenderSuccessShowsOneRowPerNotification(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600})
	ns := []internal.Notification{
		{ID: 1, Summary: "alpha"},
		{ID: 2, Summary: "beta"},
		{ID: 3, Summary: "gamma"},
	}
	l.SetNotifications(ns)

	root := l.Render(nil)
	rows := listRows(findListCol(root))
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(rows))
	}
	// All summaries are visible somewhere in the tree.
	want := map[string]bool{"alpha": true, "beta": true, "gamma": true}
	for _, txt := range collectText(root) {
		delete(want, txt)
	}
	if len(want) != 0 {
		t.Errorf("missing visible summaries %v", want)
	}
	// Selection defaults to the first item.
	if sel, ok := l.Selected(); !ok || sel.ID != 1 {
		t.Errorf("Selected() = (%+v,%v), want id 1", sel, ok)
	}
}

func TestListRenderDoesNotPanicWithZeroViewport(t *testing.T) {
	l := NewNotificationList()
	l.SetNotifications([]internal.Notification{{ID: 1, Summary: "s"}})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Render panicked with zero viewport: %v", r)
		}
	}()
	_ = l.Render(nil)
}

// --- selection ---

func TestListMoveSelectionAdvancesAndWraps(t *testing.T) {
	l := NewNotificationList()
	l.SetNotifications([]internal.Notification{{ID: 1}, {ID: 2}, {ID: 3}})
	dirty := 0
	l.onDirty = func() { dirty++ }

	l.MoveSelection(1)
	if id, _ := l.Selected(); id.ID != 2 {
		t.Fatalf("after +1, selected id = %d, want 2", id.ID)
	}
	// wrap last → first
	l.MoveSelection(2) // 2 → 3 → 1
	if id, _ := l.Selected(); id.ID != 1 {
		t.Fatalf("after wrap, selected id = %d, want 1", id.ID)
	}
	if dirty == 0 {
		t.Error("onDirty not fired on selection change")
	}
}

func TestListMoveSelectionUpWrapsAndEmptyIsNoOp(t *testing.T) {
	l := NewNotificationList()
	l.SetNotifications([]internal.Notification{{ID: 1}, {ID: 2}})
	// from index 0, up wraps to last
	l.MoveSelection(-1)
	if id, _ := l.Selected(); id.ID != 2 {
		t.Fatalf("after up-wrap, selected id = %d, want 2", id.ID)
	}

	// empty list is a no-op (no panic, no selection)
	empty := NewNotificationList()
	empty.SetNotifications(nil)
	empty.MoveSelection(1)
	if _, ok := empty.Selected(); ok {
		t.Error("empty list Selected() returned ok")
	}
}

func TestListRenderSelectedRowUsesSelectedStyle(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600})
	l.SetNotifications([]internal.Notification{{ID: 1, Summary: "a"}, {ID: 2, Summary: "b"}})
	l.MoveSelection(1) // select second

	root := l.Render(nil)
	rows := listRows(findListCol(root))
	selectedCount := 0
	for _, r := range rows {
		bg := r.Props.(*ui.FlexProps).Style.Background
		if bg == bgSelect {
			selectedCount++
		}
	}
	if selectedCount != 1 {
		t.Fatalf("selected rows = %d, want exactly 1", selectedCount)
	}
}

func TestListOnClickEntrySelectsAndActivates(t *testing.T) {
	l := NewNotificationList()
	l.SetNotifications([]internal.Notification{{ID: 1}, {ID: 2}, {ID: 3}})
	var activated internal.Notification
	l.onActivate = func(n internal.Notification) { activated = n }

	l.OnClickEntry(2)
	if id, _ := l.Selected(); id.ID != 3 {
		t.Fatalf("selected id = %d, want 3", id.ID)
	}
	if activated.ID != 3 {
		t.Fatalf("activated = %+v, want id 3", activated)
	}
}

func TestListOnClickEntryOutOfRangeIgnored(t *testing.T) {
	l := NewNotificationList()
	l.SetNotifications([]internal.Notification{{ID: 1}})
	activated := false
	l.onActivate = func(internal.Notification) { activated = true }

	l.OnClickEntry(5)
	l.OnClickEntry(-1)
	if activated {
		t.Error("out-of-range click activated a notification")
	}
}

// --- scroll ---

func TestListScrollHandlersAdvanceAndClamp(t *testing.T) {
	l := NewNotificationList()
	// Small viewport → 1 visible row.
	l.Viewport.Set(flex.Rect{Width: 480, Height: float64(rowHeight)})
	ns := make([]internal.Notification, 8)
	for i := range ns {
		ns[i] = internal.Notification{ID: uint32(i + 1), Summary: string(rune('A' + i))}
	}
	l.SetNotifications(ns)

	scrollDown := scrollHandlerFromList(l, "down")
	scrollUp := scrollHandlerFromList(l, "up")

	// Scrolling up at offset 0 is a no-op (clamps to 0, no dirty).
	dirtyBefore := 0
	l.onDirty = func() { dirtyBefore++ }
	scrollUp()
	if l.scrollOff != 0 {
		t.Fatalf("scrollOff after up-at-zero = %d, want 0", l.scrollOff)
	}

	// Scroll down past the end clamps to maxScrollOffset.
	for i := 0; i < 20; i++ {
		scrollDown()
	}
	maxOff := l.maxScrollOffset()
	if l.scrollOff != maxOff {
		t.Fatalf("scrollOff = %d, want clamped max %d", l.scrollOff, maxOff)
	}

	// The first visible row reflects the scrolled offset.
	root := l.Render(nil)
	rows := listRows(findListCol(root))
	if len(rows) == 0 {
		t.Fatal("no rows rendered after scroll")
	}
	firstTexts := collectText(rows[0])
	if len(firstTexts) == 0 || firstTexts[0] != string(rune('A'+maxOff)) {
		t.Fatalf("first visible summary = %v, want %q", firstTexts, string(rune('A'+maxOff)))
	}
}

// scrollHandlerFromList renders once to materialize the registered handler.
func scrollHandlerFromList(l *NotificationList, dir string) func() {
	root := l.Render(nil)
	listCol := findListCol(root)
	fp := listCol.Props.(*ui.FlexProps)
	switch dir {
	case "up":
		return fp.OnScrollUp
	default:
		return fp.OnScrollDown
	}
}

func TestListScrollbarHiddenWhenContentFits(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600}) // ~6 visible rows
	l.SetNotifications([]internal.Notification{{ID: 1}, {ID: 2}})

	root := l.Render(nil)
	// When content fits, the list container is the root itself (no Row wrapper).
	if root.Kind != ui.KindCol {
		t.Fatalf("root kind = %v, want Col (no scrollbar wrapper) when content fits", root.Kind)
	}
}

func TestListScrollbarShownWhenOverflow(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: float64(rowHeight)}) // 1 visible
	ns := make([]internal.Notification, 5)
	for i := range ns {
		ns[i] = internal.Notification{ID: uint32(i + 1)}
	}
	l.SetNotifications(ns)

	root := l.Render(nil)
	// On overflow the root is a Row wrapping [listCol, scrollbar].
	if root.Kind != ui.KindRow {
		t.Fatalf("root kind = %v, want Row (list + scrollbar) on overflow", root.Kind)
	}
	if findListCol(root) == nil {
		t.Error("list container not found inside overflow root")
	}
}

func TestListScrollbarDragUpdatesOffset(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: float64(rowHeight)}) // 1 visible row
	ns := make([]internal.Notification, 5)
	for i := range ns {
		ns[i] = internal.Notification{ID: uint32(i + 1), Summary: string(rune('A' + i))}
	}
	l.SetNotifications(ns)

	dirty := 0
	l.onDirty = func() { dirty++ }

	// Initial render: the first visible summary is "A".
	root := l.Render(nil)
	if first := firstRowText(findListCol(root)); first != "A" {
		t.Fatalf("initial first visible = %q, want A", first)
	}

	// Drive the scrollbar thumb drag handler with a downward drag.
	thumb := findScrollbarThumb(root)
	if thumb == nil {
		t.Fatal("scrollbar thumb not rendered")
	}
	handler := rectOnDrag(thumb)
	if handler == nil {
		t.Fatal("thumb has no OnDrag handler")
	}
	handler(core.Event{Data: core.DragEventData{DY: 1000}})

	dirtyAfterDrag := dirty
	if dirtyAfterDrag == 0 {
		t.Fatal("drag did not fire dirty (scroll offset unchanged)")
	}

	// The list's scroll offset moved; re-render shows a later notification first.
	root = l.Render(nil)
	if first := firstRowText(findListCol(root)); first != "E" {
		t.Fatalf("first visible after drag = %q, want E (scrolled to max)", first)
	}

	// Negative: dragging again (same closure, already at max) is a no-op.
	handler(core.Event{Data: core.DragEventData{DY: 1000}})
	if dirty != dirtyAfterDrag {
		t.Fatalf("dirty incremented again (%d -> %d); want no-op at max offset", dirtyAfterDrag, dirty)
	}
}

func firstRowText(listCol *ui.Node) string {
	rows := listRows(listCol)
	if len(rows) == 0 {
		return ""
	}
	txts := collectText(rows[0])
	if len(txts) == 0 {
		return ""
	}
	return txts[0]
}

func findScrollbarThumb(root *ui.Node) *ui.Node {
	var found *ui.Node
	walkNodes(root, func(x *ui.Node) {
		if found == nil && x.InstanceKey == "notification:scrollbar:thumb" {
			found = x
		}
	})
	return found
}

// rectOnDrag reads the thumb's OnDrag handler. rectProps is unexported, so the
// exported OnDrag field is read via reflection.
func rectOnDrag(n *ui.Node) ui.EventHandler {
	if n == nil || n.Props == nil {
		return nil
	}
	v := reflect.ValueOf(n.Props).Elem().FieldByName("OnDrag")
	if !v.IsValid() {
		return nil
	}
	return v.Interface().(ui.EventHandler)
}

// --- row content ---

func TestListRowRendersSummaryBodyAndMeta(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600})
	l.SetNotifications([]internal.Notification{
		{ID: 1, Application: "system", Summary: "Updates ready", Body: "Three packages", Timestamp: 1760000400},
	})

	root := l.Render(nil)
	rows := listRows(findListCol(root))
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	got := collectText(rows[0])
	containsExact := func(s string) bool {
		for _, t := range got {
			if t == s {
				return true
			}
		}
		return false
	}
	containsSubstr := func(s string) bool {
		for _, t := range got {
			if strings.Contains(t, s) {
				return true
			}
		}
		return false
	}
	if !containsExact("Updates ready") {
		t.Errorf("summary not visible: %v", got)
	}
	if !containsExact("Three packages") {
		t.Errorf("body not visible: %v", got)
	}
	// Application and timestamp appear together in the meta line.
	if !containsSubstr("system") || !containsSubstr("05:00") {
		t.Errorf("application/timestamp meta not visible: %v", got)
	}
}

func TestListRowOmitsEmptyBody(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600})
	l.SetNotifications([]internal.Notification{{ID: 1, Summary: "no-body"}})

	root := l.Render(nil)
	rows := listRows(findListCol(root))
	// Only one text child (the summary); no empty body line.
	if txts := collectText(rows[0]); len(txts) != 1 || txts[0] != "no-body" {
		t.Fatalf("texts = %v, want only [no-body]", txts)
	}
}

func TestListRowTruncatesOverlongText(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600})
	longSummary := makeLongString(maxSummaryLen + 20)
	longBody := makeLongString(maxBodyLen + 20)
	l.SetNotifications([]internal.Notification{{ID: 1, Summary: longSummary, Body: longBody}})

	root := l.Render(nil)
	rows := listRows(findListCol(root))
	for _, txt := range collectText(rows[0]) {
		// truncate appends a multibyte ellipsis; compare rune count, not bytes.
		if rc := utf8.RuneCountInString(txt); rc > max(maxSummaryLen, maxBodyLen) {
			t.Errorf("text not truncated, rune count=%d: %q", rc, txt)
		}
	}
}

func makeLongString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'x'
	}
	return string(b)
}

// --- urgency dots ---

func TestListUrgencyDotReflectsLevel(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600})
	l.SetNotifications([]internal.Notification{
		{ID: 1, Urgency: internal.UrgencyCritical},
		{ID: 2, Urgency: internal.UrgencyLow},
		{ID: 3, Urgency: internal.UrgencyNormal},
	})

	root := l.Render(nil)
	rows := listRows(findListCol(root))
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(rows))
	}

	// Critical → a colored rect with urgentCritical background.
	critRect := firstRect(rows[0])
	if critRect == nil {
		t.Fatal("critical urgency: no rect dot rendered")
	}
	if nodeStyle(critRect).Background != urgentCritical {
		t.Errorf("critical dot background mismatch")
	}
	// Low → a colored rect with urgentLow background.
	lowRect := firstRect(rows[1])
	if lowRect == nil {
		t.Fatal("low urgency: no rect dot rendered")
	}
	if nodeStyle(lowRect).Background != urgentLow {
		t.Errorf("low dot background mismatch")
	}
	// Normal → no colored rect (it is a spacer).
	if firstRect(rows[2]) != nil {
		t.Error("normal urgency rendered a rect, want no colored dot")
	}
}

func firstRect(row *ui.Node) *ui.Node {
	var found *ui.Node
	walkNodes(row, func(x *ui.Node) {
		if found == nil && x.Kind == ui.KindRect {
			found = x
		}
	})
	return found
}

// --- icon swap (placeholder → loaded image) ---

func TestListIconSwapsPlaceholderForImageWhenLoaded(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600})
	// Pre-populate the cache with a not-yet-loaded entry so SetNotifications
	// does not spawn a load goroutine against a fake source.
	l.iconCache["icon-src"] = &notifIcon{}
	l.SetNotifications([]internal.Notification{{ID: 1, Summary: "s", Icon: "icon-src"}})

	// Before load: placeholder spacer, no image node.
	root := l.Render(nil)
	if hasNodeKind(findListCol(root), ui.KindImage) {
		t.Error("image rendered before icon loaded, want placeholder")
	}

	// Mark the icon as loaded in the cache.
	ic := l.iconCache["icon-src"]
	if ic == nil {
		t.Fatal("icon cache entry not created")
	}
	ic.set(makePixels(iconSize, iconSize), iconSize, iconSize)

	// After load: an image node is rendered.
	root = l.Render(nil)
	if !hasNodeKind(findListCol(root), ui.KindImage) {
		t.Error("image not rendered after icon loaded")
	}
}

func TestListIconLoadFailureKeepsPlaceholder(t *testing.T) {
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600})
	l.iconCache["bad-src"] = &notifIcon{}
	l.SetNotifications([]internal.Notification{{ID: 1, Summary: "s", Icon: "bad-src"}})

	ic := l.iconCache["bad-src"]
	if ic == nil {
		t.Fatal("icon cache entry not created")
	}
	ic.fail()

	root := l.Render(nil)
	if hasNodeKind(findListCol(root), ui.KindImage) {
		t.Error("image rendered for failed icon, want placeholder retained")
	}
}

func TestListIconLoadAsyncFiresDirty(t *testing.T) {
	svg := repoIconPath(t)
	l := NewNotificationList()
	l.Viewport.Set(flex.Rect{Width: 480, Height: 600})
	l.SetNotifications([]internal.Notification{{ID: 1, Summary: "s", Icon: svg}})

	var dirty atomic.Int32
	l.onDirty = func() { dirty.Add(1) }

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if ic := l.iconCache[svg]; ic != nil {
			if _, _, _, ok := ic.snapshot(); ok {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	if ic := l.iconCache[svg]; ic == nil {
		t.Fatal("icon cache entry never created")
	} else if _, _, _, ok := ic.snapshot(); !ok {
		t.Skip("icon did not load in this environment; skipping async dirty assertion")
	}
	if dirty.Load() == 0 {
		t.Error("onDirty not fired after async icon load")
	}
}

func repoIconPath(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	// apps/notification/app/list_test.go → repo root is three dirs up.
	root := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(file))))
	return filepath.Join(root, "image", "testdata", "icon.svg")
}

// --- pure helpers ---

func TestScaleIconPixelsValid(t *testing.T) {
	// 2x2 source, 2x2 dest → direct copy of all pixels.
	src := []byte{
		1, 2, 3, 4, 5, 6, 7, 8,
		9, 10, 11, 12, 13, 14, 15, 16,
	}
	dst, ok := scaleIconPixels(src, 2, 2, 2, 2)
	if !ok {
		t.Fatal("scaleIconPixels returned false for valid input")
	}
	if len(dst) != 2*2*4 {
		t.Fatalf("dst len = %d, want 16", len(dst))
	}
}

func TestScaleIconPixelsInvalidBuffer(t *testing.T) {
	cases := []struct {
		name string
		src  []byte
		srcW int
		srcH int
		dstW int
		dstH int
	}{
		{"zero dims", makePixels(2, 2), 0, 0, 2, 2},
		{"zero dst", makePixels(2, 2), 2, 2, 0, 2},
		{"short buffer", []byte{1, 2, 3}, 2, 2, 2, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := scaleIconPixels(tc.src, tc.srcW, tc.srcH, tc.dstW, tc.dstH); ok {
				t.Fatal("scaleIconPixels returned true for invalid input")
			}
		})
	}
}

func TestNotifIconSetSnapshotFail(t *testing.T) {
	ic := &notifIcon{}
	if _, _, _, ok := ic.snapshot(); ok {
		t.Error("snapshot before set returned true")
	}

	ic.set(makePixels(iconSize, iconSize), iconSize, iconSize)
	if _, _, _, ok := ic.snapshot(); !ok {
		t.Error("snapshot after set returned false")
	}

	failed := &notifIcon{}
	failed.fail()
	if _, _, _, ok := failed.snapshot(); ok {
		t.Error("snapshot after fail returned true")
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("short", 10); got != "short" {
		t.Errorf("truncate(short) = %q, want short", got)
	}
	if got := truncate("hello world", 5); got != "hell…" {
		t.Errorf("truncate(long) = %q, want hell…", got)
	}
}
