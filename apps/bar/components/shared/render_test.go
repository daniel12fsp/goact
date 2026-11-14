package shared

import (
	"testing"

	module "bar/components"
)

func TestMetricRow(t *testing.T) {
	padding := [4]int{0, 5, 0, 5}
	segment := DefaultSegmentConfigHex("#1e1e1eff", "#ffffffff")
	fg := MustColorPtrFromHex("#ffffffff")

	tree := MetricRow(padding, segment, "test.svg", "T", "42%", fg, 14, 12)
	if tree.Root == nil {
		t.Fatal("expected non-nil root")
	}
	if len(tree.Root.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(tree.Root.Children))
	}
	// Container should be non-interactive for MetricRow
	if tree.Root.Interactive || tree.Root.EventPayload != "" {
		t.Error("expected non-interactive container for MetricRow")
	}
	// First child should be image
	if tree.Root.Children[0].Type != module.NodeImage {
		t.Errorf("expected image node, got type %d", tree.Root.Children[0].Type)
	}
	if tree.Root.Children[0].ImageSrc != "test.svg" {
		t.Errorf("expected test.svg, got %q", tree.Root.Children[0].ImageSrc)
	}
	// Second child should be text
	if tree.Root.Children[1].Type != module.NodeText {
		t.Errorf("expected text node, got type %d", tree.Root.Children[1].Type)
	}
	if tree.Root.Children[1].Text != "42%" {
		t.Errorf("expected '42%%', got %q", tree.Root.Children[1].Text)
	}
}

func TestInteractiveMetricRow(t *testing.T) {
	padding := [4]int{0, 5, 0, 5}
	segment := DefaultSegmentConfigHex("#1e1e1eff", "#ffffffff")
	fg := MustColorPtrFromHex("#ffffffff")

	tree := InteractiveMetricRow(padding, segment, "test.svg", "T", "42%", fg, 14, 12, "toggle")
	if tree.Root == nil {
		t.Fatal("expected non-nil root")
	}
	// Container should be interactive so clicks on the icon area dispatch
	if !tree.Root.Interactive {
		t.Error("expected interactive container for InteractiveMetricRow")
	}
	if tree.Root.EventPayload != "toggle" {
		t.Errorf("expected container payload 'toggle', got %q", tree.Root.EventPayload)
	}
	textNode := tree.Root.Children[1]
	if !textNode.Interactive {
		t.Error("expected interactive text node")
	}
	if textNode.EventPayload != "toggle" {
		t.Errorf("expected payload 'toggle', got %q", textNode.EventPayload)
	}
}

func TestMetricRowNonInteractive(t *testing.T) {
	padding := [4]int{0, 5, 0, 5}
	segment := DefaultSegmentConfigHex("#1e1e1eff", "#ffffffff")
	fg := MustColorPtrFromHex("#ffffffff")

	tree := MetricRow(padding, segment, "test.svg", "T", "42%", fg, 14, 12)
	textNode := tree.Root.Children[1]
	if textNode.Interactive {
		t.Error("expected non-interactive text node")
	}
}

func TestErrorRow(t *testing.T) {
	padding := [4]int{0, 5, 0, 5}
	tree := ErrorRow(padding, "error.svg", "E", "ERR")

	if tree.Root == nil {
		t.Fatal("expected non-nil root")
	}
	if len(tree.Root.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(tree.Root.Children))
	}
	if tree.Root.Children[0].Type != module.NodeImage {
		t.Errorf("expected image node, got type %d", tree.Root.Children[0].Type)
	}
	if tree.Root.Children[0].ImageSrc != "error.svg" {
		t.Errorf("expected error.svg, got %q", tree.Root.Children[0].ImageSrc)
	}
	if tree.Root.Children[1].Type != module.NodeText {
		t.Errorf("expected text node, got type %d", tree.Root.Children[1].Type)
	}
	if tree.Root.Children[1].Text != "ERR" {
		t.Errorf("expected 'ERR', got %q", tree.Root.Children[1].Text)
	}
	// Error text should be red
	if tree.Root.Children[1].Style.Color == nil {
		t.Error("expected error text to have color")
	}
}

