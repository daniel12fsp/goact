package app

import (
	"errors"
	"testing"

	"toolkit/dsl"
	"toolkit/render"

	hbar "toolkit/headless/bar"
)

// ──────────────────────────────────────────────
// Volume icon thresholds — normal state
// ──────────────────────────────────────────────

func TestVolumeSegmentIconLevelZero(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(0)
	seg.Poll()

	node := seg.Render()
	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeMutedSource {
		t.Errorf("level 0 icon: want %q, got %q", IconVolumeMutedSource, string(icon.Actions["source"]))
	}
}

func TestVolumeSegmentIconLow(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(15)
	seg.Poll()

	node := seg.Render()
	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeLowSource {
		t.Errorf("level 15 icon: want %q, got %q", IconVolumeLowSource, string(icon.Actions["source"]))
	}
}

func TestVolumeSegmentIconMedium(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(50)
	seg.Poll()

	node := seg.Render()
	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeMediumSource {
		t.Errorf("level 50 icon: want %q, got %q", IconVolumeMediumSource, string(icon.Actions["source"]))
	}
}

func TestVolumeSegmentIconHigh(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(75)
	seg.Poll()

	node := seg.Render()
	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeHighSource {
		t.Errorf("level 75 icon: want %q, got %q", IconVolumeHighSource, string(icon.Actions["source"]))
	}
}

func TestVolumeSegmentIconThresholdBoundaries(t *testing.T) {
	t.Parallel()
	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	tests := []struct {
		name  string
		level float64
		want  string
	}{
		{"zero", 0, IconVolumeMutedSource},
		{"low low", 1, IconVolumeLowSource},
		{"low high", 33, IconVolumeLowSource},
		{"medium low", 34, IconVolumeMediumSource},
		{"medium high", 66, IconVolumeMediumSource},
		{"high low", 67, IconVolumeHighSource},
		{"high max", 100, IconVolumeHighSource},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc.SetVolume(tt.level)
			seg.Poll()
			node := seg.Render()
			icon := node.Children[0]
			if string(icon.Actions["source"]) != tt.want {
				t.Errorf("level %v icon: want %q, got %q", tt.level, tt.want, string(icon.Actions["source"]))
			}
		})
	}
}

func TestVolumeSegmentNormalPercentText(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(42.3)
	seg.Poll()

	node := seg.Render()

	if node.Kind != render.KindView {
		t.Errorf("node.Kind: want %d (KindView), got %d", render.KindView, node.Kind)
	}
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	txt := node.Children[1]
	if txt.Kind != render.KindText {
		t.Errorf("text.Kind: want %d (KindText), got %d", render.KindText, txt.Kind)
	}
	if string(txt.Actions["content"]) != "42%" {
		t.Errorf("text content: want %q, got %q", "42%", string(txt.Actions["content"]))
	}
}

func TestVolumeSegmentNormalPercentRoundsToInteger(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(99.9)
	seg.Poll()

	node := seg.Render()
	txt := node.Children[1]

	if string(txt.Actions["content"]) != "99%" {
		t.Errorf("text content: want %q, got %q", "99%", string(txt.Actions["content"]))
	}
}

func TestVolumeSegmentNormalPercentZero(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(0.0)
	seg.Poll()

	node := seg.Render()
	txt := node.Children[1]

	if string(txt.Actions["content"]) != "0%" {
		t.Errorf("text content: want %q, got %q", "0%", string(txt.Actions["content"]))
	}
}

