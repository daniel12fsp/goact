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

func TestDatePickerUsesFiveWeeksWhenMonthFits(t *testing.T) {
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
	})
	grid := node.Children[2].(*ui.Node)
	if len(grid.Children) != 5 {
		t.Fatalf("July 2026 rendered weeks = %d, want 5", len(grid.Children))
	}
	if findDatePickerDayInNode(grid, "3") == nil {
		t.Fatal("current-month day must remain rendered in compact grid")
	}
}

func TestDatePickerUsesSixWeeksWhenMonthNeedsIt(t *testing.T) {
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
	})
	grid := node.Children[2].(*ui.Node)
	if len(grid.Children) != 6 {
		t.Fatalf("March 2026 rendered weeks = %d, want 6", len(grid.Children))
	}
}

func TestDatePickerDefaultStylesMatchPopupReference(t *testing.T) {
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		Selected:    time.Date(2026, 6, 26, 0, 0, 0, 0, time.UTC),
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
	})
	fp := node.Props.(*ui.FlexProps)
	if fp.Style.Padding != [4]float64{} {
		t.Fatalf("container padding = %#v, want no inner chrome padding", fp.Style.Padding)
	}
	if !fp.Style.Gradient.IsZero() || !fp.Style.Shadow.IsZero() {
		t.Fatal("compact container chrome must be supplied by the popup shell")
	}
	if fp.Style.Background != ui.RGBA(31, 44, 64, 255) {
		t.Fatalf("container background = %v, want calendar panel fill", fp.Style.Background)
	}

	grid := node.Children[2].(*ui.Node)
	gp := grid.Props.(*ui.FlexProps)
	if gp.Style.Background != ui.RGBA(31, 44, 64, 255) {
		t.Fatalf("grid background = %v, want calendar panel fill", gp.Style.Background)
	}

	day := findDatePickerDay(t, node, 26)
	bp := day.Props.(*ui.ButtonProps)
	if bp.Style.Background != ui.RGBA(82, 174, 245, 255) || !bp.Style.Gradient.IsZero() || bp.Style.Border.Width != 0 {
		t.Fatalf("selected day style = %#v, want solid blue with no border", bp.Style)
	}
	if bp.Style.Foreground != ui.RGB(255, 255, 255) {
		t.Fatalf("selected foreground = %v, want white", bp.Style.Foreground)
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

func TestDatePickerSelectsAdjacentMonthDateAndChangesViewMonth(t *testing.T) {
	selected := time.Time{}
	viewMonth := time.Time{}
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		OnSelect: func(d time.Time) {
			selected = d
		},
		OnViewMonthChange: func(d time.Time) {
			viewMonth = d
		},
	})

	day := findNodeByInstanceKey(t, node, "dp:day:2026-06-30")
	if day == nil {
		t.Fatal("adjacent-month day node not found")
	}
	bp, ok := day.Props.(*ui.ButtonProps)
	if !ok {
		t.Fatalf("adjacent-month day props = %T, want ButtonProps", day.Props)
	}
	if bp.OnClick == nil {
		t.Fatal("adjacent-month day must have click handler")
	}
	bp.OnClick()

	wantSelected := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)
	if !sameDate(selected, wantSelected) {
		t.Fatalf("selected adjacent date = %s, want %s", selected, wantSelected)
	}
	if !sameMonth(viewMonth, wantSelected) {
		t.Fatalf("adjacent previous date view month = %s, want June 2026", viewMonth)
	}

	selected = time.Time{}
	viewMonth = time.Time{}
	day = findNodeByInstanceKey(t, node, "dp:day:2026-08-01")
	if day == nil {
		t.Fatal("next-month day node not found")
	}
	bp, ok = day.Props.(*ui.ButtonProps)
	if !ok {
		t.Fatalf("next-month day props = %T, want ButtonProps", day.Props)
	}
	if bp.OnClick == nil {
		t.Fatal("next-month day must have click handler")
	}
	bp.OnClick()

	wantSelected = time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	if !sameDate(selected, wantSelected) {
		t.Fatalf("selected next date = %s, want %s", selected, wantSelected)
	}
	if !sameMonth(viewMonth, wantSelected) {
		t.Fatalf("adjacent next date view month = %s, want August 2026", viewMonth)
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

func TestDatePickerButtonsHaveHoverAndPressedStates(t *testing.T) {
	node := DatePicker(DatePickerConfig{
		InstanceKey: "dp",
		ViewMonth:   time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC),
	})

	prev := findDatePickerHeaderButton(t, node, 0)
	if prev.Hover.IsZero() || prev.Pressed.IsZero() {
		t.Fatal("nav button must expose hover and pressed styles")
	}

	day := findDatePickerDay(t, node, 23)
	bp, ok := day.Props.(*ui.ButtonProps)
	if !ok {
		t.Fatalf("day props = %T, want ButtonProps", day.Props)
	}
	if bp.Hover.IsZero() || bp.Pressed.IsZero() {
		t.Fatal("day button must expose hover and pressed styles")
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

func findNodeByInstanceKey(t *testing.T, node *ui.Node, key ui.InstanceKey) *ui.Node {
	t.Helper()
	if node.InstanceKey == key {
		return node
	}
	for _, child := range node.Children {
		childNode, ok := child.(*ui.Node)
		if !ok {
			continue
		}
		if found := findNodeByInstanceKey(t, childNode, key); found != nil {
			return found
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
