package bar

import (
	"testing"
	"time"

	"toolkit/render"
	"toolkit/testkit"

	hbar "toolkit/headless/bar"
)

// ──────────────────────────────────────────────
// Datetime segment — default format
// ──────────────────────────────────────────────

func TestDatetimeSegmentDefaultFormat(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 15, 4, 5, 0, time.UTC))
	svc := hbar.NewFakeClockService(clk, time.Kitchen)
	seg := NewDatetimeSegment(svc)

	seg.Poll()
	node := seg.Render()

	// Container is a View.
	if node.Kind != render.KindView {
		t.Errorf("node.Kind: want %d (KindView), got %d", render.KindView, node.Kind)
	}
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(node.Children))
	}

	// Single child: text node with formatted time.
	txt := node.Children[0]
	if txt.Kind != render.KindText {
		t.Errorf("text.Kind: want %d (KindText), got %d", render.KindText, txt.Kind)
	}
	if string(txt.Actions["content"]) != "3:04PM" {
		t.Errorf("text content: want %q, got %q", "3:04PM", string(txt.Actions["content"]))
	}
}

// ──────────────────────────────────────────────
// Datetime segment — format change updates on next poll
// ──────────────────────────────────────────────

func TestDatetimeSegmentFormatChangeNextPoll(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 12, 0, 0, 0, time.UTC))
	svc := hbar.NewFakeClockService(clk, time.RFC3339)
	seg := NewDatetimeSegment(svc)

	// First poll at 12:00:00 UTC.
	seg.Poll()
	node := seg.Render()
	txt := node.Children[0]
	if string(txt.Actions["content"]) != "2026-05-26T12:00:00Z" {
		t.Errorf("first poll: want %q, got %q", "2026-05-26T12:00:00Z", string(txt.Actions["content"]))
	}

	// Advance clock by 1 hour.
	clk.Advance(1 * time.Hour)
	seg.Poll()
	node = seg.Render()
	txt = node.Children[0]
	if string(txt.Actions["content"]) != "2026-05-26T13:00:00Z" {
		t.Errorf("second poll after advance: want %q, got %q", "2026-05-26T13:00:00Z", string(txt.Actions["content"]))
	}
}

// ──────────────────────────────────────────────
// Datetime segment — no action targets
// ──────────────────────────────────────────────

func TestDatetimeSegmentNoActionsOnContainer(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 8, 0, 0, 0, time.UTC))
	svc := hbar.NewFakeClockService(clk, time.Kitchen)
	seg := NewDatetimeSegment(svc)

	seg.Poll()
	node := seg.Render()

	if _, has := node.Actions["click"]; has {
		t.Error("unexpected click action on container")
	}
	if _, has := node.Actions["scroll"]; has {
		t.Error("unexpected scroll action on container")
	}
}

func TestDatetimeSegmentNoActionsOnChildren(t *testing.T) {
	t.Parallel()

	clk := testkit.NewClockAt(time.Date(2026, 5, 26, 8, 0, 0, 0, time.UTC))
	svc := hbar.NewFakeClockService(clk, time.Kitchen)
	seg := NewDatetimeSegment(svc)

	seg.Poll()
	node := seg.Render()

	for i, child := range node.Children {
		if _, has := child.Actions["click"]; has {
			t.Errorf("child %d has unexpected click action", i)
		}
		if _, has := child.Actions["scroll"]; has {
			t.Errorf("child %d has unexpected scroll action", i)
		}
	}
}
