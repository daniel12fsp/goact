package app

import (
	"errors"
	"testing"

	"toolkit/render"
)

func TestVolumeSegmentIconLevelZero(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(0, false, nil)

	node := seg.Render()
	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeMutedSource {
		t.Errorf("level 0 icon: want %q, got %q", IconVolumeMutedSource, string(icon.Actions["source"]))
	}
}

func TestVolumeSegmentIconLow(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(15, false, nil)

	node := seg.Render()
	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeLowSource {
		t.Errorf("got %q", string(icon.Actions["source"]))
	}
}

func TestVolumeSegmentIconHigh(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(75, false, nil)

	node := seg.Render()
	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeHighSource {
		t.Errorf("got %q", string(icon.Actions["source"]))
	}
}

func TestVolumeSegmentNormalPercentText(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(42.3, false, nil)

	node := seg.Render()

	if node.Kind != render.KindView {
		t.Errorf("node.Kind: want %d, got %d", render.KindView, node.Kind)
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	txt := node.Children[1]
	if txt.Kind != render.KindText {
		t.Errorf("text.Kind: want %d, got %d", render.KindText, txt.Kind)
	}
	if string(txt.Actions["content"]) != "42%" {
		t.Errorf("text content: want %q, got %q", "42%", string(txt.Actions["content"]))
	}
}

func TestVolumeSegmentMutedRedOverride(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(75.0, true, nil)

	node := seg.Render()

	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeMutedSource {
		t.Errorf("muted icon: want %q, got %q", IconVolumeMutedSource, string(icon.Actions["source"]))
	}

	txt := node.Children[1]
	if string(txt.Actions["content"]) != "75%" {
		t.Errorf("muted text: want %q, got %q", "75%", string(txt.Actions["content"]))
	}
}

func TestVolumeSegmentErrorRedERR(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(0, false, errors.New("volume poll failure"))

	node := seg.Render()

	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	icon := node.Children[0]
	if icon.Kind != render.KindImage {
		t.Errorf("icon.Kind: want %d, got %d", render.KindImage, icon.Kind)
	}

	txt := node.Children[1]
	if txt.Kind != render.KindText {
		t.Errorf("text.Kind: want %d, got %d", render.KindText, txt.Kind)
	}
	if string(txt.Actions["content"]) != "ERR" {
		t.Errorf("text content: want %q, got %q", "ERR", string(txt.Actions["content"]))
	}
}

func TestVolumeSegmentClickAction(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(50.0, false, nil)

	node := seg.Render()

	click, has := node.Actions["click"]
	if !has {
		t.Fatal("expected click action on container")
	}
	if string(click) != "volume:toggle" {
		t.Errorf("click action: want %q, got %q", "volume:toggle", string(click))
	}
}

func TestVolumeSegmentScrollActions(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(50.0, false, nil)

	node := seg.Render()

	scrollUp, has := node.Actions["scroll-up"]
	if !has {
		t.Fatal("expected scroll-up action")
	}
	if string(scrollUp) != "volume:scroll+5" {
		t.Errorf("got %q", string(scrollUp))
	}

	scrollDown, has := node.Actions["scroll-down"]
	if !has {
		t.Fatal("expected scroll-down action")
	}
	if string(scrollDown) != "volume:scroll-5" {
		t.Errorf("got %q", string(scrollDown))
	}
}

func TestVolumeSegmentActionsInErrorState(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(0, false, errors.New("volume poll failure"))

	node := seg.Render()

	if _, has := node.Actions["click"]; !has {
		t.Error("expected click action in error state")
	}
	if _, has := node.Actions["scroll-up"]; !has {
		t.Error("expected scroll-up action in error state")
	}
	if _, has := node.Actions["scroll-down"]; !has {
		t.Error("expected scroll-down action in error state")
	}
}

func TestVolumeSegmentLevelSignal(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()
	seg.Update(75.0, false, nil)

	if got := seg.Level(); got != 75.0 {
		t.Errorf("Level(): want 75.0, got %v", got)
	}
	if seg.Muted() {
		t.Error("Muted(): want false")
	}
	if err := seg.Err(); err != nil {
		t.Errorf("Err(): want nil, got %v", err)
	}
}

func TestVolumeSegmentDefaultZeroState(t *testing.T) {
	t.Parallel()

	seg := NewVolumeSegment()

	if got := seg.Level(); got != 0 {
		t.Errorf("Level() before Update: want 0, got %v", got)
	}
	if seg.Muted() {
		t.Error("Muted() before Update: want false")
	}
	if err := seg.Err(); err != nil {
		t.Errorf("Err() before Update: want nil, got %v", err)
	}
}
