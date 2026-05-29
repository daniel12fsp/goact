package flex

import (
	"strings"
	"testing"

	"toolkit/render"
)

// --- ChildBuilder tests ---

func TestChildBuilder_Basic(t *testing.T) {
	n := &render.RenderNode{Kind: render.KindView}
	cb := Child(n)
	if cb.Node() != n {
		t.Errorf("Child(n).Node() returned different node")
	}
}

func TestChildBuilder_WithItem(t *testing.T) {
	n := &render.RenderNode{Kind: render.KindView}
	cb := Child(n).WithItem(Grow("1"), Basis("25%"))
	// Node() should return the wrapped node unchanged.
	if cb.Node() != n {
		t.Errorf("Child().WithItem().Node() returned different node")
	}
}

func TestChildBuilder_GrowShrinkBasisOrder(t *testing.T) {
	n := &render.RenderNode{Kind: render.KindText, Text: "x"}
	cb := Child(n).Grow("2").Shrink("1").Basis("50%").Order("-1")
	_ = cb // just verifies chaining compiles
}

// --- Row builder tests ---

func TestRow_BuilderKind(t *testing.T) {
	cb := Child(&render.RenderNode{Kind: render.KindView})
	n, err := NewRow(cb).Node()
	if err != nil {
		t.Fatalf("NewRow(Child()).Node() unexpected error: %v", err)
	}
	if n.Kind != KindRow {
		t.Errorf("NewRow(Child()).Kind = %v, want %v", n.Kind, KindRow)
	}
}

func TestRow_BuilderChildren(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindView}
	c2 := &render.RenderNode{Kind: render.KindText, Text: "hello"}
	n, err := NewRow(Child(c1), Child(c2)).Node()
	if err != nil {
		t.Fatalf("NewRow(Child(), Child()).Node() unexpected error: %v", err)
	}
	if len(n.Children) != 2 {
		t.Fatalf("Row children len = %d, want 2", len(n.Children))
	}
	if n.Children[0].Kind != render.KindView {
		t.Errorf("child 0 kind = %v, want %v", n.Children[0].Kind, render.KindView)
	}
	if n.Children[1].Kind != render.KindText {
		t.Errorf("child 1 kind = %v, want %v", n.Children[1].Kind, render.KindText)
	}
}

func TestCol_BuilderKind(t *testing.T) {
	cb := Child(&render.RenderNode{Kind: render.KindStack})
	n, err := NewCol(cb).Node()
	if err != nil {
		t.Fatalf("NewCol(Child()).Node() unexpected error: %v", err)
	}
	if n.Kind != KindCol {
		t.Errorf("NewCol(Child()).Kind = %v, want %v", n.Kind, KindCol)
	}
}

func TestCol_BuilderChildren(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindView}
	n, err := NewCol(Child(c1)).Node()
	if err != nil {
		t.Fatalf("NewCol(Child()).Node() unexpected error: %v", err)
	}
	if len(n.Children) != 1 {
		t.Fatalf("Col children len = %d, want 1", len(n.Children))
	}
	if n.Children[0].Kind != render.KindView {
		t.Errorf("child kind = %v, want %v", n.Children[0].Kind, render.KindView)
	}
}

func TestRow_Empty(t *testing.T) {
	n, err := NewRow().Node()
	if err != nil {
		t.Fatalf("NewRow().Node() unexpected error: %v", err)
	}
	if n.Children != nil {
		t.Errorf("NewRow().Children = %v, want nil", n.Children)
	}
}

func TestCol_Empty(t *testing.T) {
	n, err := NewCol().Node()
	if err != nil {
		t.Fatalf("NewCol().Node() unexpected error: %v", err)
	}
	if n.Children != nil {
		t.Errorf("NewCol().Children = %v, want nil", n.Children)
	}
}

// --- Container metadata with builder ---

func TestContainerBuilder_Direction(t *testing.T) {
	n, err := NewRow(Child(&render.RenderNode{Kind: render.KindView})).Direction("column").Node()
	if err != nil {
		t.Fatalf("NewRow().Direction('column').Node() unexpected error: %v", err)
	}
	c := ContainerFor(n)
	if c.Direction != DirectionColumn {
		t.Errorf("ContainerFor().Direction = %v, want %v", c.Direction, DirectionColumn)
	}
}

