package components

import (
	"context"
	"math"
	"strconv"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/render"
	"toolkit/ui"
)

func TestDatePickerGridStartsOnMonday(t *testing.T) {
	start := datePickerGridStart(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	want := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	if !start.Equal(want) {
		t.Fatalf("grid start = %s, want %s", start, want)
	}

	start = datePickerGridStart(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	want = time.Date(2026, 2, 23, 0, 0, 0, 0, time.UTC)
	if !start.Equal(want) {
		t.Fatalf("sunday month grid start = %s, want %s", start, want)
	}
}

func TestDatePickerCellsIncludeLeapDay(t *testing.T) {
	cfg := DatePickerConfig{ViewMonth: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)}
	model := resolveDatePickerModel(cfg)
	cells := datePickerCells(cfg, model)
	found := false
	for _, cell := range cells {
		if sameDate(cell.Date, time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC)) && cell.InCurrentMonth {
			found = true
		}
	}
	if !found {
		t.Fatal("February 2024 cells must include leap day")
	}
}

func TestDatePickerMinMaxAndCustomDisabled(t *testing.T) {
	cfg := DatePickerConfig{
		ViewMonth: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		MinDate:   time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC),
		MaxDate:   time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC),
		DisabledDate: func(d time.Time) bool {
			return d.Day() == 15
		},
	}
	model := resolveDatePickerModel(cfg)
	if !datePickerDateDisabled(cfg, time.Date(2026, 6, 9, 0, 0, 0, 0, time.UTC), model.viewMonth) {
		t.Fatal("date before min must be disabled")
	}
	if !datePickerDateDisabled(cfg, time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC), model.viewMonth) {
		t.Fatal("date after max must be disabled")
	}
	if !datePickerDateDisabled(cfg, time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC), model.viewMonth) {
		t.Fatal("custom disabled date must be disabled")
	}
	if datePickerDateDisabled(cfg, time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC), model.viewMonth) {
		t.Fatal("in-range non-custom date must be enabled")
	}
}

func TestDatePickerDefaultStylesMatchPopupReference(t *testing.T) {
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		Selected:    time.Date(2026, 6, 26, 0, 0, 0, 0, time.UTC),
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
	})
	fp := node.Props.(*ui.FlexProps)
	if fp.Style.Padding != [4]float64{28, 28, 28, 28} {
		t.Fatalf("container padding = %#v, want 28 on all sides", fp.Style.Padding)
	}
	if fp.Style.Gradient.IsZero() {
		t.Fatal("container must use dark glass gradient")
	}
	if fp.Style.Shadow.Blur < 40 {
		t.Fatalf("container shadow blur = %f, want soft popup shadow", fp.Style.Shadow.Blur)
	}
	if fp.Focused.Radius != 10 || fp.Focused.Border.Width != 1 {
		t.Fatalf("container focus style = radius %f border %#v, want popup rectangle focus not day-cell oval", fp.Focused.Radius, fp.Focused.Border)
	}
	if fp.FocusVisible.Radius != 10 || fp.FocusVisible.Border.Width != 1 {
		t.Fatalf("container focus-visible style = radius %f border %#v, want popup rectangle focus not day-cell oval", fp.FocusVisible.Radius, fp.FocusVisible.Border)
	}

	grid := node.Children[2].(*ui.Node)
	gp := grid.Props.(*ui.FlexProps)
	if gp.Style.Background != ui.RGBA(45, 61, 82, 135) {
		t.Fatalf("grid background = %v, want translucent blue panel", gp.Style.Background)
	}
	if gp.Style.Radius != 8 {
		t.Fatalf("grid radius = %f, want 8", gp.Style.Radius)
	}

	day := findDatePickerDay(t, node, 26)
	bp := day.Props.(*ui.ButtonProps)
	if bp.Style.Border.Color != ui.RGB(94, 234, 212) || bp.Style.Border.Width != 3 {
		t.Fatalf("selected border = %#v, want teal 3px ring", bp.Style.Border)
	}
	if bp.Style.Shadow.Blur != 22 {
		t.Fatalf("selected shadow blur = %f, want 22", bp.Style.Shadow.Blur)
	}
}

func TestDatePickerHeaderCentersMonthYear(t *testing.T) {
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
	})
	tree, _, err := ui.ConvertWithMountScope(node, context.Background(), nil, nil, ui.NewMountScope())
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	pos, _ := layout.LayoutNode(&tree.Root, flex.Rect{Width: datePickerDefaultWidth, Height: datePickerDefaultHeight})
	header := findPositionedNode(t, pos, "dp:header")
	month := findPositionedNode(t, pos, "dp:month")
	headerCenter := header.Rect.X + header.Rect.Width/2
	monthCenter := month.Rect.X + month.Rect.Width/2
	if math.Abs(monthCenter-headerCenter) > 0.5 {
		t.Fatalf("month center = %.1f, want header center %.1f", monthCenter, headerCenter)
	}
}

func TestDatePickerRendersAndSelectsEnabledDate(t *testing.T) {
	selected := time.Time{}
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Today:       time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC),
		OnSelect: func(d time.Time) {
			selected = d
		},
	})
	if node == nil || node.Kind != ui.KindCol {
		t.Fatalf("DatePicker root = %#v, want col", node)
	}
	day := findDatePickerDay(t, node, 23)
	bp, ok := day.Props.(*ui.ButtonProps)
	if !ok {
		t.Fatalf("day props = %T, want ButtonProps", day.Props)
	}
	if bp.OnClick == nil {
		t.Fatal("enabled day must have click handler")
	}
	bp.OnClick()
	if !sameDate(selected, time.Date(2026, 6, 23, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("selected = %s, want 2026-06-23", selected)
	}
}

