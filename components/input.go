package components

import (
	"unicode/utf8"

	"toolkit/core"
	"toolkit/cursor"
	textinput "toolkit/input"
	"toolkit/render"
	"toolkit/styles"
	"toolkit/ui"
)

// InputEventType names component-level input events using HTML-like names.
type InputEventType string

const (
	InputEventInput  InputEventType = "input"
	InputEventChange InputEventType = "change"
	InputEventSubmit InputEventType = "submit"
	InputEventFocus  InputEventType = "focus"
	InputEventBlur   InputEventType = "blur"
)

// InputEvent is emitted by Input.HandleEvent or queued during render handlers.
type InputEvent struct {
	Type  InputEventType
	Value string
}

// InputStyles customizes input visual states. Nil fields use defaults.
type InputStyles struct {
	Style        *Style
	Hover        *Style
	Focused      *Style
	FocusVisible *Style
	Error        *Style
}

// InputConfig describes a reusable single-line text input.
type InputConfig struct {
	InstanceKey ui.InstanceKey
	Placeholder string
	Value       string
	MaxLength   int
	Name        string
	Required    bool
	Disabled    bool
	ReadOnly    bool
	AutoFocus   bool
	TabIndex    int
	Alignment   textinput.Alignment
	Validate    func(string) error

	Style InputStyles

	ContainerOptions []ui.Option
	FieldOptions     []ui.Option
	OnKeyDown        ui.EventHandler
}

// Input is a reusable, stateful, single-line text input component.
type Input struct {
	Binding *textinput.Binding

	cfg          InputConfig
	text         string
	cursor       int
	selStart     int
	selEnd       int
	scrollOffset int
	events       []InputEvent
}

// NewInput creates a reusable text input with component-owned UI state.
func NewInput(cfg InputConfig) *Input {
	if cfg.InstanceKey == "" {
		cfg.InstanceKey = "input"
	}
	w := &Input{cfg: cfg, text: cfg.Value}
	w.cursor = utf8.RuneCountInString(w.text)
	w.selStart = w.cursor
	w.selEnd = w.cursor
	props := textinput.Props{
		Placeholder: cfg.Placeholder,
		MaxLength:   cfg.MaxLength,
		Value:       cfg.Value,
		Name:        cfg.Name,
		Required:    cfg.Required,
		Disabled:    cfg.Disabled,
		ReadOnly:    cfg.ReadOnly,
		Alignment:   cfg.Alignment,
		Validate:    cfg.Validate,
	}
	w.Binding = textinput.NewBinding(props, textinput.NewStateWithScrollOffset(&w.text, &w.cursor, &w.selStart, &w.selEnd, &w.scrollOffset))
	w.Binding.OnTextChanged(func(_, newText string) {
		w.queue(InputEvent{Type: InputEventInput, Value: newText})
	})
	return w
}

// Value returns the current input value.
func (w *Input) Value() string {
	if w == nil || w.Binding == nil {
		return ""
	}
	return w.Binding.Text()
}

// SetValue replaces the current input value.
func (w *Input) SetValue(value string) {
	if w == nil || w.Binding == nil {
		return
	}
	w.Binding.SetText(value)
}

// DrainEvents returns queued component events and clears the queue.
func (w *Input) DrainEvents() []InputEvent {
	if w == nil || len(w.events) == 0 {
		return nil
	}
	events := append([]InputEvent(nil), w.events...)
	w.events = nil
	return events
}

// HandleEvent records high-level events derived from a raw render event.
func (w *Input) HandleEvent(event render.Event) []InputEvent {
	if w == nil {
		return nil
	}
	ce, ok := event.(core.Event)
	if !ok {
		return nil
	}
	before := len(w.events)
	switch ce.Type {
	case core.EventKeyDown:
		data, ok := ce.Data.(core.KeyEventData)
		if ok && data.Key == "Enter" {
			w.queue(InputEvent{Type: InputEventSubmit, Value: w.Value()})
		}
	case core.EventFocus:
		w.queue(InputEvent{Type: InputEventFocus, Value: w.Value()})
	case core.EventBlur:
		w.queue(InputEvent{Type: InputEventBlur, Value: w.Value()})
	default:
	}
	return append([]InputEvent(nil), w.events[before:]...)
}

