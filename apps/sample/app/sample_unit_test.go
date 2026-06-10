package app_test

import (
	"testing"

	sampleapp "toolkit/apps/sample/app"
	"toolkit/core"
	"toolkit/flex"
	"toolkit/ui"
)

// ── SampleCount ──

func TestSampleCount_New(t *testing.T) {
	t.Parallel()
	c := sampleapp.NewSampleCount()
	if c == nil {
		t.Fatal("NewSampleCount returned nil")
	}
	sig := c.CountSignal()
	if sig == nil {
		t.Fatal("CountSignal returned nil")
	}
	if sig.Get() != 0 {
		t.Errorf("initial count = %d, want 0", sig.Get())
	}
}

func TestSampleCount_NodeIdentity(t *testing.T) {
	t.Parallel()
	c := sampleapp.NewSampleCount()
	if id := c.NodeIdentity(); id != "sample-count" {
		t.Errorf("NodeIdentity = %q, want %q", id, "sample-count")
	}
}

func TestSampleCount_CountSignal(t *testing.T) {
	t.Parallel()
	c := sampleapp.NewSampleCount()
	sig := c.CountSignal()

	sig.Set(5)
	if sig.Get() != 5 {
		t.Errorf("count = %d, want 5", sig.Get())
	}
}

func TestSampleCount_Render_Default(t *testing.T) {
	t.Parallel()
	c := sampleapp.NewSampleCount()
	node := c.Render(nil)

	if node.Kind != ui.KindRow {
		t.Errorf("expected KindRow, got %v", node.Kind)
	}
	// Row should have: -1 button, display view, +1 button
	if len(node.Children) != 3 {
		t.Fatalf("expected 3 children, got %d", len(node.Children))
	}

	// First child: "-1" button
	btn1 := node.Children[0].(*ui.Node)
	if btn1.Kind != ui.KindButton {
		t.Errorf("expected KindButton for -1, got %v", btn1.Kind)
	}
	if bp, ok := btn1.Props.(*ui.ButtonProps); ok {
		if bp.Label != "-1" {
			t.Errorf("button label = %q, want %q", bp.Label, "-1")
		}
	}

	// Second child: display view with text "0"
	displayView := node.Children[1].(*ui.Node)
	if displayView.Kind != ui.KindView {
		t.Errorf("expected KindView for display, got %v", displayView.Kind)
	}
	if len(displayView.Children) != 1 {
		t.Fatalf("expected 1 child in display, got %d", len(displayView.Children))
	}
	textNode := displayView.Children[0].(*ui.Node)
	if textNode.Kind != ui.KindText {
		t.Errorf("expected KindText for count, got %v", textNode.Kind)
	}
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "0" {
			t.Errorf("count text = %q, want %q", tp.Content, "0")
		}
	}

	// Third child: "+1" button
	btn2 := node.Children[2].(*ui.Node)
	if btn2.Kind != ui.KindButton {
		t.Errorf("expected KindButton for +1, got %v", btn2.Kind)
	}
	if bp, ok := btn2.Props.(*ui.ButtonProps); ok {
		if bp.Label != "+1" {
			t.Errorf("button label = %q, want %q", bp.Label, "+1")
		}
	}
}

func TestSampleCount_Render_AfterSet(t *testing.T) {
	t.Parallel()
	c := sampleapp.NewSampleCount()
	c.CountSignal().Set(7)
	node := c.Render(nil)

	displayView := node.Children[1].(*ui.Node)
	textNode := displayView.Children[0].(*ui.Node)
	if tp, ok := textNode.Props.(*ui.TextProps); ok {
		if tp.Content != "7" {
			t.Errorf("count text = %q, want %q", tp.Content, "7")
		}
	}
}

// ── SampleInput ──

func TestSampleInput_New(t *testing.T) {
	t.Parallel()
	in := sampleapp.NewSampleInput("type here")
	if in == nil {
		t.Fatal("NewSampleInput returned nil")
	}
}

func TestSampleInput_NodeIdentity(t *testing.T) {
	t.Parallel()
	in := sampleapp.NewSampleInput("placeholder")
	if id := in.NodeIdentity(); id != "sample-input" {
		t.Errorf("NodeIdentity = %q, want %q", id, "sample-input")
	}
}

func TestSampleInput_Binding(t *testing.T) {
	t.Parallel()
	in := sampleapp.NewSampleInput("placeholder")
	b := in.Binding()
	if b == nil {
		t.Fatal("Binding returned nil")
	}
}

