package dsl

import (
	"testing"

	"toolkit/component"
	"toolkit/cursor"
	"toolkit/image"
	"toolkit/input"
	"toolkit/layout"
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
	if got := string(n.EventActions["click"]); got != "app:navigate" {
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
	b := func() *input.Binding {
		text := "hello"
		cursor := 3
		st := input.NewState(&text, &cursor, nil, nil)
		return input.NewBinding(input.Props{Placeholder: "Enter text"}, st)
	}()
	n := InputField("hello", 3, 1, 4, "Enter text", b)
	if n.Kind != KindInputField {
		t.Errorf("expected KindInputField, got %v", n.Kind)
	}
	if n.Text != "hello" {
		t.Errorf("expected Text=%q, got %q", "hello", n.Text)
	}
	if n.CursorPos != 3 {
		t.Errorf("expected CursorPos=3, got %d", n.CursorPos)
	}
	if n.SelectionStart != 1 {
		t.Errorf("expected SelectionStart=1, got %d", n.SelectionStart)
	}
	if n.SelectionEnd != 4 {
		t.Errorf("expected SelectionEnd=4, got %d", n.SelectionEnd)
	}
	if n.Placeholder != "Enter text" {
		t.Errorf("expected Placeholder=%q, got %q", "Enter text", n.Placeholder)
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
	if _, ok := n.EventActions["click"]; !ok {
		t.Fatal("expected click action on Rect")
	}
	if got := string(n.EventActions["click"]); got != "ui:tap" {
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
	// No t.Parallel — uses global SetDiagnosticsHook.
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
	// No t.Parallel — uses global SetDiagnosticsHook.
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
	b := func() *input.Binding {
		text := ""
		cursor := 0
		st := input.NewState(&text, &cursor, nil, nil)
		return input.NewBinding(input.Props{Placeholder: "type here"}, st)
	}()
	n := InputField("", 0, 0, 0, "type here", b, WithStyle(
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

func TestTextWithInstanceKey(t *testing.T) {
	t.Parallel()
	n := Text("hello", WithInstanceKey("greeting"))
	if n.InstanceKey != "greeting" {
		t.Errorf("InstanceKey = %q, want %q", n.InstanceKey, "greeting")
	}
	// Verify the Text field is set directly.
	if n.Text != "hello" {
		t.Errorf("Text = %q, want %q", n.Text, "hello")
	}
	// Check backward compatibility via Actions.
	if got := string(n.Actions["content"]); got != "hello" {
		t.Errorf("Actions[content] = %q, want %q", got, "hello")
	}
}

func TestImageWithInstanceKeyAndSource(t *testing.T) {
	t.Parallel()
	p := image.Props{Source: "icon.svg", Width: 24, Height: 24}
	n := Image(p, WithInstanceKey("my-icon"))
	if n.InstanceKey != "my-icon" {
		t.Errorf("InstanceKey = %q, want %q", n.InstanceKey, "my-icon")
	}
	if n.ImageSource != "icon.svg" {
		t.Errorf("ImageSource = %q, want %q", n.ImageSource, "icon.svg")
	}
	// Check backward compatibility via Actions.
	if got := string(n.Actions["source"]); got != "icon.svg" {
		t.Errorf("Actions[source] = %q, want %q", got, "icon.svg")
	}
}

func TestInputFieldWithInputProps(t *testing.T) {
	t.Parallel()
	props := input.Props{Placeholder: "Type here", MaxLength: 100, Value: "", Name: "search", Required: false}
	text := ""
	cursor := 0
	b := input.NewBinding(props, input.NewState(&text, &cursor, nil, nil))
	n := InputField("", 0, 0, 0, "Type here", b, WithInstanceKey("search-box"))

	if n.InstanceKey != "search-box" {
		t.Errorf("InstanceKey = %q, want %q", n.InstanceKey, "search-box")
	}
	if n.InputProps == nil {
		t.Fatal("InputProps should not be nil")
	}
	if got, ok := n.InputProps.(*input.Props); ok {
		if got.Placeholder != "Type here" {
			t.Errorf("InputProps.Placeholder = %q, want %q", got.Placeholder, "Type here")
		}
		if got.MaxLength != 100 {
			t.Errorf("InputProps.MaxLength = %d, want 100", got.MaxLength)
		}
		if got.Name != "search" {
			t.Errorf("InputProps.Name = %q, want %q", got.Name, "search")
		}
	} else {
		t.Errorf("InputProps type = %T, want *input.Props", n.InputProps)
	}
	// Check backward compatibility via Actions.
	if got := string(n.Actions["placeholder"]); got != "Type here" {
		t.Errorf("Actions[placeholder] = %q, want %q", got, "Type here")
	}
}

func TestNodeWithPayload(t *testing.T) {
	t.Parallel()
	type customPayload struct {
		ID   int
		Data string
	}
	pl := customPayload{ID: 1, Data: "test"}

	n := Text("payload-test", WithPayload(pl))
	if n.Payload == nil {
		t.Fatal("Payload should not be nil")
	}
	got, ok := n.Payload.(customPayload)
	if !ok {
		t.Fatalf("Payload type = %T, want customPayload", n.Payload)
	}
	if got.ID != 1 || got.Data != "test" {
		t.Errorf("Payload = %+v, want {1 test}", got)
	}

	// Also test on Button.
	n2 := Button("go", WithPayload("button-payload"))
	if got, ok := n2.Payload.(string); !ok || got != "button-payload" {
		t.Errorf("Button Payload = %v, want 'button-payload'", n2.Payload)
	}
}

func TestRectWithInstanceKeyAndPayload(t *testing.T) {
	t.Parallel()
	n := Rect(
		WithInstanceKey("tap-area"),
		WithPayload(map[string]int{"index": 3}),
	)
	if n.InstanceKey != "tap-area" {
		t.Errorf("InstanceKey = %q, want %q", n.InstanceKey, "tap-area")
	}
	if n.Payload == nil {
		t.Fatal("Payload should not be nil")
	}
	m, ok := n.Payload.(map[string]int)
	if !ok {
		t.Fatalf("Payload type = %T, want map[string]int", n.Payload)
	}
	if m["index"] != 3 {
		t.Errorf("Payload[index] = %d, want 3", m["index"])
	}
}

func TestInstanceKeyForHelper(t *testing.T) {
	t.Parallel()
	n := Text("key-test", WithInstanceKey("my-key"))
	if got := InstanceKeyFor(n); got != "my-key" {
		t.Errorf("InstanceKeyFor = %q, want %q", got, "my-key")
	}

	// Zero value when not set.
	n2 := Text("no-key")
	if got := InstanceKeyFor(n2); got != "" {
		t.Errorf("InstanceKeyFor without key = %q, want empty", got)
	}
}

func TestPayloadForHelper(t *testing.T) {
	t.Parallel()
	n := Text("payload-test", WithPayload(42))
	if got := PayloadFor(n); got != 42 {
		t.Errorf("PayloadFor = %v, want 42", got)
	}

	// Nil when not set.
	n2 := Text("no-payload")
	if got := PayloadFor(n2); got != nil {
		t.Errorf("PayloadFor without payload = %v, want nil", got)
	}
}

func TestSetInstanceKeyHelper(t *testing.T) {
	t.Parallel()
	n := Text("helper")
	result := SetInstanceKey(n, "set-by-helper")
	if result != n {
		t.Error("SetInstanceKey should return the same node")
	}
	if n.InstanceKey != "set-by-helper" {
		t.Errorf("InstanceKey = %q, want %q", n.InstanceKey, "set-by-helper")
	}
}

func TestSetPayloadHelper(t *testing.T) {
	t.Parallel()
	n := Text("helper")
	result := SetPayload(n, "payload-data")
	if result != n {
		t.Error("SetPayload should return the same node")
	}
	if n.Payload != "payload-data" {
		t.Errorf("Payload = %v, want 'payload-data'", n.Payload)
	}
}

func TestWithHover(t *testing.T) {
	t.Parallel()
	hover := styles.New(
		styles.WithBackground(styles.NewColor(200, 200, 255, 255)),
	)
	n := Text("hover", WithHover(hover))
	if n.HoverStyle == "" {
		t.Fatal("HoverStyle should be set")
	}
	rs, ok := styles.DefaultRegistry().Resolve(n.HoverStyle)
	if !ok {
		t.Fatal("HoverStyle descriptor not found in registry")
	}
	if rs.Background.String() != "rgba(200,200,255,255)" {
		t.Errorf("HoverStyle background = %s, want rgba(200,200,255,255)", rs.Background)
	}
}

func TestWithFocusedStyle(t *testing.T) {
	t.Parallel()
	focus := styles.New(
		styles.WithForeground(styles.NewColor(0, 100, 0, 255)),
		styles.WithSize(100, 30),
	)
	n := Button("focus", WithFocusedStyle(focus))
	if n.FocusedStyle == "" {
		t.Fatal("FocusedStyle should be set")
	}
	rs, ok := styles.DefaultRegistry().Resolve(n.FocusedStyle)
	if !ok {
		t.Fatal("FocusedStyle descriptor not found in registry")
	}
	if rs.Foreground.String() != "rgba(0,100,0,255)" {
		t.Errorf("FocusedStyle foreground = %s, want rgba(0,100,0,255)", rs.Foreground)
	}
}

func TestWithPressedStyle(t *testing.T) {
	t.Parallel()
	pressed := styles.New(
		styles.WithBackground(styles.NewColor(30, 64, 175, 255)),
	)
	n := Button("press", WithPressedStyle(pressed))
	if n.PressedStyle == "" {
		t.Fatal("PressedStyle should be set")
	}
	rs, ok := styles.DefaultRegistry().Resolve(n.PressedStyle)
	if !ok {
		t.Fatal("PressedStyle descriptor not found in registry")
	}
	if rs.Background.String() != "rgba(30,64,175,255)" {
		t.Errorf("PressedStyle background = %s, want rgba(30,64,175,255)", rs.Background)
	}
}

func TestStableStyleIDDifferentiatesVisualFields(t *testing.T) {
	t.Parallel()
	a := Button("a", WithStyle(styles.WithRadius(6)))
	b := Button("b", WithStyle(styles.WithRadius(8)))
	if a.Style == b.Style {
		t.Fatalf("style IDs should differ when radius differs: %q", a.Style)
	}
}

func TestWithValidationErrorStyle(t *testing.T) {
	t.Parallel()
	errStyle := styles.New(
		styles.WithForeground(styles.NewColor(255, 0, 0, 255)),
	)
	n := Rect(WithValidationErrorStyle(errStyle))
	if n.ErrorStyle == "" {
		t.Fatal("ErrorStyle should be set")
	}
	rs, ok := styles.DefaultRegistry().Resolve(n.ErrorStyle)
	if !ok {
		t.Fatal("ErrorStyle descriptor not found in registry")
	}
	if rs.Foreground.String() != "rgba(255,0,0,255)" {
		t.Errorf("ErrorStyle foreground = %s, want rgba(255,0,0,255)", rs.Foreground)
	}
}

func TestWithCursor(t *testing.T) {
	t.Parallel()
	n := Text("point", WithCursor(cursor.Hand))
	if n.CursorShape != cursor.Hand {
		t.Errorf("CursorShape = %v, want %v", n.CursorShape, cursor.Hand)
	}
}

func TestWithCursorDefaultArrow(t *testing.T) {
	t.Parallel()
	n := Text("default")
	if n.CursorShape != cursor.Arrow {
		t.Errorf("CursorShape = %v, want %v (Arrow)", n.CursorShape, cursor.Arrow)
	}
}

func TestWithTabIndex(t *testing.T) {
	t.Parallel()
	n := Button("tab", WithTabIndex(3))
	if n.TabIndex != 3 {
		t.Errorf("TabIndex = %d, want 3", n.TabIndex)
	}
}

func TestWithTabIndexNegativeClamped(t *testing.T) {
	t.Parallel()
	n := Button("neg", WithTabIndex(-1))
	if n.TabIndex != 0 {
		t.Errorf("TabIndex = %d, want 0 (clamped)", n.TabIndex)
	}
}

func TestWithTabIndexDefault(t *testing.T) {
	t.Parallel()
	n := Text("no-tab")
	if n.TabIndex != 0 {
		t.Errorf("TabIndex default = %d, want 0", n.TabIndex)
	}
}

func TestWithShortcut(t *testing.T) {
	t.Parallel()
	n := Button("save", WithShortcut("s", 1, "app:save"))
	key := "shortcut:s:1"
	action, ok := n.EventActions[key]
	if !ok {
		t.Fatalf("EventActions[%q] not found", key)
	}
	if string(action) != "app:save" {
		t.Errorf("EventActions[%q] = %q, want %q", key, action, "app:save")
	}
}

func TestWithShortcutInvalidActionFormat(t *testing.T) {
	var diags []Diagnostic
	SetDiagnosticsHook(func(d Diagnostic) {
		diags = append(diags, d)
	})
	defer SetDiagnosticsHook(nil)

	_ = Button("bad", WithShortcut("x", 2, "no-colon"))

	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}
	if diags[0].Kind != DiagWarning {
		t.Errorf("expected DiagWarning, got %v", diags[0].Kind)
	}
	if diags[0].Option != "WithShortcut" {
		t.Errorf("expected Option=WithShortcut, got %q", diags[0].Option)
	}
}

func TestWithScrollable(t *testing.T) {
	t.Parallel()
	n := Rect(WithScrollable(layout.ScrollVertical))
	if n.ScrollAxis != int(layout.ScrollVertical) {
		t.Errorf("ScrollAxis = %d, want %d", n.ScrollAxis, layout.ScrollVertical)
	}
}

func TestWithScrollableLastWins(t *testing.T) {
	t.Parallel()
	n := Rect(
		WithScrollable(layout.ScrollVertical),
		WithScrollable(layout.ScrollHorizontal),
	)
	if n.ScrollAxis != int(layout.ScrollHorizontal) {
		t.Errorf("ScrollAxis = %d, want %d (last wins)", n.ScrollAxis, layout.ScrollHorizontal)
	}
}

func TestWithScrollableDefault(t *testing.T) {
	t.Parallel()
	n := Text("no-scroll")
	if n.ScrollAxis != 0 {
		t.Errorf("ScrollAxis default = %d, want 0", n.ScrollAxis)
	}
}

func TestWithOnContextMenu(t *testing.T) {
	t.Parallel()
	n := Rect(WithOnContextMenu("app:context"))
	action, ok := n.EventActions["contextmenu"]
	if !ok {
		t.Fatal("EventActions['contextmenu'] not found")
	}
	if string(action) != "app:context" {
		t.Errorf("EventActions['contextmenu'] = %q, want %q", action, "app:context")
	}
}

func TestWithAutoFocus(t *testing.T) {
	t.Parallel()
	n := Button("first", WithAutoFocus())
	if n.NodeStatus&component.StatusFocused == 0 {
		t.Error("expected HasFocus=true with WithAutoFocus")
	}
}

func TestWithAutoFocusDefault(t *testing.T) {
	t.Parallel()
	n := Button("default")
	if n.NodeStatus&component.StatusFocused != 0 {
		t.Error("expected HasFocus=false by default")
	}
}

func TestInputFieldWithAllNewOptions(t *testing.T) {
	t.Parallel()
	b := func() *input.Binding {
		text := "test"
		cursor := 0
		st := input.NewState(&text, &cursor, nil, nil)
		return input.NewBinding(input.Props{Placeholder: "placeholder"}, st)
	}()

	hover := styles.New(styles.WithBackground(styles.NewColor(200, 200, 255, 255)))
	pressed := styles.New(styles.WithBackground(styles.NewColor(30, 64, 175, 255)))
	focus := styles.New(styles.WithForeground(styles.NewColor(0, 100, 0, 255)))
	errStyle := styles.New(styles.WithForeground(styles.NewColor(255, 0, 0, 255)))

	n := InputField("test", 2, 0, 4, "placeholder", b,
		WithHover(hover),
		WithPressedStyle(pressed),
		WithFocusedStyle(focus),
		WithValidationErrorStyle(errStyle),
		WithCursor(cursor.Text),
		WithTabIndex(5),
		WithShortcut("s", 1, "app:save"),
		WithScrollable(layout.ScrollBoth),
		WithOnContextMenu("app:menu"),
	)

	if n.Text != "test" {
		t.Errorf("Text = %q, want %q", n.Text, "test")
	}
	if n.CursorPos != 2 {
		t.Errorf("CursorPos = %d, want 2", n.CursorPos)
	}
	if n.SelectionStart != 0 {
		t.Errorf("SelectionStart = %d, want 0", n.SelectionStart)
	}
	if n.SelectionEnd != 4 {
		t.Errorf("SelectionEnd = %d, want 4", n.SelectionEnd)
	}
	if n.Placeholder != "placeholder" {
		t.Errorf("Placeholder = %q, want %q", n.Placeholder, "placeholder")
	}
	if n.CursorShape != cursor.Text {
		t.Errorf("CursorShape = %v, want %v", n.CursorShape, cursor.Text)
	}
	if n.TabIndex != 5 {
		t.Errorf("TabIndex = %d, want 5", n.TabIndex)
	}
	if n.ScrollAxis != int(layout.ScrollBoth) {
		t.Errorf("ScrollAxis = %d, want %d", n.ScrollAxis, layout.ScrollBoth)
	}
	if n.EventActions == nil {
		t.Fatal("EventActions should not be nil")
	}
	if string(n.EventActions["shortcut:s:1"]) != "app:save" {
		t.Errorf("shortcut action = %q, want %q", n.EventActions["shortcut:s:1"], "app:save")
	}
	if string(n.EventActions["contextmenu"]) != "app:menu" {
		t.Errorf("contextmenu action = %q, want %q", n.EventActions["contextmenu"], "app:menu")
	}
	if n.HoverStyle == "" {
		t.Error("HoverStyle not set")
	}
	if n.PressedStyle == "" {
		t.Error("PressedStyle not set")
	}
	if n.FocusedStyle == "" {
		t.Error("FocusedStyle not set")
	}
	if n.ErrorStyle == "" {
		t.Error("ErrorStyle not set")
	}
}
