package components

import (
	"toolkit/core"
	"toolkit/cursor"
	"toolkit/styles"
	"toolkit/ui"
)

// ButtonStyles customizes button visual states. Nil fields use defaults.
type ButtonStyles struct {
	Style        *Style
	Hover        *Style
	Pressed      *Style
	Focused      *Style
	FocusVisible *Style
	Error        *Style
}

// ButtonConfig describes a reusable button component.
type ButtonConfig struct {
	Label       string
	InstanceKey ui.InstanceKey
	OnClick     func()
	Style       ButtonStyles
	TabIndex    int
	AutoFocus   bool
	Primary     bool
	TextAlign   int

	Options []ui.Option
}

// Button renders a reusable button with default visual states.
func Button(cfg ButtonConfig) *ui.Node {
	resolvedStyles := resolveButtonStyles(cfg.Style, cfg.Primary)
	opts := append([]ui.Option{}, cfg.Options...)
	opts = append(opts,
		ui.WithStyle(resolvedStyles.Style),
		ui.WithHover(resolvedStyles.Hover),
		ui.WithPressed(resolvedStyles.Pressed),
		ui.WithFocused(resolvedStyles.Focused),
		ui.WithFocusVisible(resolvedStyles.FocusVisible),
		ui.WithError(resolvedStyles.Error),
		ui.WithCursor(cursor.Hand),
		ui.OnClick(cfg.OnClick),
		ui.WithInstanceKey(cfg.InstanceKey),
		ui.WithTabIndex(cfg.TabIndex),
		ui.TextAlign(cfg.TextAlign),
	)
	if cfg.AutoFocus {
		opts = append(opts, ui.WithAutoFocus())
	}
	if cfg.TextAlign == 0 {
		opts = append(opts, ui.TextAlign(int(core.InputAlignCenter)))
	}
	return ui.Button(cfg.Label, opts...)
}

type resolvedButtonStyles struct {
	Style        styles.Descriptor
	Hover        styles.Descriptor
	Pressed      styles.Descriptor
	Focused      styles.Descriptor
	FocusVisible styles.Descriptor
	Error        styles.Descriptor
}

func resolveButtonStyles(custom ButtonStyles, primary bool) resolvedButtonStyles {
	defaults := defaultButtonStyles(primary)
	return resolvedButtonStyles{
		Style:        resolveStyle(defaults.Style, custom.Style),
		Hover:        resolveStyle(defaults.Hover, custom.Hover),
		Pressed:      resolveStyle(defaults.Pressed, custom.Pressed),
		Focused:      resolveStyle(defaults.Focused, custom.Focused),
		FocusVisible: resolveStyle(defaults.FocusVisible, custom.FocusVisible),
		Error:        resolveStyle(defaults.Error, custom.Error),
	}
}

func defaultButtonStyles(primary bool) resolvedButtonStyles {
	baseBg := ui.RGB(37, 99, 235)
	hoverBg := ui.RGB(59, 130, 246)
	pressedBg := ui.RGB(30, 64, 175)
	if primary {
		baseBg = ui.RGB(22, 163, 74)
		hoverBg = ui.RGB(34, 197, 94)
		pressedBg = ui.RGB(21, 128, 61)
	}
	base := ui.NewStyle(
		ui.Background(baseBg),
		ui.Foreground(ui.RGB(248, 250, 252)),
		ui.Border(ui.RGBA(147, 197, 253, 150), 1),
		ui.Radius(6),
		ui.Padding(6),
		ui.FontSize(12),
	)
	hover := ui.Extend(base,
		ui.Background(hoverBg),
		ui.Border(ui.RGBA(191, 219, 254, 180), 1),
	)
	pressed := ui.Extend(base,
		ui.Background(pressedBg),
		ui.Shadow(0, 1, 2, ui.RGBA(0, 0, 0, 90)),
	)
	focused := ui.Extend(base,
		ui.Border(ui.RGB(45, 212, 191), 2),
	)
	errorStyle := ui.Extend(base,
		ui.Border(ui.RGB(239, 68, 68), 2),
	)
	return resolvedButtonStyles{
		Style:        base,
		Hover:        hover,
		Pressed:      pressed,
		Focused:      focused,
		FocusVisible: focused,
		Error:        errorStyle,
	}
}