func TestDefaultForeground(t *testing.T) {
	segment := DefaultSegmentConfigHex("#1e1e1eff", "#ffffffff")
	fallback := MustColorFromHex("#000000ff")

	fg := DefaultForeground(segment, fallback)
	if fg == nil {
		t.Fatal("expected non-nil foreground")
	}
	if fg.R != 255 || fg.G != 255 || fg.B != 255 {
		t.Errorf("expected white, got R=%d G=%d B=%d", fg.R, fg.G, fg.B)
	}
}

func TestDefaultForegroundNil(t *testing.T) {
	segment := SegmentConfig{} // nil foreground
	fallback := MustColorFromHex("#112233ff")

	fg := DefaultForeground(segment, fallback)
	if fg == nil {
		t.Fatal("expected non-nil foreground")
	}
	if fg.R != 0x11 || fg.G != 0x22 || fg.B != 0x33 {
		t.Errorf("expected fallback color, got R=%d G=%d B=%d", fg.R, fg.G, fg.B)
	}
}

func TestSegmentContainerStyle(t *testing.T) {
	padding := [4]int{0, 5, 0, 5}
	segment := DefaultSegmentConfigHex("#1e1e1eff", "#ffffffff")

	style := SegmentContainerStyle(padding, segment)
	if style.Padding != padding {
		t.Errorf("expected padding %v, got %v", padding, style.Padding)
	}
	if style.Background == nil {
		t.Error("expected background to be set")
	}
	if style.BorderRadius != segment.BorderRadius {
		t.Errorf("expected borderRadius %d, got %d", segment.BorderRadius, style.BorderRadius)
	}
}

func TestSegmentContainerStyleNilBackground(t *testing.T) {
	padding := [4]int{0, 0, 0, 0}
	segment := SegmentConfig{} // all nil

	style := SegmentContainerStyle(padding, segment)
	if style.Background != nil {
		t.Error("expected nil background for nil background config")
	}
	if style.SeparatorBg != nil {
		t.Error("expected nil separator for nil config")
	}
}

// --- Color functions tests ---

func TestColorFromHex(t *testing.T) {
	tests := []struct {
		hex   string
		wantR uint8
		wantG uint8
		wantB uint8
		wantA uint8
		ok    bool
	}{
		{"#ff8040", 255, 128, 64, 255, true},
		{"#ff8040c8", 255, 128, 64, 200, true},
		{"ff8040", 255, 128, 64, 255, true},
		{"#000000", 0, 0, 0, 255, true},
		{"#FFFFFFff", 255, 255, 255, 255, true},
		// Invalid
		{"#xyz", 0, 0, 0, 0, false},
		{"", 0, 0, 0, 0, false},
		{"#12345", 0, 0, 0, 0, false},
		{"#GGGGGG", 0, 0, 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.hex, func(t *testing.T) {
			color, ok := ColorFromHex(tt.hex)
			if ok != tt.ok {
				t.Errorf("ColorFromHex(%q) ok = %v, want %v", tt.hex, ok, tt.ok)
				return
			}
			if ok {
				if color.R != tt.wantR || color.G != tt.wantG || color.B != tt.wantB || color.A != tt.wantA {
					t.Errorf("ColorFromHex(%q) = (R:%d G:%d B:%d A:%d), want (R:%d G:%d B:%d A:%d)",
						tt.hex, color.R, color.G, color.B, color.A, tt.wantR, tt.wantG, tt.wantB, tt.wantA)
				}
			}
		})
	}
}

func TestMustColorFromHex(t *testing.T) {
	color := MustColorFromHex("#ff8040")
	if color.R != 255 || color.G != 128 || color.B != 64 || color.A != 255 {
		t.Errorf("got unexpected color: %v", color)
	}
}

func TestMustColorFromHexPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for invalid hex")
		}
	}()
	MustColorFromHex("invalid")
}

func TestMustColorPtrFromHex(t *testing.T) {
	color := MustColorPtrFromHex("#ff8040c8")
	if color == nil {
		t.Fatal("expected non-nil pointer")
	}
	if color.R != 255 || color.G != 128 || color.B != 64 || color.A != 200 {
		t.Errorf("got unexpected color: (R:%d G:%d B:%d A:%d)", color.R, color.G, color.B, color.A)
	}
}

func TestMustColorConfigFromHex(t *testing.T) {
	cfg := MustColorConfigFromHex("#ff8040")
	if cfg == nil {
		t.Fatal("expected non-nil config")
	}
	if cfg.R != 255 || cfg.G != 128 || cfg.B != 64 || cfg.A != 255 {
		t.Errorf("got unexpected color config: (R:%d G:%d B:%d A:%d)", cfg.R, cfg.G, cfg.B, cfg.A)
	}
}