func TestDatePickerDoesNotSelectDisabledDate(t *testing.T) {
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		MinDate:     time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC),
		OnSelect: func(time.Time) {
			t.Fatal("disabled date must not call OnSelect")
		},
	})
	day := findDatePickerDay(t, node, 9)
	bp, ok := day.Props.(*ui.ButtonProps)
	if !ok {
		t.Fatalf("day props = %T, want ButtonProps", day.Props)
	}
	if bp.OnClick != nil {
		t.Fatal("disabled day must not have click handler")
	}
}

func TestDatePickerKeyboardNavigationAndClose(t *testing.T) {
	focused := time.Time{}
	viewMonth := time.Time{}
	closed := false
	selected := time.Time{}
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		Focused:     time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC),
		OnFocusedDateChange: func(d time.Time) {
			focused = d
		},
		OnViewMonthChange: func(d time.Time) {
			viewMonth = d
		},
		OnClose: func() {
			closed = true
		},
		OnSelect: func(d time.Time) {
			selected = d
		},
	})
	fp, ok := node.Props.(*ui.FlexProps)
	if !ok || fp.OnKeyDown == nil {
		t.Fatalf("root props = %T, want key handler", node.Props)
	}

	fp.OnKeyDown(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "ArrowRight"}})
	if !sameDate(focused, time.Date(2026, 6, 25, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("focused after ArrowRight = %s, want 2026-06-25", focused)
	}

	fp.OnKeyDown(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "PageDown"}})
	if !sameMonth(viewMonth, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("viewMonth after PageDown = %s, want July 2026", viewMonth)
	}

	fp.OnKeyDown(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Enter"}})
	if !sameDate(selected, time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("selected after Enter = %s, want 2026-06-24", selected)
	}

	fp.OnKeyDown(core.Event{Type: core.EventKeyDown, Data: core.KeyEventData{Key: "Escape"}})
	if !closed {
		t.Fatal("Escape must call OnClose")
	}
}

func TestDatePickerNavButtonsUseVisibleASCIIAndChangeMonth(t *testing.T) {
	viewMonth := time.Time{}
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		OnViewMonthChange: func(d time.Time) {
			viewMonth = d
		},
	})

	prev := findDatePickerHeaderButton(t, node, 0)
	if prev.Label != "<" {
		t.Fatalf("prev label = %q, want <", prev.Label)
	}
	prev.OnClick()
	if !sameMonth(viewMonth, time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("prev month = %s, want May 2026", viewMonth)
	}

	viewMonth = time.Time{}
	node = DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		OnViewMonthChange: func(d time.Time) {
			viewMonth = d
		},
	})
	next := findDatePickerHeaderButton(t, node, 2)
	if next.Label != ">" {
		t.Fatalf("next label = %q, want >", next.Label)
	}
	next.OnClick()
	if !sameMonth(viewMonth, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("next month = %s, want July 2026", viewMonth)
	}
}

func TestDatePickerNavButtonsHandleQueuedClicks(t *testing.T) {
	viewMonth := time.Time{}
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
		OnViewMonthChange: func(d time.Time) {
			viewMonth = d
		},
	})

	next := findDatePickerHeaderButton(t, node, 2)
	next.OnClick()
	next.OnClick()
	if !sameMonth(viewMonth, time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("queued next clicks month = %s, want August 2026", viewMonth)
	}
}

func findDatePickerDay(t *testing.T, node *ui.Node, day int) *ui.Node {
	t.Helper()
	if dayNode := findDatePickerDayInNode(node, strconv.Itoa(day)); dayNode != nil {
		return dayNode
	}
	t.Fatalf("day %d not found", day)
	return nil
}

func findDatePickerDayInNode(node *ui.Node, label string) *ui.Node {
	if bp, ok := node.Props.(*ui.ButtonProps); ok && bp.Label == label {
		return node
	}
	for _, child := range node.Children {
		childNode, ok := child.(*ui.Node)
		if !ok {
			continue
		}
		if dayNode := findDatePickerDayInNode(childNode, label); dayNode != nil {
			return dayNode
		}
	}
	return nil
}

func findPositionedNode(t *testing.T, nodes []layout.PositionedNode, key render.InstanceKey) layout.PositionedNode {
	t.Helper()
	for _, node := range nodes {
		if node.Node.InstanceKey == key {
			return node
		}
	}
	t.Fatalf("positioned node %q not found", key)
	return layout.PositionedNode{}
}

func findDatePickerHeaderButton(t *testing.T, node *ui.Node, index int) *ui.ButtonProps {
	t.Helper()
	header, ok := node.Children[0].(*ui.Node)
	if !ok {
		t.Fatalf("header = %T, want *ui.Node", node.Children[0])
	}
	button, ok := header.Children[index].(*ui.Node)
	if !ok {
		t.Fatalf("header child %d = %T, want *ui.Node", index, header.Children[index])
	}
	props, ok := button.Props.(*ui.ButtonProps)
	if !ok {
		t.Fatalf("header child %d props = %T, want ButtonProps", index, button.Props)
	}
	if props.OnClick == nil {
		t.Fatalf("header child %d must have click handler", index)
	}
	return props
}