func TestContainerBuilder_Gap(t *testing.T) {
	n, err := NewRow(Child(&render.RenderNode{Kind: render.KindView})).Gap("10px").Node()
	if err != nil {
		t.Fatalf("NewRow().Gap('10px').Node() unexpected error: %v", err)
	}
	c := ContainerFor(n)
	if c.Gap != 10 {
		t.Errorf("ContainerFor().Gap = %v, want 10", c.Gap)
	}
}

func TestContainerBuilder_FullConfig(t *testing.T) {
	n, err := NewCol(
		Child(&render.RenderNode{Kind: render.KindView}).Grow("1"),
		Child(&render.RenderNode{Kind: render.KindText, Text: "x"}),
	).Direction("column").Wrap("wrap").Gap("8px").JustifyContent("center").AlignItems("flex-end").Node()
	if err != nil {
		t.Fatalf("full config Node() unexpected error: %v", err)
	}

	c := ContainerFor(n)
	if c.Direction != DirectionColumn {
		t.Errorf("Direction = %v, want DirectionColumn", c.Direction)
	}
	if c.Wrap != WrapWrap {
		t.Errorf("Wrap = %v, want WrapWrap", c.Wrap)
	}
	if c.Gap != 8 {
		t.Errorf("Gap = %v, want 8", c.Gap)
	}
	if c.JustifyContent != JustifyCenter {
		t.Errorf("JustifyContent = %v, want JustifyCenter", c.JustifyContent)
	}
	if c.AlignItems != AlignItemsFlexEnd {
		t.Errorf("AlignItems = %v, want AlignItemsFlexEnd", c.AlignItems)
	}
}

func TestContainerBuilder_ItemMetadataPreserved(t *testing.T) {
	leaf := &render.RenderNode{Kind: render.KindText, Text: "x"}

	n, err := NewCol(Child(leaf).Grow("2").Shrink("1")).Node()
	if err != nil {
		t.Fatalf("Node() unexpected error: %v", err)
	}

	if len(n.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(n.Children))
	}
	it := ItemFor(&n.Children[0])
	if it.Grow != 2 {
		t.Errorf("ItemFor().Grow = %v, want 2", it.Grow)
	}
	if it.Shrink != 1 {
		t.Errorf("ItemFor().Shrink = %v, want 1", it.Shrink)
	}
}

func TestContainerBuilder_SourceOrderPreserved(t *testing.T) {
	n, err := NewRow(
		Child(&render.RenderNode{Kind: render.KindView}),
		Child(&render.RenderNode{Kind: render.KindText, Text: "a"}),
		Child(&render.RenderNode{Kind: render.KindImage}),
	).Node()
	if err != nil {
		t.Fatalf("Node() unexpected error: %v", err)
	}

	if len(n.Children) != 3 {
		t.Fatalf("children = %d, want 3", len(n.Children))
	}
	if n.Children[0].Kind != render.KindView {
		t.Errorf("child[0] kind = %v, want KindView", n.Children[0].Kind)
	}
	if n.Children[1].Text != "a" {
		t.Errorf("child[1].Text = %q, want 'a'", n.Children[1].Text)
	}
	if n.Children[2].Kind != render.KindImage {
		t.Errorf("child[2] kind = %v, want KindImage", n.Children[2].Kind)
	}
}

// --- Validation tests ---

