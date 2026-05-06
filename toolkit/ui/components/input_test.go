package components

import (
	"context"
	"errors"
	"testing"
	"time"
)

const (
	keySymArrowLeft  uint32 = 65361
	keySymArrowRight uint32 = 65363
)

func TestInput_KeyPressTriggersOnInput(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"onInput": func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})

	if !handled {
		t.Fatal("expected handled=true")
	}
	if changed != "a" {
		t.Fatalf("changed = %q, want a", changed)
	}
}

func TestInput_OnChangeFiresOnBlurAfterEdit(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"onChange": func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape})

	if changed != "a" {
		t.Fatalf("changed = %q, want a", changed)
	}
}

func TestInput_OnChangeDoesNotFireWithoutEdit(t *testing.T) {
	called := false
	c := NewInputComponent(map[string]any{
		"onChange": func(string) { called = true },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape})

	if called {
		t.Fatal("expected onChange not called")
	}
}

func TestInput_EnterTriggersOnSubmit(t *testing.T) {
	submitted := ""
	c := NewInputComponent(map[string]any{
		"value":    "firefox",
		"onSubmit": func(v string) { submitted = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter})

	if !handled {
		t.Fatal("expected enter handled")
	}
	if submitted != "firefox" {
		t.Fatalf("submitted = %q, want firefox", submitted)
	}
}

func TestInput_DisabledIgnoresKeyboardAndSubmit(t *testing.T) {
	called := false
	c := NewInputComponent(map[string]any{
		"disabled": true,
		"onSubmit": func(string) { called = true },
	})

	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnter})
	if handled {
		t.Fatal("expected handled=false for disabled input")
	}
	if called {
		t.Fatal("expected submit callback not called")
	}
}

func TestInput_CtrlASelectAll(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"value":   "hello",
		"onInput": func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlA})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'})

	if changed != "x" {
		t.Fatalf("changed = %q, want x", changed)
	}
}

func TestInput_ReadOnlyBlocksMutation(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"value":    "hello",
		"readOnly": true,
		"onInput":  func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	handled := c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'x'})

	if !handled {
		t.Fatal("expected key handled for readOnly input")
	}
	if changed != "" {
		t.Fatalf("changed = %q, want empty", changed)
	}
	if got := c.props.Value; got != "hello" {
		t.Fatalf("value = %q, want hello", got)
	}
}

func TestInput_NumberTypeRejectsLetters(t *testing.T) {
	changed := ""
	c := NewInputComponent(map[string]any{
		"type":    "number",
		"onInput": func(v string) { changed = v },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: '1'})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})

	if changed != "1" {
		t.Fatalf("changed = %q, want 1", changed)
	}
}

func TestInput_DefaultValueUsedWhenNoValue(t *testing.T) {
	c := NewInputComponent(map[string]any{"defaultValue": "seed"})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil || rt.Root.Text != "seed" {
		t.Fatalf("rendered text = %q, want seed", rt.Root.Text)
	}
}

