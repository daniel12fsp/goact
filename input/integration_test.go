package input_test

import (
	"testing"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/input"
	"toolkit/layout"
	"toolkit/render"
)

// simpleClipboard implements core.Clipboard with a single string value.
type simpleClipboard struct {
	data string
	err  error
}

func (fc *simpleClipboard) Read(mime string) (string, error) {
	if fc.err != nil {
		return "", fc.err
	}
	return fc.data, nil
}

func (fc *simpleClipboard) Write(mime, data string) error {
	if fc.err != nil {
		return fc.err
	}
	fc.data = data
	return nil
}

// recorder implements core.Target and records events.
type recorder struct {
	events []core.Event
}

func (r *recorder) HandleEvent(e core.Event) {
	r.events = append(r.events, e)
}

func (r *recorder) NodeIdentity() string { return "test-recorder" }

func TestIntegration_RealBindingCopy(t *testing.T) {
	t.Parallel()
	p := core.NewEventPipeline()
	fc := &simpleClipboard{}
	p.SetClipboard(fc)

	text := "hello world"
	cursor := 11
	selStart := 0
	selEnd := 5
	s := input.NewState(&text, &cursor, &selStart, &selEnd)
	b := input.NewBinding(input.Props{}, s)

	rec := &recorder{}
	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]core.HitResult{{Target: render.InstanceKey(rec.NodeIdentity()), Region: region}})
	p.FocusManager().Focus(render.InstanceKey(rec.NodeIdentity()))

	// Press Ctrl, then C.
	p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft, Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))
	handled := p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: 'c', Key: "c", Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))

	if !handled {
		t.Error("Ctrl+C should be handled with real input.Binding")
	}
	if fc.data != "hello" {
		t.Errorf("clipboard data = %q, want %q", fc.data, "hello")
	}
}

func TestIntegration_RealBindingPaste(t *testing.T) {
	t.Parallel()
	p := core.NewEventPipeline()
	fc := &simpleClipboard{data: "pasted!"}
	p.SetClipboard(fc)

	text := "hello "
	cursor := 6
	selStart := 0
	selEnd := 0
	s := input.NewState(&text, &cursor, &selStart, &selEnd)
	b := input.NewBinding(input.Props{}, s)

	rec := &recorder{}
	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]core.HitResult{{Target: render.InstanceKey(rec.NodeIdentity()), Region: region}})
	p.FocusManager().Focus(render.InstanceKey(rec.NodeIdentity()))

	p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft, Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))
	handled := p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: 'v', Key: "v", Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))

	if !handled {
		t.Error("Ctrl+V should be handled with real input.Binding")
	}
	if text != "hello pasted!" {
		t.Errorf("text = %q, want %q", text, "hello pasted!")
	}
	if cursor != 13 {
		t.Errorf("cursor = %d, want 13", cursor)
	}
}

func TestIntegration_RealBindingCut(t *testing.T) {
	t.Parallel()
	p := core.NewEventPipeline()
	fc := &simpleClipboard{}
	p.SetClipboard(fc)

	text := "hello world"
	cursor := 11
	selStart := 6
	selEnd := 11
	s := input.NewState(&text, &cursor, &selStart, &selEnd)
	b := input.NewBinding(input.Props{}, s)

	rec := &recorder{}
	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]core.HitResult{{Target: render.InstanceKey(rec.NodeIdentity()), Region: region}})
	p.FocusManager().Focus(render.InstanceKey(rec.NodeIdentity()))

	p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft, Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))
	handled := p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: 'x', Key: "x", Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))

	if !handled {
		t.Error("Ctrl+X should be handled with real input.Binding")
	}
	if fc.data != "world" {
		t.Errorf("clipboard data = %q, want %q", fc.data, "world")
	}
	if text != "hello " {
		t.Errorf("text = %q, want %q", text, "hello ")
	}
	if cursor != 6 {
		t.Errorf("cursor = %d, want 6", cursor)
	}
}

func TestIntegration_RealBindingPasteReadOnlyNoop(t *testing.T) {
	t.Parallel()
	p := core.NewEventPipeline()
	fc := &simpleClipboard{data: "should not appear"}
	p.SetClipboard(fc)

	text := "original"
	cursor := 8
	selStart := 0
	selEnd := 0
	s := input.NewState(&text, &cursor, &selStart, &selEnd)
	b := input.NewBinding(input.Props{ReadOnly: true}, s)

	rec := &recorder{}
	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]core.HitResult{{Target: render.InstanceKey(rec.NodeIdentity()), Region: region}})
	p.FocusManager().Focus(render.InstanceKey(rec.NodeIdentity()))

	p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft, Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))
	handled := p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: 'v', Key: "v", Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))

	if !handled {
		t.Error("Ctrl+V on ReadOnly should still be handled (shortcut recognized)")
	}
	if text != "original" {
		t.Errorf("text = %q, want %q (ReadOnly should prevent paste)", text, "original")
	}
}

func TestIntegration_RealBindingCopyNoSelectionNoop(t *testing.T) {
	t.Parallel()
	p := core.NewEventPipeline()
	fc := &simpleClipboard{}
	p.SetClipboard(fc)

	text := "hello"
	cursor := 3
	selStart := 0
	selEnd := 0
	s := input.NewState(&text, &cursor, &selStart, &selEnd)
	b := input.NewBinding(input.Props{}, s)

	rec := &recorder{}
	region := layout.HitRegion{
		Rect:         flex.Rect{X: 0, Y: 0, Width: 200, Height: 30},
		Action:       "input",
		Z:            1,
		InputBinding: b,
	}
	p.UpdateTree([]core.HitResult{{Target: render.InstanceKey(rec.NodeIdentity()), Region: region}})
	p.FocusManager().Focus(render.InstanceKey(rec.NodeIdentity()))

	p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Key: core.KeyControlLeft, Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))
	handled := p.Process([]core.Event{{Type: core.EventKeyDown, Data: core.KeyEventData{Rune: 'c', Key: "c", Source: "test"}}}, render.InstanceKey(rec.NodeIdentity()))

	if !handled {
		t.Error("Ctrl+C should be handled even without selection")
	}
	if fc.data != "" {
		t.Errorf("clipboard data = %q, want empty (no selection)", fc.data)
	}
}