func TestSampleInput_LabelSignal(t *testing.T) {
	t.Parallel()
	in := sampleapp.NewSampleInput("placeholder")
	ls := in.LabelSignal()
	if ls == nil {
		t.Fatal("LabelSignal returned nil")
	}
	if ls.Get() != "" {
		t.Errorf("initial label = %q, want empty", ls.Get())
	}

	ls.Set("hello")
	if ls.Get() != "hello" {
		t.Errorf("label = %q, want %q", ls.Get(), "hello")
	}
}

func TestSampleInput_Render(t *testing.T) {
	t.Parallel()
	in := sampleapp.NewSampleInput("type here")
	node := in.Render(nil)

	if node.Kind != ui.KindCol {
		t.Errorf("expected KindCol, got %v", node.Kind)
	}
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(node.Children))
	}

	inputNode := node.Children[0].(*ui.Node)
	if inputNode.Kind != ui.KindInputField {
		t.Errorf("expected KindInputField, got %v", inputNode.Kind)
	}
}

func TestSampleInput_InputBinding(t *testing.T) {
	t.Parallel()
	in := sampleapp.NewSampleInput("placeholder")

	// Verify the binding provider interface used by PropagateFocus.
	type bindingProvider interface{ InputBinding() core.InputBinding }
	bp, ok := interface{}(in).(bindingProvider)
	if !ok {
		t.Fatal("SampleInput does not implement InputBinding() core.InputBinding for PropagateFocus")
	}

	fb := bp.InputBinding()
	if fb == nil {
		t.Fatal("InputBinding() returned nil")
	}

	// InputBinding() and Binding() must return the same binding instance.
	if fb != in.Binding() {
		t.Error("InputBinding() and Binding() returned different binding instances")
	}

	// Verify the binding supports cursor management used for caret blink:
	// the pipeline calls Cursor(), SetCursor(), ScrollOffset(), EnsureCursorVisible.
	type cursorBinding interface {
		Cursor() int
		ScrollOffset() int
	}
	cb, ok := fb.(cursorBinding)
	if !ok {
		t.Fatal("binding does not implement Cursor/ScrollOffset for caret blink")
	}

	// Initial cursor and scroll offset should be zero.
	if cb.Cursor() != 0 {
		t.Errorf("initial cursor = %d, want 0", cb.Cursor())
	}
	if cb.ScrollOffset() != 0 {
		t.Errorf("initial scroll offset = %d, want 0", cb.ScrollOffset())
	}

	// Binding supports SetCursor via the cursorVisibilityBinding used by
	// EnsureCursorVisible in the pipeline.
	type visibilityBinding interface {
		EnsureCursorVisible(viewportWidth int, advances []int)
	}
	if _, ok2 := fb.(visibilityBinding); !ok2 {
		t.Fatal("binding does not implement EnsureCursorVisible for caret scroll management")
	}
}

// ── SampleScreen ──

func TestSampleScreen_New(t *testing.T) {
	t.Parallel()
	s := sampleapp.NewSampleScreen()
	if s == nil {
		t.Fatal("NewSampleScreen returned nil")
	}
}

func TestSampleScreen_DefaultSize(t *testing.T) {
	t.Parallel()
	s := sampleapp.NewSampleScreen()
	w, h := s.DefaultSize()
	if w != "640px" || h != "480px" {
		t.Errorf("DefaultSize = (%q, %q), want (%q, %q)", w, h, "640px", "480px")
	}
}

func TestSampleScreen_NodeIdentity(t *testing.T) {
	t.Parallel()
	s := sampleapp.NewSampleScreen()
	if id := s.NodeIdentity(); id != "sample-screen" {
		t.Errorf("NodeIdentity = %q, want %q", id, "sample-screen")
	}
}

func TestSampleScreen_Count(t *testing.T) {
	t.Parallel()
	s := sampleapp.NewSampleScreen()
	c := s.Count()
	if c == nil {
		t.Fatal("Count returned nil")
	}
	if sig := c.CountSignal(); sig == nil {
		t.Fatal("CountSignal returned nil")
	}
}

func TestSampleScreen_Input(t *testing.T) {
	t.Parallel()
	s := sampleapp.NewSampleScreen()
	in := s.Input()
	if in == nil {
		t.Fatal("Input returned nil")
	}
	if b := in.Binding(); b == nil {
		t.Fatal("Input.Binding returned nil")
	}
}

func TestSampleScreen_Render(t *testing.T) {
	t.Parallel()
	s := sampleapp.NewSampleScreen()
	vp := flex.Rect{Width: 640, Height: 480}
	node := s.Render(vp)
	if node == nil {
		t.Fatal("Render returned nil")
	}
	if len(node.Children) == 0 {
		t.Error("Render tree root has no children")
	}
}

func TestSampleScreen_Close(t *testing.T) {
	t.Parallel()
	s := sampleapp.NewSampleScreen()
	if err := s.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}
