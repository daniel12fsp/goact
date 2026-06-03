package app

import (
	"errors"
	"testing"

	"toolkit/dsl"
	"toolkit/render"

	hbar "toolkit/headless/bar"
)

// ──────────────────────────────────────────────
// CPU segment — normal state
// ──────────────────────────────────────────────

func TestCPUSegmentNormalPercent(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetCPU(42.3)
	seg.Poll()

	node := seg.Render()

	// Container is a View.
	if node.Kind != render.KindView {
		t.Errorf("node.Kind: want %d (KindView), got %d", render.KindView, node.Kind)
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	// First child: CPU icon.
	icon := node.Children[0]
	if icon.Kind != render.KindImage {
		t.Errorf("icon.Kind: want %d (KindImage), got %d", render.KindImage, icon.Kind)
	}
	if string(icon.Actions["source"]) != IconCPUSource {
		t.Errorf("icon source: want %q, got %q", IconCPUSource, string(icon.Actions["source"]))
	}

	// Second child: integer percent text.
	txt := node.Children[1]
	if txt.Kind != render.KindText {
		t.Errorf("text.Kind: want %d (KindText), got %d", render.KindText, txt.Kind)
	}
	if string(txt.Actions["content"]) != "42%" {
		t.Errorf("text content: want %q, got %q", "42%", string(txt.Actions["content"]))
	}
}

func TestCPUSegmentNormalPercentRoundsToInteger(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetCPU(99.9)
	seg.Poll()

	node := seg.Render()
	txt := node.Children[1]

	if string(txt.Actions["content"]) != "99%" {
		t.Errorf("text content: want %q, got %q", "99%", string(txt.Actions["content"]))
	}
}

func TestCPUSegmentNormalPercentZero(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetCPU(0.0)
	seg.Poll()

	node := seg.Render()
	txt := node.Children[1]

	if string(txt.Actions["content"]) != "0%" {
		t.Errorf("text content: want %q, got %q", "0%", string(txt.Actions["content"]))
	}
}

func TestCPUSegmentNormalPercentNoSpecialColors(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetCPU(75.0)
	seg.Poll()
	seg.Render()

	// The text node in normal state should have no foreground or background
	// applied (zero-value descriptor).
	if seg.textNode == nil {
		t.Fatal("textNode is nil after Render")
	}
	s := dsl.StyleFor(seg.textNode)
	if s.Foreground.String() != "rgba(0,0,0,0)" {
		t.Errorf("expected default foreground, got %s", s.Foreground)
	}
	if s.Background.String() != "rgba(0,0,0,0)" {
		t.Errorf("expected no background, got %s", s.Background)
	}
}

// ──────────────────────────────────────────────
// CPU segment — error state
// ──────────────────────────────────────────────

func TestCPUSegmentErrorRedERR(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	testErr := errors.New("poll failure")
	svc.SetError(testErr)
	seg.Poll()

	node := seg.Render()

	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	// First child: CPU icon.
	icon := node.Children[0]
	if icon.Kind != render.KindImage {
		t.Errorf("icon.Kind: want %d (KindImage), got %d", render.KindImage, icon.Kind)
	}
	if string(icon.Actions["source"]) != IconCPUSource {
		t.Errorf("icon source: want %q, got %q", IconCPUSource, string(icon.Actions["source"]))
	}

	// Second child: "ERR" text.
	txt := node.Children[1]
	if txt.Kind != render.KindText {
		t.Errorf("text.Kind: want %d (KindText), got %d", render.KindText, txt.Kind)
	}
	if string(txt.Actions["content"]) != "ERR" {
		t.Errorf("text content: want %q, got %q", "ERR", string(txt.Actions["content"]))
	}
}

func TestCPUSegmentErrorRedForeground(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetError(errors.New("poll failure"))
	seg.Poll()
	seg.Render()

	if seg.textNode == nil {
		t.Fatal("textNode is nil after Render")
	}
	s := dsl.StyleFor(seg.textNode)
	if s.Foreground.String() != "rgba(255,0,0,255)" {
		t.Errorf("expected red foreground, got %s", s.Foreground)
	}
}

func TestCPUSegmentErrorNoBackground(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetError(errors.New("poll failure"))
	seg.Poll()
	seg.Render()

	if seg.textNode == nil {
		t.Fatal("textNode is nil after Render")
	}
	s := dsl.StyleFor(seg.textNode)
	if s.Background.String() != "rgba(0,0,0,0)" {
		t.Errorf("expected no background in error state, got %s", s.Background)
	}
}

// ──────────────────────────────────────────────
// CPU segment — no interactivity
// ──────────────────────────────────────────────

func TestCPUSegmentNoClickScrollOnContainer(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetCPU(50.0)
	seg.Poll()

	node := seg.Render()

	if _, has := node.Actions["click"]; has {
		t.Error("unexpected click action on container")
	}
	if _, has := node.Actions["scroll"]; has {
		t.Error("unexpected scroll action on container")
	}
}

func TestCPUSegmentNoClickScrollOnChildren(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetCPU(50.0)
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

func TestCPUSegmentNoClickScrollOnChildrenInErrorState(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetError(errors.New("poll failure"))
	seg.Poll()

	node := seg.Render()

	if _, has := node.Actions["click"]; has {
		t.Error("unexpected click action on container in error state")
	}
	if _, has := node.Actions["scroll"]; has {
		t.Error("unexpected scroll action on container in error state")
	}
	for i, child := range node.Children {
		if _, has := child.Actions["click"]; has {
			t.Errorf("child %d has unexpected click action in error state", i)
		}
		if _, has := child.Actions["scroll"]; has {
			t.Errorf("child %d has unexpected scroll action in error state", i)
		}
	}
}

// ──────────────────────────────────────────────
// CPU segment — signal accessors
// ──────────────────────────────────────────────

func TestCPUSegmentUsageSignal(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	svc.SetCPU(75.0)
	seg.Poll()

	if got := seg.Usage(); got != 75.0 {
		t.Errorf("Usage(): want 75.0, got %v", got)
	}
	if err := seg.Err(); err != nil {
		t.Errorf("Err(): want nil, got %v", err)
	}
}

func TestCPUSegmentErrorSignal(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	testErr := errors.New("i/o timeout")
	svc.SetError(testErr)
	seg.Poll()

	if err := seg.Err(); !errors.Is(err, testErr) {
		t.Errorf("Err(): want %v, got %v", testErr, err)
	}
}

func TestCPUSegmentDefaultZeroUsage(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeCPUService()
	seg := NewCPUSegment(svc)

	if got := seg.Usage(); got != 0 {
		t.Errorf("Usage() before Poll: want 0, got %v", got)
	}
	if err := seg.Err(); err != nil {
		t.Errorf("Err() before Poll: want nil, got %v", err)
	}
}
