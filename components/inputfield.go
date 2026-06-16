package components

import (
	"toolkit/cursor"
	"toolkit/input"
	"toolkit/render"
	"toolkit/styles"
	"toolkit/ui"
)

// InputFieldStyles customizes input visual states. Nil fields use defaults.
type InputFieldStyles struct {
	Style        *Style
	Hover        *Style
	Focused      *Style
	FocusVisible *Style
	Error        *Style
}

// InputFieldConfig describes a reusable single-line text input.
type InputFieldConfig struct {
	InstanceKey   ui.InstanceKey
	Placeholder   string
	Value         string
	OnTextChanged func(string)
	OnKeyDown     func(render.Event)
	AutoFocus     bool
	Style         InputFieldStyles

	ContainerOptions []ui.Option
	FieldOptions     []ui.Option
}

// InputField renders a reusable text input with binding managed by registry.
func InputField(cfg InputFieldConfig) *ui.Node {
	if cfg.InstanceKey == "" {
		cfg.InstanceKey = "input-field"
	}
	resolvedStyles := resolveInputFieldStyles(cfg.Style)

	b := input.GetOrCreateBinding(string(cfg.InstanceKey), input.Props{
		Placeholder: cfg.Placeholder,
	})
	// Sync Value to binding text when it differs. Only set when the binding
	// is empty or Value changed externally, to avoid resetting cursor on
	// every render.
	if cfg.Value != "" && b.Text() != cfg.Value {
		b.SetText(cfg.Value)
	}
	b.OnTextChanged(func(_, newText string) {
		if cfg.OnTextChanged != nil {
			cfg.OnTextChanged(newText)
		}
	})

	text := b.State.Text()
	cursorPos := b.State.Cursor()
	selStart := b.State.SelectionStart()
	selEnd := b.State.SelectionEnd()

	containerOpts := append([]ui.Option{}, cfg.ContainerOptions...)
	containerOpts = append(containerOpts, ui.WithInstanceKey(cfg.InstanceKey))
	if cfg.OnKeyDown != nil {
		containerOpts = append(containerOpts, ui.OnKeyDown(cfg.OnKeyDown))
	}

	fieldOpts := append([]ui.Option{}, cfg.FieldOptions...)
	fieldOpts = append(fieldOpts,
		ui.WithStyle(resolvedStyles.Style),
		ui.WithHover(resolvedStyles.Hover),
		ui.WithFocused(resolvedStyles.Focused),
		ui.WithFocusVisible(resolvedStyles.FocusVisible),
		ui.WithError(resolvedStyles.Error),
		ui.WithInputBinding(b),
		ui.WithCursor(cursor.Text),
		ui.WithInstanceKey(cfg.InstanceKey),
	)

	if cfg.AutoFocus {
		fieldOpts = append(fieldOpts, ui.WithAutoFocus())
	}

	return ui.Col(containerOpts,
		ui.InputField(text, cursorPos, selStart, selEnd, cfg.Placeholder, fieldOpts...),
	)
}

type resolvedInputFieldStyles struct {
	Style        styles.Descriptor
	Hover        styles.Descriptor
	Focused      styles.Descriptor
	FocusVisible styles.Descriptor
	Error        styles.Descriptor
}

func resolveInputFieldStyles(custom InputFieldStyles) resolvedInputFieldStyles {
	defaults := defaultInputFieldStyles()
	return resolvedInputFieldStyles{
		Style:        resolveStyle(defaults.Style, custom.Style),
		Hover:        resolveStyle(defaults.Hover, custom.Hover),
		Focused:      resolveStyle(defaults.Focused, custom.Focused),
		FocusVisible: resolveStyle(defaults.FocusVisible, custom.FocusVisible),
		Error:        resolveStyle(defaults.Error, custom.Error),
	}
}

func defaultInputFieldStyles() resolvedInputFieldStyles {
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
	return resolvedInputFieldStyles{
		Style:        base,
		Hover:        hover,
		Focused:      focused,
		FocusVisible: focused,
		Error:        ui.Extend(base, ui.Border(ui.RGB(239, 68, 68), 2)),
	}
}