func TestInput_RenderShowsCursorWhenFocused(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abc"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abc" {
		t.Fatalf("rendered text = %q, want abc", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 3 {
		t.Fatalf("caret = %d, want 3", *rt.Root.CaretIndex)
	}
}

func TestInput_RenderAppliesDefaultBorderStyle(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abc"})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Style.BorderWidth != 1 {
		t.Fatalf("border width = %d, want 1", rt.Root.Style.BorderWidth)
	}
	if rt.Root.Style.BorderColor == nil {
		t.Fatal("expected default border color")
	}
	if rt.Root.Style.Background == nil {
		t.Fatal("expected default background color")
	}
	if rt.Root.Style.Background.R != 0x00 || rt.Root.Style.Background.G != 0x00 || rt.Root.Style.Background.B != 0x00 || rt.Root.Style.Background.A != 0xff {
		t.Fatalf("unexpected background color: %+v", *rt.Root.Style.Background)
	}
	if rt.Root.Style.Color == nil {
		t.Fatal("expected default text color")
	}
	if rt.Root.Style.Color.R != 0xff || rt.Root.Style.Color.G != 0xff || rt.Root.Style.Color.B != 0xff || rt.Root.Style.Color.A != 0xff {
		t.Fatalf("unexpected text color: %+v", *rt.Root.Style.Color)
	}
	if rt.Root.Style.Width != 100 {
		t.Fatalf("width = %d, want 100", rt.Root.Style.Width)
	}
}

func TestInput_RenderAllowsBorderStyleOverride(t *testing.T) {
	c := NewInputComponent(map[string]any{
		"value": "abc",
		"style": map[string]any{
			"borderWidth": 3,
			"borderColor": "#ff0000",
			"background":  "#00ff00",
			"width":       180,
		},
	})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Style.BorderWidth != 3 {
		t.Fatalf("border width = %d, want 3", rt.Root.Style.BorderWidth)
	}
	if rt.Root.Style.BorderColor == nil {
		t.Fatal("expected border color")
	}
	if rt.Root.Style.BorderColor.R != 0xff || rt.Root.Style.BorderColor.G != 0x00 || rt.Root.Style.BorderColor.B != 0x00 || rt.Root.Style.BorderColor.A != 0xff {
		t.Fatalf("unexpected border color: %+v", *rt.Root.Style.BorderColor)
	}
	if rt.Root.Style.Background == nil {
		t.Fatal("expected background color")
	}
	if rt.Root.Style.Background.R != 0x00 || rt.Root.Style.Background.G != 0xff || rt.Root.Style.Background.B != 0x00 || rt.Root.Style.Background.A != 0xff {
		t.Fatalf("unexpected background color: %+v", *rt.Root.Style.Background)
	}
	if rt.Root.Style.Width != 180 {
		t.Fatalf("width = %d, want 180", rt.Root.Style.Width)
	}
}

func TestInput_RenderLongTextKeepsFixedWidthViewport(t *testing.T) {
	c := NewInputComponent(map[string]any{
		"value": "abcdefghijklmnopqrstuvwxyz",
		"style": map[string]any{"width": 100},
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Style.Width != 100 {
		t.Fatalf("width = %d, want 100", rt.Root.Style.Width)
	}
	if rt.Root.Text != "opqrstuvwxyz" {
		t.Fatalf("rendered text = %q, want opqrstuvwxyz", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 12 {
		t.Fatalf("caret = %d, want 12", *rt.Root.CaretIndex)
	}
}

func TestInput_ClickSetsFocusAndEscapeBlurs(t *testing.T) {
	focused := false
	blurred := false
	c := NewInputComponent(map[string]any{
		"onFocus": func() { focused = true },
		"onBlur":  func() { blurred = true },
	})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	if !focused {
		t.Fatal("expected focus callback")
	}

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEscape})
	if !blurred {
		t.Fatal("expected blur callback")
	}
}

func TestInput_HoverCallbackFires(t *testing.T) {
	hoverCalls := 0
	last := false
	c := NewInputComponent(map[string]any{
		"onHover": func(v bool) {
			hoverCalls++
			last = v
		},
	})

	handled := c.Handle(context.Background(), Event{Type: EventMotion})
	if !handled {
		t.Fatal("expected motion handled")
	}
	if hoverCalls != 1 {
		t.Fatalf("hoverCalls = %d, want 1", hoverCalls)
	}
	if !last {
		t.Fatal("expected hover callback with true")
	}
}

func TestInput_ClickHandlerFocusesComponent(t *testing.T) {
	c := NewInputComponent(map[string]any{})
	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil || !rt.Root.Interactive || rt.Root.EventPayload == "" {
		t.Fatal("expected interactive render node with payload")
	}

	InvokeClickHandler(rt.Root.EventPayload)

	handled := false
	for i := 0; i < 20; i++ {
		handled = c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'a'})
		if handled {
			break
		}
		time.Sleep(1 * time.Millisecond)
	}
	if !handled {
		t.Fatal("expected keypress handled after click focus")
	}
}

func TestInputPropsFromMap_ParsesAliasesAndNumericValue(t *testing.T) {
	ip := inputPropsFromMap(map[string]any{
		"value":        42,
		"defaultValue": 7,
		"name":         "age",
		"type":         "number",
		"isDisabled":   true,
		"isReadOnly":   true,
		"isRequired":   true,
		"isInvalid":    true,
		"loading":      true,
	})

	if ip.Value != "42" {
		t.Fatalf("value = %q, want 42", ip.Value)
	}
	if ip.DefaultValue != "7" {
		t.Fatalf("defaultValue = %q, want 7", ip.DefaultValue)
	}
	if ip.Name != "age" || ip.Type != "number" {
		t.Fatalf("name/type = %q/%q, want age/number", ip.Name, ip.Type)
	}
	if !ip.Disabled || !ip.ReadOnly || !ip.Required || !ip.Invalid || !ip.Loading {
		t.Fatal("expected all parsed boolean flags to be true")
	}
}

func TestInput_CaretMovesAndInsertsAtCursor(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'X'})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abXcd" {
		t.Fatalf("rendered text = %q, want abXcd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 3 {
		t.Fatalf("caret = %d, want 3", *rt.Root.CaretIndex)
	}
}

func TestInput_BackspaceDeletesBeforeCaret(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymBackSpace})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "acd" {
		t.Fatalf("rendered text = %q, want acd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 1 {
		t.Fatalf("caret = %d, want 1", *rt.Root.CaretIndex)
	}
}

func TestInput_DeleteDeletesAfterCaret(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymDelete})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abd" {
		t.Fatalf("rendered text = %q, want abd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 2 {
		t.Fatalf("caret = %d, want 2", *rt.Root.CaretIndex)
	}
}

func TestInput_ArrowRightMovesCaretForward(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "ab"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowRight})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "ab" {
		t.Fatalf("rendered text = %q, want ab", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 1 {
		t.Fatalf("caret = %d, want 1", *rt.Root.CaretIndex)
	}
}

func TestInput_HomeMovesCaretToStart(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymHome})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abcd" {
		t.Fatalf("rendered text = %q, want abcd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 0 {
		t.Fatalf("caret = %d, want 0", *rt.Root.CaretIndex)
	}
}

