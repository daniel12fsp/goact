package datetime

import (
	"testing"
	"time"
)

func TestCalendarNavigationAndTodayStyle(t *testing.T) {
	today := time.Date(2026, time.January, 31, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		offset      int
		title       string
		highlighted int
	}{{-1, "December 2025", 0}, {0, "January 2026", 1}, {1, "February 2026", 0}, {12, "January 2027", 0}} {
		view := calendarView(today, tc.offset)
		header := view.Children[0]
		if header.Children[1].Text != tc.title {
			t.Fatalf("offset %d: title %q", tc.offset, header.Children[1].Text)
		}
		if got := header.Children[0].EventPayload + "/" + header.Children[2].EventPayload; got != "previous/next" {
			t.Fatal("missing navigation buttons")
		}
		count := 0
		for _, row := range view.Children[2:] {
			for _, cell := range row.Children {
				if cell.Style.Background != nil {
					count++
					if cell.Text != "31" || cell.Style.BorderRadius == 0 {
						t.Fatal("incorrect today highlight")
					}
				}
			}
		}
		if count != tc.highlighted {
			t.Fatalf("offset %d: highlighted %d days", tc.offset, count)
		}
	}
}