func TestContainerBuilder_InvalidContainerDirection(t *testing.T) {
	_, err := NewRow(Child(&render.RenderNode{Kind: render.KindView})).Direction("sideways").Node()
	if err == nil {
		t.Fatal("NewRow().Direction('sideways').Node() expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "sideways") {
		t.Errorf("error should mention 'sideways', got: %s", msg)
	}
	if !strings.Contains(msg, "flex-direction") {
		t.Errorf("error should mention 'flex-direction', got: %s", msg)
	}
}

func TestContainerBuilder_InvalidItemOption(t *testing.T) {
	_, err := NewRow(Child(&render.RenderNode{Kind: render.KindView}).Grow("abc")).Node()
	if err == nil {
		t.Fatal("NewRow(Child().Grow('abc')).Node() expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "abc") {
		t.Errorf("error should mention 'abc', got: %s", msg)
	}
	if !strings.Contains(msg, "flex-grow") {
		t.Errorf("error should mention 'flex-grow', got: %s", msg)
	}
}

func TestContainerBuilder_MultipleInvalidOptions(t *testing.T) {
	_, err := NewRow(
		Child(&render.RenderNode{Kind: render.KindView}).Grow("abc").Basis("1em"),
		Child(&render.RenderNode{Kind: render.KindText}),
	).Direction("sideways").Node()
	if err == nil {
		t.Fatal("multiple invalid options expected error, got nil")
	}
	msg := err.Error()
	// Should contain all errors.
	if !strings.Contains(msg, "abc") {
		t.Errorf("error should mention 'abc', got: %s", msg)
	}
	if !strings.Contains(msg, "1em") {
		t.Errorf("error should mention '1em', got: %s", msg)
	}
	if !strings.Contains(msg, "sideways") {
		t.Errorf("error should mention 'sideways', got: %s", msg)
	}
	if !strings.Contains(msg, "root/child[0]") {
		t.Errorf("error should include path 'root/child[0]', got: %s", msg)
	}
	if !strings.Contains(msg, "root") {
		t.Errorf("error should include path 'root', got: %s", msg)
	}
}

func TestContainerBuilder_NilChild(t *testing.T) {
	_, err := NewRow(Child(nil)).Node()
	if err == nil {
		t.Fatal("NewRow(Child(nil)).Node() expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "nil") {
		t.Errorf("error should mention 'nil', got: %s", msg)
	}
	if !strings.Contains(msg, "root/child[0]") {
		t.Errorf("error should include path, got: %s", msg)
	}
}

func TestContainerBuilder_NilChildAmongValid(t *testing.T) {
	c1 := &render.RenderNode{Kind: render.KindView}
	_, err := NewRow(Child(c1), Child(nil), Child(c1)).Node()
	if err == nil {
		t.Fatal("Row with nil child expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "child[1]") {
		t.Errorf("error should include child[1] path, got: %s", msg)
	}
}

func TestContainerBuilder_InvalidItemShrink(t *testing.T) {
	_, err := NewRow(Child(&render.RenderNode{Kind: render.KindView}).Shrink("-1")).Node()
	if err == nil {
		t.Fatal("NewRow(Child().Shrink('-1')).Node() expected error, got nil")
	}
}

func TestContainerBuilder_InvalidAlignSelf(t *testing.T) {
	_, err := NewRow(Child(&render.RenderNode{Kind: render.KindView}).AlignSelf("bogus")).Node()
	if err == nil {
		t.Fatal("NewRow(Child().AlignSelf('bogus')).Node() expected error, got nil")
	}
}

// --- Must tests ---

func TestContainerBuilder_Must(t *testing.T) {
	n, err := NewRow(Child(&render.RenderNode{Kind: render.KindView})).Direction("row").Node()
	if err != nil {
		t.Fatalf("Node() unexpected error: %v", err)
	}
	result := Must(n, nil)
	if result != n {
		t.Errorf("Must(n, nil) = %v, want %v", result, n)
	}
}

func TestContainerBuilder_MustPanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("Must did not panic on invalid builder")
		}
		_, ok := r.(error)
		if !ok {
			t.Fatalf("Must panic value = %T(%v), want error", r, r)
		}
	}()

	Must(NewRow(Child(&render.RenderNode{Kind: render.KindView})).Direction("sideways").Node())
}

// --- WithContainer with standalone options ---

func TestContainerBuilder_WithContainerStandalone(t *testing.T) {
	n, err := NewRow(Child(&render.RenderNode{Kind: render.KindView})).WithContainer(
		ContainerDirection("column"),
		ContainerGap("12px"),
		ContainerJustifyContent("center"),
	).Node()
	if err != nil {
		t.Fatalf("WithContainer standalone Node() unexpected error: %v", err)
	}
	c := ContainerFor(n)
	if c.Direction != DirectionColumn {
		t.Errorf("Direction = %v, want DirectionColumn", c.Direction)
	}
	if c.Gap != 12 {
		t.Errorf("Gap = %v, want 12", c.Gap)
	}
	if c.JustifyContent != JustifyCenter {
		t.Errorf("JustifyContent = %v, want JustifyCenter", c.JustifyContent)
	}
}

func TestContainerBuilder_WithContainerInvalid(t *testing.T) {
	_, err := NewRow(Child(&render.RenderNode{Kind: render.KindView})).WithContainer(
		ContainerDirection("sideways"),
		ContainerWrap("bogus"),
	).Node()
	if err == nil {
		t.Fatal("WithContainer with invalid options expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "sideways") || !strings.Contains(msg, "bogus") {
		t.Errorf("error should mention both invalid values, got: %s", msg)
	}
}

// --- Edge cases ---

func TestContainerBuilder_WithContainerSize(t *testing.T) {
	n, err := NewRow(Child(&render.RenderNode{Kind: render.KindView})).WithContainer(
		ContainerSize("400px", "300px"),
	).Width("500px").Node()
	if err != nil {
		t.Fatalf("Node() unexpected error: %v", err)
	}
	c := ContainerFor(n)
	// Width should be the one from the last applied option (Width method after WithContainer).
	if c.Width != 500 {
		t.Errorf("Width = %v, want 500", c.Width)
	}
	if c.Height != 300 {
		t.Errorf("Height = %v, want 300", c.Height)
	}
}

func TestRow_BuilderDeepClone(t *testing.T) {
	original := &render.RenderNode{Kind: render.KindText, Text: "original"}
	n, err := NewRow(Child(original)).Node()
	if err != nil {
		t.Fatalf("Node() unexpected error: %v", err)
	}
	if len(n.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(n.Children))
	}
	// The child in the render tree should be a clone, not the original pointer.
	if &n.Children[0] == original {
		t.Errorf("NewRow(Child(original)) did not clone the child node")
	}
}

func TestContainerBuilder_OrderStringValid(t *testing.T) {
	n, err := NewRow(Child(&render.RenderNode{Kind: render.KindView}).Order("2")).Node()
	if err != nil {
		t.Fatalf("Node() with valid order unexpected error: %v", err)
	}
	if len(n.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(n.Children))
	}
}