func TestVolumeSegmentNormalNoSpecialColors(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(75.0)
	seg.Poll()
	seg.Render()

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
// Volume segment — muted state
// ──────────────────────────────────────────────

func TestVolumeSegmentMutedRedOverride(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(75.0)
	svc.SetMuted(true)
	seg.Poll()

	node := seg.Render()

	// Icon must be the muted icon regardless of level.
	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeMutedSource {
		t.Errorf("muted icon: want %q, got %q", IconVolumeMutedSource, string(icon.Actions["source"]))
	}

	// Text must show level with red foreground.
	txt := node.Children[1]
	if string(txt.Actions["content"]) != "75%" {
		t.Errorf("muted text: want %q, got %q", "75%", string(txt.Actions["content"]))
	}
	if seg.textNode == nil {
		t.Fatal("textNode is nil after Render")
	}
	s := dsl.StyleFor(seg.textNode)
	if s.Foreground.String() != "rgba(255,0,0,255)" {
		t.Errorf("muted foreground: want rgba(255,0,0,255), got %s", s.Foreground)
	}
}

func TestVolumeSegmentMutedZeroLevel(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(0.0)
	svc.SetMuted(true)
	seg.Poll()

	node := seg.Render()
	icon := node.Children[0]
	if string(icon.Actions["source"]) != IconVolumeMutedSource {
		t.Errorf("muted zero icon: want %q, got %q", IconVolumeMutedSource, string(icon.Actions["source"]))
	}

	txt := node.Children[1]
	if string(txt.Actions["content"]) != "0%" {
		t.Errorf("muted zero text: want %q, got %q", "0%", string(txt.Actions["content"]))
	}
}

func TestVolumeSegmentMutedNoBackground(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(50.0)
	svc.SetMuted(true)
	seg.Poll()
	seg.Render()

	if seg.textNode == nil {
		t.Fatal("textNode is nil after Render")
	}
	s := dsl.StyleFor(seg.textNode)
	if s.Background.String() != "rgba(0,0,0,0)" {
		t.Errorf("expected no background in muted state, got %s", s.Background)
	}
}

// ──────────────────────────────────────────────
// Volume segment — error state
// ──────────────────────────────────────────────

func TestVolumeSegmentErrorRedERR(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	testErr := errors.New("volume poll failure")
	svc.SetError(testErr)
	seg.Poll()

	node := seg.Render()

	if len(node.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(node.Children))
	}

	// First child: muted volume icon.
	icon := node.Children[0]
	if icon.Kind != render.KindImage {
		t.Errorf("icon.Kind: want %d (KindImage), got %d", render.KindImage, icon.Kind)
	}
	if string(icon.Actions["source"]) != IconVolumeMutedSource {
		t.Errorf("icon source in error: want %q, got %q", IconVolumeMutedSource, string(icon.Actions["source"]))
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

func TestVolumeSegmentErrorRedForeground(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetError(errors.New("volume poll failure"))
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

func TestVolumeSegmentErrorNoBackground(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetError(errors.New("volume poll failure"))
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
// Volume segment — interactivity
// ──────────────────────────────────────────────

func TestVolumeSegmentClickAction(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(50.0)
	seg.Poll()

	node := seg.Render()

	click, has := node.Actions["click"]
	if !has {
		t.Fatal("expected click action on container")
	}
	if string(click) != "volume:toggle" {
		t.Errorf("click action: want %q, got %q", "volume:toggle", string(click))
	}
}

func TestVolumeSegmentScrollUpAction(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(50.0)
	seg.Poll()

	node := seg.Render()

	scrollUp, has := node.Actions["scroll-up"]
	if !has {
		t.Fatal("expected scroll-up action on container")
	}
	if string(scrollUp) != "volume:scroll+5" {
		t.Errorf("scroll-up action: want %q, got %q", "volume:scroll+5", string(scrollUp))
	}
}

func TestVolumeSegmentScrollDownAction(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(50.0)
	seg.Poll()

	node := seg.Render()

	scrollDown, has := node.Actions["scroll-down"]
	if !has {
		t.Fatal("expected scroll-down action on container")
	}
	if string(scrollDown) != "volume:scroll-5" {
		t.Errorf("scroll-down action: want %q, got %q", "volume:scroll-5", string(scrollDown))
	}
}

func TestVolumeSegmentActionsInMutedState(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(30.0)
	svc.SetMuted(true)
	seg.Poll()

	node := seg.Render()

	if _, has := node.Actions["click"]; !has {
		t.Error("expected click action in muted state")
	}
	if _, has := node.Actions["scroll-up"]; !has {
		t.Error("expected scroll-up action in muted state")
	}
	if _, has := node.Actions["scroll-down"]; !has {
		t.Error("expected scroll-down action in muted state")
	}
}

func TestVolumeSegmentActionsInErrorState(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetError(errors.New("volume poll failure"))
	seg.Poll()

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

func TestVolumeSegmentNoActionsOnChildren(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(50.0)
	seg.Poll()

	node := seg.Render()

	for i, child := range node.Children {
		if _, has := child.Actions["click"]; has {
			t.Errorf("child %d has unexpected click action", i)
		}
		if _, has := child.Actions["scroll-up"]; has {
			t.Errorf("child %d has unexpected scroll-up action", i)
		}
		if _, has := child.Actions["scroll-down"]; has {
			t.Errorf("child %d has unexpected scroll-down action", i)
		}
	}
}

// ──────────────────────────────────────────────
// Volume segment — signal accessors
// ──────────────────────────────────────────────

func TestVolumeSegmentLevelSignal(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(75.0)
	seg.Poll()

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

func TestVolumeSegmentMutedSignal(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	svc.SetVolume(0.0)
	svc.SetMuted(true)
	seg.Poll()

	if got := seg.Level(); got != 0.0 {
		t.Errorf("Level(): want 0.0, got %v", got)
	}
	if !seg.Muted() {
		t.Error("Muted(): want true")
	}
	if err := seg.Err(); err != nil {
		t.Errorf("Err(): want nil, got %v", err)
	}
}

func TestVolumeSegmentErrorSignal(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	testErr := errors.New("i/o timeout")
	svc.SetError(testErr)
	seg.Poll()

	if err := seg.Err(); !errors.Is(err, testErr) {
		t.Errorf("Err(): want %v, got %v", testErr, err)
	}
}

func TestVolumeSegmentDefaultZeroState(t *testing.T) {
	t.Parallel()

	svc := hbar.NewFakeVolumeService()
	seg := NewVolumeSegment(svc)

	if got := seg.Level(); got != 0 {
		t.Errorf("Level() before Poll: want 0, got %v", got)
	}
	if seg.Muted() {
		t.Error("Muted() before Poll: want false")
	}
	if err := seg.Err(); err != nil {
		t.Errorf("Err() before Poll: want nil, got %v", err)
	}
}
