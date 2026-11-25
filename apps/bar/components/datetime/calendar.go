package datetime

import (
	"strconv"
	"strings"
	"time"

	module "bar/components"
)

// calendarView keeps navigation and highlighting local to the opened calendar.
func calendarView(today time.Time, offset int) *module.Node {
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location()).AddDate(0, offset, 0)
	fg := &module.Color{R: 239, G: 241, B: 247, A: 255}
	muted := &module.Color{R: 145, G: 153, B: 174, A: 255}
	root := &module.Node{Type: module.NodeContainer, Style: module.Style{
		Direction: "column", Align: "stretch", Padding: [4]int{12, 12, 12, 12}, Gap: 4,
		Background:  &module.Color{R: 23, G: 29, B: 42, A: 247},
		BorderColor: &module.Color{R: 112, G: 121, B: 140, A: 155}, BorderWidth: 1, BorderRadius: 14,
	}}
	text := func(label string, width int) *module.Node {
		return calendarLabel(label, width, 44, 18, fg)
	}
	header := &module.Node{Type: module.NodeContainer, Style: module.Style{Direction: "row", Align: "center", Justify: "space-between", Width: 364, Height: 48}}
	for _, action := range []struct{ label, event string }{{"‹", "previous"}, {month.Format("January 2006"), ""}, {"›", "next"}} {
		width := 36
		if action.event == "" {
			width = 264
		}
		node := text(action.label, width)
		node.Interactive, node.EventPayload = action.event != "", action.event
		if node.Interactive {
			node.Style.Width, node.Style.Height = 34, 34
			node.Style.Background = &module.Color{R: 53, G: 65, B: 80, A: 175}
			calendarLabelColor(node, &module.Color{R: 177, G: 190, B: 213, A: 255})
			node.Children[0].Style.FontSize = 26
			node.Style.BorderColor = &module.Color{R: 128, G: 141, B: 160, A: 90}
			node.Style.BorderWidth = 1
			node.Style.BorderRadius = 9
		} else {
			node.Children[0].Style.FontSize = 20
			node.Children[0].Style.FontWeight = 600
		}
		header.Children = append(header.Children, node)
	}
	root.Children = append(root.Children, header)
	week := &module.Node{Type: module.NodeContainer, Style: module.Style{Direction: "row", Gap: 0}}
	for _, day := range []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"} {
		cell := calendarLabel(day, 52, 40, 16, muted)
		week.Children = append(week.Children, cell)
	}
	root.Children = append(root.Children, week, &module.Node{Type: module.NodeContainer, Style: module.Style{Width: 364, Height: 1, Background: &module.Color{R: 102, G: 113, B: 134, A: 80}}})
	start := (int(month.Weekday()) + 6) % 7
	days := month.AddDate(0, 1, -1).Day()
	for row := 0; row < 6; row++ {
		line := &module.Node{Type: module.NodeContainer, Style: module.Style{Direction: "row", Gap: 0}}
		for col := 0; col < 7; col++ {
			day := row*7 + col - start + 1
			label := ""
			if day > 0 && day <= days {
				label = strconv.Itoa(day)
			}
			cell := text(label, 52)
			styleCalendarDay(cell, col, calendarToday(today, month, day))
			line.Children = append(line.Children, cell)
		}
		root.Children = append(root.Children, line)
	}
	footer := &module.Node{Type: module.NodeContainer, Style: module.Style{Direction: "row", Justify: "space-between", Width: 224, Padding: [4]int{0, 0, 0, 140}}}
	for _, action := range []struct{ label, event string }{{"Today", "today"}, {"Clear", "clear"}} {
		button := text(action.label, 72)
		calendarLabelColor(button, muted)
		button.Interactive, button.EventPayload = true, action.event
		footer.Children = append(footer.Children, button)
	}
	root.Children = append(root.Children, footer)
	return root
}

// Center intrinsic-width text inside fixed-size cells. Text padding otherwise
// increases measured widths and makes single-digit columns uneven.
func calendarLabel(label string, width, height, size int, color *module.Color) *module.Node {
	return &module.Node{Type: module.NodeContainer, Text: label,
		Style:    module.Style{Width: width, Height: height, Direction: "row", Justify: "center", Align: "center", Color: color},
		Children: []*module.Node{{Type: module.NodeText, Text: label, Style: module.Style{FontSize: size, Color: color}}},
	}
}

func calendarLabelColor(node *module.Node, color *module.Color) {
	node.Style.Color = color
	for _, child := range node.Children {
		child.Style.Color = color
	}
}

func styleCalendarDay(cell *module.Node, col int, today bool) {
	if col >= 5 {
		calendarLabelColor(cell, &module.Color{R: 148, G: 140, B: 151, A: 255})
	}
	if today {
		cell.Style.Background = &module.Color{R: 76, G: 83, B: 235, A: 255}
		calendarLabelColor(cell, &module.Color{R: 255, G: 255, B: 255, A: 255})
		cell.Style.Width, cell.Style.Height = 38, 38
		cell.Style.Margin = [4]int{2, 6, 2, 6}
		cell.Style.BorderRadius = 12
		cell.Style.BorderWidth = 1
		cell.Style.BorderColor = &module.Color{R: 127, G: 133, B: 255, A: 220}
	}
}

func calendarToday(today, month time.Time, day int) bool {
	return day == today.Day() && month.Month() == today.Month() && month.Year() == today.Year()
}

// calendarPopup shows the local month, Monday first, with today bracketed.
func calendarPopup(now time.Time) string {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	days := first.AddDate(0, 1, -1).Day()
	offset := (int(first.Weekday()) + 6) % 7
	lines := []string{now.Format("January 2006"), "Mo\tTu\tWe\tTh\tFr\tSa\tSu"}
	for start := -offset + 1; start <= days; start += 7 {
		cells := make([]string, 7)
		for col := range cells {
			day := start + col
			if day < 1 || day > days {
				continue
			}
			cells[col] = strconv.Itoa(day)
			if day == now.Day() {
				cells[col] = "[" + cells[col] + "]"
			}
		}
		lines = append(lines, strings.Join(cells, "\t"))
	}
	return strings.Join(lines, "\n")
}