// Render returns the input render tree.
func (w *Input) Render(_ interface{}) *ui.Node {
	if w == nil || w.Binding == nil {
		return nil
	}
	resolvedStyles := resolveInputStyles(w.cfg.Style)

	containerOpts := append([]ui.Option{}, w.cfg.ContainerOptions...)
	containerOpts = append(containerOpts,
		ui.WithInstanceKey(w.cfg.InstanceKey),
		ui.OnKeyDown(func(evt render.Event) {
			w.HandleEvent(evt)
			if w.cfg.OnKeyDown != nil {
				w.cfg.OnKeyDown(evt)
			}
		}),
		ui.OnFocus(func(evt render.Event) { w.HandleEvent(evt) }),
		ui.OnBlur(func(evt render.Event) { w.HandleEvent(evt) }),
	)

	fieldOpts := append([]ui.Option{}, w.cfg.FieldOptions...)
	fieldOpts = append(fieldOpts,
		ui.WithStyle(resolvedStyles.Style),
		ui.WithHover(resolvedStyles.Hover),
		ui.WithFocused(resolvedStyles.Focused),
		ui.WithFocusVisible(resolvedStyles.FocusVisible),
		ui.WithError(resolvedStyles.Error),
		ui.WithInputBinding(w.Binding),
		ui.OnChange(func(event render.Event) { w.queue(InputEvent{Type: InputEventChange, Value: w.Value()}) }),
		ui.WithCursor(cursor.Text),
		ui.WithInstanceKey(w.cfg.InstanceKey),
	)
	if w.cfg.AutoFocus {
		fieldOpts = append(fieldOpts, ui.WithAutoFocus())
	}
	fieldOpts = append(fieldOpts, ui.WithTabIndex(w.cfg.TabIndex))

	return ui.Col(containerOpts,
		ui.InputField(w.text, w.cursor, w.selStart, w.selEnd, w.Binding.Props.Placeholder, fieldOpts...),
	)
}

func (w *Input) queue(event InputEvent) {
	w.events = append(w.events, event)
}

type resolvedInputStyles struct {
	Style        styles.Descriptor
	Hover        styles.Descriptor
	Focused      styles.Descriptor
	FocusVisible styles.Descriptor
	Error        styles.Descriptor
}

func resolveInputStyles(custom InputStyles) resolvedInputStyles {
	defaults := defaultInputStyles()
	return resolvedInputStyles{
		Style:        resolveStyle(defaults.Style, custom.Style),
		Hover:        resolveStyle(defaults.Hover, custom.Hover),
		Focused:      resolveStyle(defaults.Focused, custom.Focused),
		FocusVisible: resolveStyle(defaults.FocusVisible, custom.FocusVisible),
		Error:        resolveStyle(defaults.Error, custom.Error),
	}
}

func defaultInputStyles() resolvedInputStyles {
	base := ui.NewStyle(
		ui.Background(ui.RGBA(15, 23, 42, 235)),
		ui.Foreground(ui.RGB(226, 232, 240)),
		ui.Border(ui.RGBA(100, 116, 139, 165), 1),
		ui.Radius(6),
		ui.Padding(6),
	)
	hover := ui.Extend(base,
		ui.Background(ui.RGBA(30, 41, 59, 245)),
		ui.Foreground(ui.RGB(241, 245, 249)),
	)
	focused := ui.Extend(base,
		ui.Foreground(ui.RGB(248, 250, 252)),
		ui.Border(ui.RGB(45, 212, 191), 2),
		ui.Shadow(0, 0, 8, ui.RGBA(45, 212, 191, 70)),
	)
	errorStyle := ui.Extend(base,
		ui.Border(ui.RGB(239, 68, 68), 2),
	)
	return resolvedInputStyles{
		Style:        base,
		Hover:        hover,
		Focused:      focused,
		FocusVisible: focused,
		Error:        errorStyle,
	}
}

var _ ui.Component = (*Input)(nil)
