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
	fg := &module.Color{R: 226, G: 232, B: 240, A: 255}
	root := &module.Node{Type: module.NodeContainer, Style: module.Style{Direction: "column", Padding: [4]int{16, 16, 16, 16}, Gap: 8}}
	text := func(label string, width int) *module.Node {
		return &module.Node{Type: module.NodeText, Text: label, Style: module.Style{Color: fg, FontSize: 14, Width: width, Height: 32, Padding: [4]int{6, 8, 6, 8}}}
	}
	header := &module.Node{Type: module.NodeContainer, Style: module.Style{Direction: "row", Gap: 4}}
	for _, action := range []struct{ label, event string }{{"‹", "previous"}, {month.Format("January 2006"), ""}, {"›", "next"}} {
		width := 36
		if action.event == "" {
			width = 200
		}
		node := text(action.label, width)
		node.Interactive, node.EventPayload = action.event != "", action.event
		if node.Interactive {
			node.Style.Background = &module.Color{R: 51, G: 65, B: 85, A: 255}
			node.Style.BorderRadius = 8
		}
		header.Children = append(header.Children, node)
	}
	root.Children = append(root.Children, header)
	week := &module.Node{Type: module.NodeContainer, Style: module.Style{Direction: "row", Gap: 4}}
	for _, day := range []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"} {
		week.Children = append(week.Children, text(day, 36))
	}
	root.Children = append(root.Children, week)
	start := (int(month.Weekday()) + 6) % 7
	days := month.AddDate(0, 1, -1).Day()
	for row := 0; row < 6; row++ {
		line := &module.Node{Type: module.NodeContainer, Style: module.Style{Direction: "row", Gap: 4}}
		for col := 0; col < 7; col++ {
			day := row*7 + col - start + 1
			label := ""
			if day > 0 && day <= days {
				label = strconv.Itoa(day)
			}
			cell := text(label, 36)
			if calendarToday(today, month, day) {
				cell.Style.Background = &module.Color{R: 99, G: 102, B: 241, A: 255}
				cell.Style.Color = &module.Color{R: 255, G: 255, B: 255, A: 255}
				cell.Style.BorderRadius = 10
			}
			line.Children = append(line.Children, cell)
		}
		root.Children = append(root.Children, line)
	}
	return root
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
