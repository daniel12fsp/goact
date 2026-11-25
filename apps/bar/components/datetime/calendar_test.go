package datetime

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestCalendarPopup(t *testing.T) {
	tests := []struct {
		name        string
		date        time.Time
		first, last string
		rows        int
	}{
		{"leap February", time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC), "\t\t\t1\t2\t3\t4", "26\t27\t28\t[29]\t\t\t", 7},
		{"Monday start", time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC), "[1]\t2\t3\t4\t5\t6\t7", "29\t30\t\t\t\t\t", 7},
		{"six weeks", time.Date(2026, 3, 31, 12, 0, 0, 0, time.UTC), "\t\t\t\t\t\t1", "30\t[31]\t\t\t\t\t", 8},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calendarPopup(tt.date)
			lines := strings.Split(got, "\n")
			if len(lines) != tt.rows || lines[0] != tt.date.Format("January 2006") || lines[1] != "Mo\tTu\tWe\tTh\tFr\tSa\tSu" || lines[2] != tt.first || lines[len(lines)-1] != tt.last {
				t.Fatalf("unexpected calendar: %q", got)
			}
		})
	}
}

func TestDatetimeRendersCalendarPopup(t *testing.T) {
	tree, err := New().Render(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tree.Root.Popup, "Mo\tTu\tWe\tTh\tFr\tSa\tSu") || tree.Root.Tooltip != "" || !tree.Root.Interactive || tree.Root.EventPayload == "" {
		t.Fatalf("missing click popup: %+v", tree.Root)
	}
}
