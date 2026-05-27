package dsl

import (
	"testing"

	"toolkit/image"
	"toolkit/input"
	"toolkit/render"
	"toolkit/styles"
)

func TestTextNodeFields(t *testing.T) {
	t.Parallel()
	n := Text("hello world")
	if n.Kind != render.KindText {
		t.Errorf("expected KindText, got %v", n.Kind)
	}
	if got := string(n.Actions["content"]); got != "hello world" {
		t.Errorf("expected content=%q, got %q", "hello world", got)
	}
}

func TestButtonNodeFields(t *testing.T) {
	t.Parallel()
	n := Button("Submit")
	if n.Kind != KindButton {
		t.Errorf("expected KindButton, got %v", n.Kind)
	}
	if got := string(n.Actions["label"]); got != "Submit" {
		t.Errorf("expected label=%q, got %q", "Submit", got)
	}
}

func TestButtonWithOnClick(t *testing.T) {
	t.Parallel()
	n := Button("Go", OnClick("app", "navigate"))
	if n.Kind != KindButton {
		t.Errorf("expected KindButton, got %v", n.Kind)
	}
	if got := string(n.Actions["click"]); got != "app:navigate" {
		t.Errorf("expected click=app:navigate, got %q", got)
	}
}

func TestImageNodeFields(t *testing.T) {
	t.Parallel()
	p := image.Props{
		Source: "photo.png",
		Width:  100,
		Height: 200,
	}
	n := Image(p)
	if n.Kind != render.KindImage {
		t.Errorf("expected KindImage, got %v", n.Kind)
	}
	if got := string(n.Actions["source"]); got != "photo.png" {
		t.Errorf("expected source=%q, got %q", "photo.png", got)
	}
}

func TestInputFieldNodeFields(t *testing.T) {
	t.Parallel()
	b := input.NewBinding(input.Props{Placeholder: "Enter text"}, input.NewState())
	n := InputField(b)
	if n.Kind != KindInputField {
		t.Errorf("expected KindInputField, got %v", n.Kind)
	}
	if got := string(n.Actions["placeholder"]); got != "Enter text" {
		t.Errorf("expected placeholder=%q, got %q", "Enter text", got)
	}
}

func TestRectNodeFields(t *testing.T) {
	t.Parallel()
	n := Rect()
	if n.Kind != KindRect {
		t.Errorf("expected KindRect, got %v", n.Kind)
	}
}

func TestRectWithOnClick(t *testing.T) {
	t.Parallel()
	n := Rect(OnClick("ui", "tap"))
	if n.Kind != KindRect {
		t.Errorf("expected KindRect, got %v", n.Kind)
	}
	if _, ok := n.Actions["click"]; !ok {
		t.Fatal("expected click action on Rect")
	}
	if got := string(n.Actions["click"]); got != "ui:tap" {
		t.Errorf("expected click=ui:tap, got %q", got)
	}
}

func TestSeparatorNodeFields(t *testing.T) {
	t.Parallel()
	n := Separator()
	if n.Kind != KindSeparator {
		t.Errorf("expected KindSeparator, got %v", n.Kind)
	}
}

func TestSpacerNodeFields(t *testing.T) {
	t.Parallel()
	n := Spacer()
	if n.Kind != KindSpacer {
		t.Errorf("expected KindSpacer, got %v", n.Kind)
	}
}

func TestTextWithStyle(t *testing.T) {
	t.Parallel()
	n := Text("styled", WithStyle(
		styles.WithBackground(styles.NewColor(255, 0, 0, 255)),
		styles.WithOpacity(0.8),
	))
	s := StyleFor(n)
	if s.Background.String() != "rgba(255,0,0,255)" {
		t.Errorf("expected red background, got %s", s.Background)
	}
	if s.Opacity != 0.8 {
		t.Errorf("expected opacity 0.8, got %v", s.Opacity)
	}
}

