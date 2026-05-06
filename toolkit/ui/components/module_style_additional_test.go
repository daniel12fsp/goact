package components

import (
	"testing"
)

func TestApplyModuleRootStyleOverrides_NilRoot(t *testing.T) {
	applyModuleRootStyleOverrides(nil, map[string]any{"style": map[string]any{"width": 100}})
}

func TestApplyModuleRootStyleOverrides_NilProps(t *testing.T) {
	root := &RenderNode{Type: RenderNodeContainer}
	applyModuleRootStyleOverrides(root, nil)
}

func TestApplyModuleRootStyleOverrides_NoStyleKey(t *testing.T) {
	root := &RenderNode{Type: RenderNodeContainer}
	applyModuleRootStyleOverrides(root, map[string]any{"other": "x"})
}

func TestApplyModuleRootStyleOverrides_StyleNotMap(t *testing.T) {
	root := &RenderNode{Type: RenderNodeContainer}
	applyModuleRootStyleOverrides(root, map[string]any{"style": "not-a-map"})
}

func TestApplyModuleRootStyleOverrides_NilStyleMap(t *testing.T) {
	root := &RenderNode{Type: RenderNodeContainer}
	applyModuleRootStyleOverrides(root, map[string]any{"style": nil})
}

func TestApplyNumberOverrides_AllFields(t *testing.T) {
	style := &RenderStyle{}
	applyNumberOverrides(map[string]any{
		"border-radius": "8px",
		"border-width":  "3px",
		"width":         200,
		"fontSize":      16,
		"font-weight":   "700",
	}, style)
	if style.BorderRadius != 8 {
		t.Fatalf("borderRadius = %d, want 8", style.BorderRadius)
	}
	if style.BorderWidth != 3 {
		t.Fatalf("borderWidth = %d, want 3", style.BorderWidth)
	}
	if style.Width != 200 {
		t.Fatalf("width = %d, want 200", style.Width)
	}
	if style.FontSize != 16 {
		t.Fatalf("fontSize = %d, want 16", style.FontSize)
	}
	if style.FontWeight != 700 {
		t.Fatalf("fontWeight = %d, want 700", style.FontWeight)
	}
}

func TestApplyNumberOverrides_CamelCase(t *testing.T) {
	style := &RenderStyle{}
	applyNumberOverrides(map[string]any{
		"borderRadius": 4,
		"borderWidth":  2,
		"fontSize":     12,
		"fontWeight":   400,
	}, style)
	if style.BorderRadius != 4 {
		t.Fatalf("borderRadius = %d, want 4", style.BorderRadius)
	}
	if style.BorderWidth != 2 {
		t.Fatalf("borderWidth = %d, want 2", style.BorderWidth)
	}
}

func TestApplyColorOverrides_AllFields(t *testing.T) {
	style := &RenderStyle{}
	applyColorOverrides(map[string]any{
		"background":   "#ff0000",
		"color":        "#00ff00",
		"borderColor":  "#0000ff",
		"border-color": "#ffffff",
		"separatorBg":  "#112233",
		"separator-bg": "#445566",
	}, style)
	if style.Background == nil {
		t.Fatal("expected background color")
	}
	if style.Color == nil {
		t.Fatal("expected color")
	}
	if style.BorderColor == nil {
		t.Fatal("expected borderColor")
	}
	if style.SeparatorBg == nil {
		t.Fatal("expected separatorBg")
	}
}

func TestApplyColorOverrides_RenderColorPtr(t *testing.T) {
	style := &RenderStyle{}
	bg := &RenderColor{R: 10, G: 20, B: 30, A: 40}
	applyColorOverrides(map[string]any{
		"background": bg,
	}, style)
	if style.Background == nil {
		t.Fatal("expected background color")
	}
	if style.Background.R != 10 || style.Background.G != 20 || style.Background.B != 30 || style.Background.A != 40 {
		t.Fatalf("unexpected color: %+v", *style.Background)
	}
	// Verify it's a copy
	bg.R = 99
	if style.Background.R != 10 {
		t.Fatal("expected background color to be a copy, not reference")
	}
}

func TestApplyColorOverrides_RenderColorValue(t *testing.T) {
	style := &RenderStyle{}
	applyColorOverrides(map[string]any{
		"background": RenderColor{R: 1, G: 2, B: 3, A: 4},
	}, style)
	if style.Background == nil {
		t.Fatal("expected background color")
	}
	if style.Background.R != 1 {
		t.Fatalf("R = %d, want 1", style.Background.R)
	}
}

