package app

import (
	"errors"
	"testing"

	"toolkit/render"
)

func TestCPUSegmentNormalPercent(t *testing.T) {
	t.Parallel()

	seg := NewCPUSegment()
	seg.Update(42.3, nil)

	node := seg.Render()

	if node.Kind != render.KindView {
		t.Errorf("node.Kind: want %d (KindView), got %d", render.KindView, node.Kind)
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	icon := node.Children[0]
	if icon.Kind != render.KindImage {
		t.Errorf("icon.Kind: want %d (KindImage), got %d", render.KindImage, icon.Kind)
	}
	if string(icon.Actions["source"]) != IconCPUSource {
		t.Errorf("icon source: want %q, got %q", IconCPUSource, string(icon.Actions["source"]))
	}

	txt := node.Children[1]
	if txt.Kind != render.KindText {
		t.Errorf("text.Kind: want %d (KindText), got %d", render.KindText, txt.Kind)
	}
	if string(txt.Actions["content"]) != "42%" {
		t.Errorf("text content: want %q, got %q", "42%", string(txt.Actions["content"]))
	}
}

func TestCPUSegmentErrorRedERR(t *testing.T) {
	t.Parallel()

	seg := NewCPUSegment()
	seg.Update(0, errors.New("poll failure"))

	node := seg.Render()

	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	icon := node.Children[0]
	if icon.Kind != render.KindImage {
		t.Errorf("icon.Kind: want %d (KindImage), got %d", render.KindImage, icon.Kind)
	}

	txt := node.Children[1]
	if txt.Kind != render.KindText {
		t.Errorf("text.Kind: want %d (KindText), got %d", render.KindText, txt.Kind)
	}
	if string(txt.Actions["content"]) != "ERR" {
		t.Errorf("text content: want %q, got %q", "ERR", string(txt.Actions["content"]))
	}
}

func TestCPUSegmentNoClickScrollOnContainer(t *testing.T) {
	t.Parallel()

	seg := NewCPUSegment()
	seg.Update(50.0, nil)

	node := seg.Render()

	if _, has := node.Actions["click"]; has {
		t.Error("unexpected click action on container")
	}
	if _, has := node.Actions["scroll"]; has {
		t.Error("unexpected scroll action on container")
	}
}

func TestCPUSegmentUsageErr(t *testing.T) {
	t.Parallel()

	seg := NewCPUSegment()
	seg.Update(75.0, nil)

	if got := seg.Usage(); got != 75.0 {
		t.Errorf("Usage(): want 75.0, got %v", got)
	}
	if err := seg.Err(); err != nil {
		t.Errorf("Err(): want nil, got %v", err)
	}
}

func TestCPUSegmentDefaultZeroUsage(t *testing.T) {
	t.Parallel()

	seg := NewCPUSegment()

	if got := seg.Usage(); got != 0 {
		t.Errorf("Usage() before Update: want 0, got %v", got)
	}
	if err := seg.Err(); err != nil {
		t.Errorf("Err() before Update: want nil, got %v", err)
	}
}