func TestInput_EndMovesCaretToEnd(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "abcd"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymHome})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymEnd})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "abcd" {
		t.Fatalf("rendered text = %q, want abcd", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 4 {
		t.Fatalf("caret = %d, want 4", *rt.Root.CaretIndex)
	}
}

func TestInput_ShiftArrowSelectsAndTypingReplacesSelection(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: 'X'})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "helX" {
		t.Fatalf("rendered text = %q, want helX", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 4 {
		t.Fatalf("caret = %d, want 4", *rt.Root.CaretIndex)
	}
}

func TestInput_RenderHighlightsSelectionLikeHTML(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Type != RenderNodeContainer {
		t.Fatalf("root type = %d, want container", rt.Root.Type)
	}
	if rt.Root.Style.Background == nil {
		t.Fatal("expected input background on selection container")
	}
	if rt.Root.Style.BorderWidth != 1 {
		t.Fatalf("expected input border on selection container, got %d", rt.Root.Style.BorderWidth)
	}
	if len(rt.Root.Children) != 1 {
		t.Fatalf("children = %d, want 1 wrapper", len(rt.Root.Children))
	}
	inline := rt.Root.Children[0]
	if inline.Style.Background != nil {
		t.Fatal("expected inline wrapper without block background")
	}
	if len(inline.Children) != 2 {
		t.Fatalf("inline children = %d, want 2", len(inline.Children))
	}
	if inline.Children[0].Text != "hel" {
		t.Fatalf("prefix text = %q, want hel", inline.Children[0].Text)
	}
	selected := inline.Children[1]
	if selected.Text != "lo" {
		t.Fatalf("selected text = %q, want lo", selected.Text)
	}
	if selected.Style.Background == nil {
		t.Fatal("expected selection background")
	}
}

func TestInput_RenderSelection_StretchesInlineSegmentsToAvoidHeightJumps(t *testing.T) {
	c := NewInputComponent(map[string]any{"value": "hello"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Type != RenderNodeContainer {
		t.Fatalf("root type = %d, want container", rt.Root.Type)
	}
	if rt.Root.Style.Direction != "row" {
		t.Fatalf("root direction = %q, want row", rt.Root.Style.Direction)
	}
	if rt.Root.Style.Align != "stretch" {
		t.Fatalf("root align = %q, want stretch", rt.Root.Style.Align)
	}

	inline := rt.Root.Children[0]
	if inline == nil || inline.Type != RenderNodeContainer {
		t.Fatal("expected inline container")
	}
	if inline.Style.Direction != "row" {
		t.Fatalf("inline direction = %q, want row", inline.Style.Direction)
	}
	if inline.Style.Align != "stretch" {
		t.Fatalf("inline align = %q, want stretch", inline.Style.Align)
	}
}

func TestInput_CtrlCAndCtrlVPastesClipboard(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()
	clipboardImpl = &fakeClipboardProvider{getErr: errors.New("unavailable")}

	c := NewInputComponent(map[string]any{"value": "hello"})

	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlC})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "lohello" {
		t.Fatalf("rendered text = %q, want lohello", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 2 {
		t.Fatalf("caret = %d, want 2", *rt.Root.CaretIndex)
	}
}

func TestInput_ClipboardUsesSystemProvider(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()

	fake := &fakeClipboardProvider{getText: "SYS"}
	clipboardImpl = fake

	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlC})

	if fake.setText != "lo" {
		t.Fatalf("copied text = %q, want lo", fake.setText)
	}

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlA})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "SYS" {
		t.Fatalf("rendered text = %q, want SYS", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 3 {
		t.Fatalf("caret = %d, want 3", *rt.Root.CaretIndex)
	}
}

func TestInput_ClipboardFallsBackWhenSystemUnavailable(t *testing.T) {
	old := clipboardImpl
	defer func() { clipboardImpl = old }()

	clipboardImpl = &fakeClipboardProvider{setErr: errors.New("no system clipboard"), getErr: errors.New("no system clipboard")}

	c := NewInputComponent(map[string]any{"value": "hello"})
	c.Handle(context.Background(), Event{Type: EventButtonPress})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymShiftArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlC})

	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: keySymArrowLeft})
	c.Handle(context.Background(), Event{Type: EventKeyPress, KeySym: KeySymCtrlV})

	rt, err := c.Render(context.Background())
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if rt.Root == nil {
		t.Fatal("expected render root")
	}
	if rt.Root.Text != "lohello" {
		t.Fatalf("rendered text = %q, want lohello", rt.Root.Text)
	}
	if rt.Root.CaretIndex == nil {
		t.Fatal("expected caret index")
	}
	if *rt.Root.CaretIndex != 2 {
		t.Fatalf("caret = %d, want 2", *rt.Root.CaretIndex)
	}
}

type fakeClipboardProvider struct {
	setText string
	getText string
	setErr  error
	getErr  error
}

func (f *fakeClipboardProvider) Set(text string) error {
	f.setText = text
	return f.setErr
}

func (f *fakeClipboardProvider) Get() (string, error) {
	if f.getErr != nil {
		return "", f.getErr
	}
	return f.getText, nil
}