func TestApplyColorOverrides_NilRenderColorPtr(t *testing.T) {
	style := &RenderStyle{}
	var nilColor *RenderColor
	applyColorOverrides(map[string]any{
		"background": nilColor,
	}, style)
	if style.Background != nil {
		t.Fatal("expected nil background for nil color")
	}
}

func TestParseBoxSpacing_Int(t *testing.T) {
	result, ok := parseBoxSpacing(8)
	if !ok {
		t.Fatal("expected ok")
	}
	if result != [4]int{8, 8, 8, 8} {
		t.Fatalf("result = %v, want [8 8 8 8]", result)
	}
}

func TestParseBoxSpacing_String1Val(t *testing.T) {
	result, ok := parseBoxSpacing("4")
	if !ok {
		t.Fatal("expected ok")
	}
	if result != [4]int{4, 4, 4, 4} {
		t.Fatalf("result = %v, want [4 4 4 4]", result)
	}
}

func TestParseBoxSpacing_String2Vals(t *testing.T) {
	result, ok := parseBoxSpacing("4px 8px")
	if !ok {
		t.Fatal("expected ok")
	}
	if result != [4]int{4, 8, 4, 8} {
		t.Fatalf("result = %v, want [4 8 4 8]", result)
	}
}

func TestParseBoxSpacing_String3Vals(t *testing.T) {
	result, ok := parseBoxSpacing("4 8 12")
	if !ok {
		t.Fatal("expected ok")
	}
	if result != [4]int{4, 8, 12, 8} {
		t.Fatalf("result = %v, want [4 8 12 8]", result)
	}
}

func TestParseBoxSpacing_String4Vals(t *testing.T) {
	result, ok := parseBoxSpacing("1 2 3 4")
	if !ok {
		t.Fatal("expected ok")
	}
	if result != [4]int{1, 2, 3, 4} {
		t.Fatalf("result = %v, want [1 2 3 4]", result)
	}
}

func TestParseBoxSpacing_StringInvalidPart(t *testing.T) {
	_, ok := parseBoxSpacing("4 bad")
	if ok {
		t.Fatal("expected false for invalid part")
	}
}

func TestParseBoxSpacing_StringTooManyParts(t *testing.T) {
	_, ok := parseBoxSpacing("1 2 3 4 5")
	if ok {
		t.Fatal("expected false for 5 parts")
	}
}

func TestParseBoxSpacing_ArrayInt(t *testing.T) {
	result, ok := parseBoxSpacing([4]int{1, 2, 3, 4})
	if !ok {
		t.Fatal("expected ok")
	}
	if result != [4]int{1, 2, 3, 4} {
		t.Fatalf("result = %v, want [1 2 3 4]", result)
	}
}

func TestParseBoxSpacing_SliceInt(t *testing.T) {
	result, ok := parseBoxSpacing([]int{5, 6, 7, 8})
	if !ok {
		t.Fatal("expected ok")
	}
	if result != [4]int{5, 6, 7, 8} {
		t.Fatalf("result = %v, want [5 6 7 8]", result)
	}
}

func TestParseBoxSpacing_SliceIntWrongLen(t *testing.T) {
	_, ok := parseBoxSpacing([]int{1, 2, 3})
	if ok {
		t.Fatal("expected false for slice of wrong length")
	}
}

func TestParseBoxSpacing_SliceAny(t *testing.T) {
	result, ok := parseBoxSpacing([]any{1, 2, 3, 4})
	if !ok {
		t.Fatal("expected ok")
	}
	if result != [4]int{1, 2, 3, 4} {
		t.Fatalf("result = %v, want [1 2 3 4]", result)
	}
}

func TestParseBoxSpacing_SliceAnyWrongLen(t *testing.T) {
	_, ok := parseBoxSpacing([]any{1, 2, 3})
	if ok {
		t.Fatal("expected false for any slice of wrong length")
	}
}

func TestParseBoxSpacing_SliceAnyInvalidElement(t *testing.T) {
	_, ok := parseBoxSpacing([]any{1, "bad", 3, 4})
	if ok {
		t.Fatal("expected false for any slice with invalid element")
	}
}

func TestParseBoxSpacing_UnknownType(t *testing.T) {
	_, ok := parseBoxSpacing(true)
	if ok {
		t.Fatal("expected false for bool")
	}
}