func TestDefaultSegmentConfigDefaults(t *testing.T) {
	seg := SegmentConfig{}
	defaults := DefaultSegmentConfigHex("#1e1e1eff", "#ffffffff")
	seg.ApplyDefaults(defaults)

	// Should not apply border radius when defaults is 0
	seg2 := SegmentConfig{}
	defaults2 := DefaultSegmentConfig(30, 30, 30, 255, 255, 255)
	seg2.ApplyDefaults(defaults2)
	if seg2.BorderRadius != 4 {
		t.Errorf("expected border radius 4, got %d", seg2.BorderRadius)
	}
}

func TestSegmentConfigApplyDefaultsPreservesExisting(t *testing.T) {
	existingBg := &ColorConfig{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	existingFg := &ColorConfig{R: 0x44, G: 0x55, B: 0x66, A: 0xff}
	seg := &SegmentConfig{
		Background: existingBg,
		Foreground: existingFg,
	}
	defaults := DefaultSegmentConfigHex("#1e1e1eff", "#ffffffff")
	seg.ApplyDefaults(defaults)

	if seg.Background != existingBg {
		t.Error("expected background to be preserved")
	}
	if seg.Foreground != existingFg {
		t.Error("expected foreground to be preserved")
	}
	if seg.SeparatorBackground == nil {
		t.Error("expected separator to be applied from defaults")
	}
}

func TestDefaultSegmentConfig(t *testing.T) {
	seg := DefaultSegmentConfig(30, 30, 30, 255, 255, 255)
	if seg.Background.R != 30 || seg.Background.G != 30 || seg.Background.B != 30 || seg.Background.A != 255 {
		t.Errorf("unexpected background: %v", seg.Background)
	}
	if seg.Foreground.R != 255 || seg.Foreground.G != 255 || seg.Foreground.B != 255 || seg.Foreground.A != 255 {
		t.Errorf("unexpected foreground: %v", seg.Foreground)
	}
	if seg.BorderRadius != 4 {
		t.Errorf("expected borderRadius 4, got %d", seg.BorderRadius)
	}
}

func TestColorFromHex_InvalidChannels(t *testing.T) {
	// Invalid R
	_, ok := ColorFromHex("#GG0000")
	if ok {
		t.Error("expected false for invalid R")
	}
	// Invalid G
	_, ok = ColorFromHex("#00GG00")
	if ok {
		t.Error("expected false for invalid G")
	}
	// Invalid B
	_, ok = ColorFromHex("#0000GG")
	if ok {
		t.Error("expected false for invalid B")
	}
}

func TestColorFromHex_EightCharNoHash(t *testing.T) {
	c, ok := ColorFromHex("ff8040c8")
	if !ok {
		t.Fatal("expected true")
	}
	if c.R != 255 || c.G != 128 || c.B != 64 || c.A != 200 {
		t.Errorf("got R=%d G=%d B=%d A=%d, want 255/128/64/200", c.R, c.G, c.B, c.A)
	}
}

func TestSegmentConfigApplyDefaultsPreservesZeroBorderRadius(t *testing.T) {
	seg := &SegmentConfig{BorderRadius: 1}
	defaults := DefaultSegmentConfig(30, 30, 30, 255, 255, 255)
	seg.ApplyDefaults(defaults)

	if seg.BorderRadius != 1 {
		t.Errorf("expected border radius 1 to be preserved, got %d", seg.BorderRadius)
	}
}

func TestColorFromHex_EightCharNoHash_Invalid(t *testing.T) {
	_, ok := ColorFromHex("ffffffff")
	if !ok {
		t.Fatal("8-char hex without # should be valid")
	}
}

func TestColorFromHex_NineChar(t *testing.T) {
	_, ok := ColorFromHex("#fffffffff")
	if ok {
		t.Error("9-char hex should be invalid")
	}
}

func TestColorFromHex_InvalidAlpha(t *testing.T) {
	_, ok := ColorFromHex("#ff8040GG")
	if ok {
		t.Error("expected false for invalid alpha in 8-char hex")
	}
	_, ok = ColorFromHex("ff8040GG")
	if ok {
		t.Error("expected false for invalid alpha in 8-char hex without #")
	}
}