func TestStyleReplacementSemantics(t *testing.T) {
	t.Parallel()
	// Two WithStyle calls: the second should fully replace the first.
	n := Text("replace",
		WithStyle(
			styles.WithBackground(styles.NewColor(255, 0, 0, 255)),
			styles.WithSize(100, 50),
		),
		WithStyle(
			styles.WithForeground(styles.NewColor(0, 255, 0, 255)),
			styles.WithOpacity(0.5),
		),
	)
	s := StyleFor(n)
	// The first descriptor is replaced; background and size should be zero-valued.
	if s.Background.String() != "rgba(0,0,0,0)" {
		t.Errorf("expected zero background (replaced), got %s", s.Background)
	}
	if s.Width != 0 || s.Height != 0 {
		t.Errorf("expected zero size (replaced), got %v x %v", s.Width, s.Height)
	}
	// Second descriptor's values should be present.
	if s.Foreground.String() != "rgba(0,255,0,255)" {
		t.Errorf("expected green foreground from second WithStyle, got %s", s.Foreground)
	}
	if s.Opacity != 0.5 {
		t.Errorf("expected opacity 0.5 from second WithStyle, got %v", s.Opacity)
	}
}

func TestInapplicableOnClickWarning(t *testing.T) {
	t.Parallel()
	var diags []Diagnostic
	SetDiagnosticsHook(func(d Diagnostic) {
		diags = append(diags, d)
	})
	defer SetDiagnosticsHook(nil)

	// Text does not support OnClick; should emit a warning.
	_ = Text("no click", OnClick("app", "fail"))

	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}
	if diags[0].Kind != DiagWarning {
		t.Errorf("expected DiagWarning, got %v", diags[0].Kind)
	}
	if diags[0].Node != "Text" {
		t.Errorf("expected Node=Text, got %q", diags[0].Node)
	}
	if diags[0].Option != "OnClick" {
		t.Errorf("expected Option=OnClick, got %q", diags[0].Option)
	}
}

func TestOnClickOnInteractiveNodesNoWarning(t *testing.T) {
	t.Parallel()
	var diags []Diagnostic
	SetDiagnosticsHook(func(d Diagnostic) {
		diags = append(diags, d)
	})
	defer SetDiagnosticsHook(nil)

	_ = Button("ok", OnClick("app", "go"))
	_ = Rect(OnClick("ui", "tap"))

	if len(diags) != 0 {
		t.Errorf("expected 0 diagnostics for interactive nodes, got %d: %+v", len(diags), diags)
	}
}

func TestInputFieldWithStyle(t *testing.T) {
	t.Parallel()
	b := input.NewBinding(input.Props{Placeholder: "type here"}, input.NewState())
	n := InputField(b, WithStyle(
		styles.WithBackground(styles.NewColor(240, 240, 240, 255)),
	))
	s := StyleFor(n)
	if s.Background.String() != "rgba(240,240,240,255)" {
		t.Errorf("expected light gray background, got %s", s.Background)
	}
}

func TestRectWithStyle(t *testing.T) {
	t.Parallel()
	n := Rect(WithStyle(
		styles.WithSize(50, 30),
		styles.WithBackground(styles.NewColor(0, 0, 255, 255)),
	))
	s := StyleFor(n)
	if s.Width != 50 || s.Height != 30 {
		t.Errorf("expected size 50x30, got %v x %v", s.Width, s.Height)
	}
	if s.Background.String() != "rgba(0,0,255,255)" {
		t.Errorf("expected blue background, got %s", s.Background)
	}
}

func TestSeparatorWithStyle(t *testing.T) {
	t.Parallel()
	n := Separator(WithStyle(
		styles.WithBackground(styles.NewColor(200, 200, 200, 255)),
		styles.WithSize(0, 1),
	))
	s := StyleFor(n)
	if s.Height != 1 {
		t.Errorf("expected height=1, got %v", s.Height)
	}
}

func TestSpacerWithStyle(t *testing.T) {
	t.Parallel()
	n := Spacer(WithStyle(styles.WithSize(10, 10)))
	s := StyleFor(n)
	if s.Width != 10 || s.Height != 10 {
		t.Errorf("expected size 10x10, got %v x %v", s.Width, s.Height)
	}
}

func TestNoDiagnosticsWithoutHook(t *testing.T) {
	t.Parallel()
	// Ensure no panic when no hook is set.
	_ = Text("test", OnClick("app", "nope"))
	_ = Button("ok", OnClick("app", "go"))
}