func TestIntValue_AllNumericTypes(t *testing.T) {
	if v, ok := intValue(int(42)); !ok || v != 42 {
		t.Fatalf("int: got %d %v, want 42 true", v, ok)
	}
	if v, ok := intValue(int8(8)); !ok || v != 8 {
		t.Fatalf("int8: got %d %v, want 8 true", v, ok)
	}
	if v, ok := intValue(int16(16)); !ok || v != 16 {
		t.Fatalf("int16: got %d %v, want 16 true", v, ok)
	}
	if v, ok := intValue(int32(32)); !ok || v != 32 {
		t.Fatalf("int32: got %d %v, want 32 true", v, ok)
	}
	if v, ok := intValue(int64(64)); !ok || v != 64 {
		t.Fatalf("int64: got %d %v, want 64 true", v, ok)
	}
	if v, ok := intValue(float32(3.14)); !ok || v != 3 {
		t.Fatalf("float32: got %d %v, want 3 true", v, ok)
	}
	if v, ok := intValue(float64(2.71)); !ok || v != 2 {
		t.Fatalf("float64: got %d %v, want 2 true", v, ok)
	}
}

func TestIntValue_String(t *testing.T) {
	if v, ok := intValue("42"); !ok || v != 42 {
		t.Fatalf("string: got %d %v, want 42 true", v, ok)
	}
	if v, ok := intValue("  42px  "); !ok || v != 42 {
		t.Fatalf("string with px: got %d %v, want 42 true", v, ok)
	}
	if _, ok := intValue("not-a-number"); ok {
		t.Fatal("expected false for invalid string")
	}
	if _, ok := intValue(true); ok {
		t.Fatal("expected false for bool")
	}
}

func TestColorValue_RenderColorPtr(t *testing.T) {
	c, ok := colorValue(&RenderColor{R: 1, G: 2, B: 3, A: 4})
	if !ok || c == nil {
		t.Fatal("expected ok")
	}
	if c.R != 1 || c.G != 2 || c.B != 3 || c.A != 4 {
		t.Fatalf("unexpected color: %+v", *c)
	}
}

func TestColorValue_RenderColorValue(t *testing.T) {
	c, ok := colorValue(RenderColor{R: 5, G: 6, B: 7, A: 8})
	if !ok || c == nil {
		t.Fatal("expected ok")
	}
	if c.R != 5 || c.G != 6 || c.B != 7 || c.A != 8 {
		t.Fatalf("unexpected color: %+v", *c)
	}
}

func TestColorValue_String(t *testing.T) {
	c, ok := colorValue("#ff0000")
	if !ok || c == nil {
		t.Fatal("expected ok")
	}
	if c.R != 0xff || c.G != 0x00 || c.B != 0x00 || c.A != 0xff {
		t.Fatalf("unexpected color: %+v", *c)
	}
}

func TestColorValue_StringWithHash(t *testing.T) {
	c, ok := colorValue("#00ff00ff")
	if !ok || c == nil {
		t.Fatal("expected ok")
	}
	if c.R != 0x00 || c.G != 0xff || c.B != 0x00 || c.A != 0xff {
		t.Fatalf("unexpected color: %+v", *c)
	}
}

func TestColorValue_InvalidString(t *testing.T) {
	_, ok := colorValue("invalid")
	if ok {
		t.Fatal("expected false for invalid color string")
	}
}

func TestColorValue_UnknownType(t *testing.T) {
	_, ok := colorValue(42)
	if ok {
		t.Fatal("expected false for int")
	}
}

func TestParseHexColor_Six(t *testing.T) {
	c, ok := parseHexColor("ff00ff")
	if !ok {
		t.Fatal("expected ok for 6-char hex")
	}
	if c == nil {
		t.Fatal("expected non-nil color")
	}
	// ff00ff -> ff00ffff -> R=0xff, G=0x00, B=0xff, A=0xff
	_ = c
}

func TestParseHexColor_Short(t *testing.T) {
	_, ok := parseHexColor("fff")
	if ok {
		t.Fatal("expected false for 3-char hex")
	}
}

func TestParseHexColor_Invalid(t *testing.T) {
	_, ok := parseHexColor("xyz")
	if ok {
		t.Fatal("expected false for invalid hex")
	}
}

func TestParseHexColor_TooShort(t *testing.T) {
	_, ok := parseHexColor("12")
	if ok {
		t.Fatal("expected false for 2-char hex")
	}
}

func TestParseHexColor_InvalidChars(t *testing.T) {
	_, ok := parseHexColor("gggggg")
	if ok {
		t.Fatal("expected false for invalid hex chars")
	}
}
