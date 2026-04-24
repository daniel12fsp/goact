package components

import (
	"context"
	"testing"
	"time"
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
	if rt.Root == nil || rt.Root.Text != "abc|" {
		t.Fatalf("rendered text = %q, want abc|", rt.Root.Text)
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
	if rt.Root.Style.Background.R != 0xff || rt.Root.Style.Background.G != 0xff || rt.Root.Style.Background.B != 0xff || rt.Root.Style.Background.A != 0xff {
		t.Fatalf("unexpected background color: %+v", *rt.Root.Style.Background)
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
	if rt.Root.Text != "pqrstuvwxyz|" {
		t.Fatalf("rendered text = %q, want pqrstuvwxyz|", rt.Root.Text)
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