func TestContainerBuilder_OrderStringInvalid(t *testing.T) {
	_, err := NewRow(Child(&render.RenderNode{Kind: render.KindView}).Order("abc")).Node()
	if err == nil {
		t.Fatal("order 'abc' expected error, got nil")
	}
}

func TestContainerBuilder_ItemMinMaxValid(t *testing.T) {
	n, err := NewRow(
		Child(&render.RenderNode{Kind: render.KindView}).ItemMinWidth("10px").ItemMaxWidth("200px"),
	).Node()
	if err != nil {
		t.Fatalf("Node() with min/max unexpected error: %v", err)
	}
	if len(n.Children) != 1 {
		t.Fatalf("children = %d, want 1", len(n.Children))
	}
	it := ItemFor(&n.Children[0])
	if it.MinWidth != 10 {
		t.Errorf("MinWidth = %v, want 10", it.MinWidth)
	}
	if it.MaxWidth != 200 {
		t.Errorf("MaxWidth = %v, want 200", it.MaxWidth)
	}
}

func TestContainerBuilder_BoxSizingContentBox(t *testing.T) {
	n, err := NewRow(Child(&render.RenderNode{Kind: render.KindView})).Node()
	if err != nil {
		t.Fatalf("Node() unexpected error: %v", err)
	}
	_ = n // content-box is default, no validation needed for empty
}

func TestContainerBuilder_BorderBoxRejected(t *testing.T) {
	// Use WithContainer with a direct BoxSizing approach. Since there's no
	// standalone BoxSizing option, we use the closure approach.
	_, err := NewRow(Child(&render.RenderNode{Kind: render.KindView})).WithContainer(
		func(cfg *CSSContainerConfig) { cfg.BoxSizing = "border-box" },
	).Node()
	if err == nil {
		t.Fatal("border-box expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "border-box") {
		t.Errorf("error should mention 'border-box', got: %s", msg)
	}
}
