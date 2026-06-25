package components

import (
	"strconv"
	"testing"
	"time"

	"toolkit/core"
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

	next := findDatePickerHeaderButton(t, node, 2)
	if next.Label != ">" {
		t.Fatalf("next label = %q, want >", next.Label)
	}
	next.OnClick()
	if !sameMonth(viewMonth, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("next month = %s, want July 2026", viewMonth)
	}
}

func findDatePickerDay(t *testing.T, node *ui.Node, day int) *ui.Node {
	t.Helper()
	for i := 2; i < len(node.Children); i++ {
		week, ok := node.Children[i].(*ui.Node)
		if !ok {
			continue
		}
		for _, child := range week.Children {
			dayNode, ok := child.(*ui.Node)
			if !ok {
				continue
			}
			bp, ok := dayNode.Props.(*ui.ButtonProps)
			if ok && bp.Label == strconv.Itoa(day) {
				return dayNode
			}
		}
	}
	t.Fatalf("day %d not found", day)
	return nil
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
