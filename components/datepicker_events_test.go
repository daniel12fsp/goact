package components

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"toolkit/styles"
	"toolkit/ui"
)

func findNodeByKey(n *ui.Node, key string) *ui.Node {
	if strings.Contains(string(n.InstanceKey), key) {
		return n
	}
	for _, c := range n.Children {
		cn, ok := c.(*ui.Node)
		if !ok {
			continue
		}
		if found := findNodeByKey(cn, key); found != nil {
			return found
		}
	}
	return nil
}

func countDots(n *ui.Node) int {
	if n == nil {
		return 0
	}
	count := 0
	if strings.Contains(string(n.InstanceKey), "dot:") {
		count++
	}
	for _, c := range n.Children {
		if cn, ok := c.(*ui.Node); ok {
			count += countDots(cn)
		}
	}
	return count
}

func TestDatePickerDayCellRendersEventDots(t *testing.T) {
	t.Parallel()
	red := styles.NewColor(255, 0, 0, 255)
	blue := styles.NewColor(0, 0, 255, 255)
	events := map[time.Time][]styles.Color{
		normalizeDate(time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)): {red, blue},
	}
	node := DatePicker(DatePickerConfig{
		InstanceKey: "datepicker",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Today:       time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Events:      events,
	})

	wrap := findNodeByKey(node, "daywrap:2026-06-15")
	if wrap == nil {
		t.Fatal("event day missing daywrap container")
	}
	if got := countDots(wrap); got != 2 {
		t.Errorf("event day dots = %d, want 2", got)
	}
	// The interactive button must still be present inside the wrapper.
	if findNodeByKey(wrap, "day:2026-06-15") == nil {
		t.Error("event day wrapper missing the interactive button")
	}
}

func TestDatePickerSelectedEventDotSitsOnSelectedBackground(t *testing.T) {
	t.Parallel()
	events := map[time.Time][]styles.Color{
		normalizeDate(time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC)): {styles.NewColor(47, 213, 245, 255)},
	}
	node := DatePicker(DatePickerConfig{
		InstanceKey: "datepicker",
		Selected:    time.Date(2026, 7, 3, 0, 0, 0, 0, time.UTC),
		ViewMonth:   time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		Events:      events,
	})
	wrap := findNodeByKey(node, "daywrap:2026-07-03")
	if wrap == nil {
		t.Fatal("selected event day missing daywrap container")
	}
	fp, ok := wrap.Props.(*ui.FlexProps)
	if !ok {
		t.Fatalf("selected event wrapper props = %T, want *ui.FlexProps", wrap.Props)
	}
	if fp.Style.Background != ui.RGBA(82, 174, 245, 255) || !fp.Style.Gradient.IsZero() || fp.Style.Border.Width != 0 {
		t.Fatalf("selected event wrapper style = %#v, want solid blue with no border", fp.Style)
	}
	if wrap.Item == nil || wrap.Item.Width != 42 || wrap.Item.Height != 42 {
		t.Fatalf("selected event wrapper size = %#v, want 42x42", wrap.Item)
	}
	if got := countDots(wrap); got != 1 {
		t.Fatalf("selected event dots = %d, want 1", got)
	}
}

func TestDatePickerNoEventDayIsPlainButton(t *testing.T) {
	t.Parallel()
	node := DatePicker(DatePickerConfig{
		InstanceKey: "datepicker",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Today:       time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Events:      map[time.Time][]styles.Color{}, // no events
	})
	if findNodeByKey(node, "daywrap:") != nil {
		t.Error("plain (no-event) day should not be wrapped")
	}
	// A normal day is still a plain Button leaf.
	day := findDatePickerDay(t, node, 10)
	if _, ok := day.Props.(*ui.ButtonProps); !ok {
		t.Errorf("no-event day props = %T, want ButtonProps", day.Props)
	}
}

func TestDatePickerDotsCollapseToSummary(t *testing.T) {
	t.Parallel()
	colors := []styles.Color{
		styles.NewColor(1, 0, 0, 255),
		styles.NewColor(2, 0, 0, 255),
		styles.NewColor(3, 0, 0, 255),
		styles.NewColor(4, 0, 0, 255), // 4 distinct → 3 dots + "+1"
	}
	events := map[time.Time][]styles.Color{
		normalizeDate(time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC)): colors,
	}
	node := DatePicker(DatePickerConfig{
		InstanceKey: "datepicker",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Today:       time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Events:      events,
	})
	wrap := findNodeByKey(node, "daywrap:2026-06-20")
	if wrap == nil {
		t.Fatal("event day missing daywrap container")
	}
	if got := countDots(wrap); got != 3 {
		t.Errorf("dots = %d, want 3 (collapsed)", got)
	}
	if findNodeByKey(wrap, "+1") == nil {
		// "+1" is rendered as Text; find by scanning text content.
		if !hasText(wrap, "+1") {
			t.Error("missing +1 overflow label")
		}
	}
	_ = strconv.Itoa // keep import if unused elsewhere
}

func hasText(n *ui.Node, want string) bool {
	if tp, ok := n.Props.(*ui.TextProps); ok && tp.Content == want {
		return true
	}
	for _, c := range n.Children {
		if cn, ok := c.(*ui.Node); ok && hasText(cn, want) {
			return true
		}
	}
	return false
}
