package app

import (
	"strconv"

	"toolkit/core"
	"toolkit/signal"
	"toolkit/ui"
)

// ── Styles ──

var (
	cardStyle = ui.NewStyle(
		ui.Background(ui.RGB(30, 41, 59)),
		ui.Gradient(ui.RGB(51, 65, 85), ui.RGB(24, 34, 50)),
		ui.Border(ui.RGB(100, 116, 139), 1),
		ui.Radius(8),
		ui.Shadow(0, 10, 18, ui.RGBA(0, 0, 0, 96)),
		ui.Padding(12),
	)

	_ = ui.NewStyle(
		ui.Background(ui.RGB(15, 23, 42)),
		ui.Gradient(ui.RGB(30, 41, 59), ui.RGB(15, 23, 42)),
		ui.Border(ui.RGB(148, 163, 184), 1),
		ui.Radius(8),
		ui.Padding(8),
	)

	counterDisplay = ui.NewStyle(
		ui.Background(ui.RGB(2, 6, 23)),
		ui.Foreground(ui.RGB(226, 232, 240)),
		ui.Border(ui.RGB(148, 163, 184), 1),
		ui.Radius(7),
		ui.FontSize(18),
		ui.Bold,
	)

	_ = ui.NewStyle(
		ui.Background(ui.RGB(45, 55, 72)),
	)

	inputIdle = ui.NewStyle(
		ui.Background(ui.RGB(15, 23, 42)),
		ui.Foreground(ui.RGB(226, 232, 240)),
		ui.Border(ui.RGB(100, 116, 139), 1),
		ui.Radius(7),
		ui.Padding(8),
	)
	inputHover = ui.Extend(inputIdle,
		ui.Background(ui.RGB(30, 41, 59)),
		ui.Foreground(ui.RGB(241, 245, 249)),
		ui.Border(ui.RGB(148, 163, 184), 1),
	)
	inputFocus = ui.Extend(inputIdle,
		ui.Background(ui.RGB(15, 23, 42)),
		ui.Foreground(ui.RGB(248, 250, 252)),
		ui.Border(ui.RGB(45, 212, 191), 2),
		ui.Shadow(0, 0, 8, ui.RGBA(45, 212, 191, 70)),
	)

	btnIdle = ui.NewStyle(
		ui.Background(ui.RGB(37, 99, 235)),
		ui.Foreground(ui.RGB(248, 250, 252)),
		ui.Gradient(ui.RGB(59, 130, 246), ui.RGB(29, 78, 216)),
		ui.Border(ui.RGB(147, 197, 253), 1),
		ui.Radius(7),
		ui.Shadow(0, 3, 7, ui.RGBA(0, 0, 0, 70)),
		ui.Padding(7),
		ui.Bold,
	)
	btnHover = ui.Extend(btnIdle,
		ui.Gradient(ui.RGB(96, 165, 250), ui.RGB(37, 99, 235)),
		ui.Border(ui.RGB(191, 219, 254), 1),
	)
	btnActive = ui.Extend(btnIdle,
		ui.Gradient(ui.RGB(30, 64, 175), ui.RGB(30, 58, 138)),
		ui.Shadow(0, 1, 2, ui.RGBA(0, 0, 0, 90)),
	)
	btnMinus = ui.Extend(btnIdle,
		ui.Gradient(ui.RGB(71, 85, 105), ui.RGB(51, 65, 85)),
		ui.Border(ui.RGB(148, 163, 184), 1),
	)
)

// ── SampleScreen ──

// SampleScreen is the top-level screen component.
type SampleScreen struct {
	count *SampleCount
	input *SampleInput
}

// NewSampleScreen creates a new sample screen.
func NewSampleScreen() *SampleScreen {
	return &SampleScreen{
		count: NewSampleCount(),
		input: NewSampleInput("type here"),
	}
}

// NodeIdentity returns the instance key for event routing.
func (s *SampleScreen) NodeIdentity() string { return "sample-screen" }

// HandleEvent implements core.Target for event dispatch.
func (s *SampleScreen) HandleEvent(evt core.Event) {}

// OnEvent delegates events to children.
func (s *SampleScreen) OnEvent(evt core.Event) {
	s.count.OnEvent(evt)
	s.input.OnEvent(evt)
}

// Count returns the SampleCount child for testing.
func (s *SampleScreen) Count() *SampleCount { return s.count }

// Input returns the SampleInput child for testing.
func (s *SampleScreen) Input() *SampleInput { return s.input }

// Render returns the screen's render tree.
func (s *SampleScreen) Render(props any) *ui.Node {
	return ui.Col(
		ui.JustifyContent(ui.JustifyCenter),
		ui.AlignItems(ui.AlignCenter),
		ui.View([]any{
			ui.Col(
				ui.JustifyContent(ui.JustifyCenter),
				ui.AlignItems(ui.AlignCenter),
				ui.Gap(16),
				s.count,
				s.input,
			),
		}, ui.WithStyle(cardStyle), ui.ItemWidth(360), ui.ItemHeight(178)),
	)
}

// ── SampleCount ──

// SampleCountProps holds props for SampleCount.
type SampleCountProps struct{}

// SampleCount is a stateful counter component.
type SampleCount struct {
	count *signal.Signal[int]
}

// NewSampleCount creates a counter starting at zero.
func NewSampleCount() *SampleCount {
	return &SampleCount{
		count: signal.New("count", 0),
	}
}

// NodeIdentity returns the instance key for status propagation.
func (c *SampleCount) NodeIdentity() string { return "sample-count" }

// Render returns the counter's render tree.
func (c *SampleCount) Render(props any) *ui.Node {
	n := c.count.Get()
	countStr := strconv.Itoa(n)

	return ui.Row(
		ui.JustifyContent(ui.JustifyCenter),
		ui.AlignItems(ui.AlignCenter),
		ui.Gap(12),
		ui.Button("-1",
			ui.WithStyle(btnMinus),
			ui.WithHover(btnHover),
			ui.WithPressed(btnActive),
			ui.OnClick(func() { c.count.Set(n - 1) }),
			ui.ItemWidth(62),
			ui.ItemHeight(32),
		),
		ui.View([]any{
			ui.Text(countStr,
				ui.WithStyle(ui.Extend(counterDisplay, ui.Background(ui.RGBA(0, 0, 0, 0)), ui.Foreground(ui.RGB(226, 232, 240)))),
			),
		}, ui.WithStyle(counterDisplay), ui.ItemWidth(72), ui.ItemHeight(32)),
		ui.Button("+1",
			ui.WithStyle(btnIdle),
			ui.WithHover(btnHover),
			ui.WithPressed(btnActive),
			ui.OnClick(func() { c.count.Set(n + 1) }),
			ui.ItemWidth(62),
			ui.ItemHeight(32),
		),
	)
}

// HandleEvent implements core.Target for event dispatch.
func (c *SampleCount) HandleEvent(evt core.Event) { c.OnEvent(evt) }

// OnEvent handles click events.
func (c *SampleCount) OnEvent(evt core.Event) {
	// Clicks are handled via closures in the render tree.
	// This method exists for core.Target compatibility.
}

// CountSignal returns the count signal for testing.
func (c *SampleCount) CountSignal() *signal.Signal[int] {
	return c.count
}

// ── SampleInput ──

// SampleInputProps holds props for SampleInput.
type SampleInputProps struct {
	Placeholder string
}

// SampleInput is a stateful text input component.
type SampleInput struct {
	props    SampleInputProps
	text     string
	cursor   int
	selStart int
	selEnd   int
	label    *signal.Signal[string]
}

// NewSampleInput creates a text input with the given placeholder.
func NewSampleInput(placeholder string) *SampleInput {
	return &SampleInput{
		props: SampleInputProps{Placeholder: placeholder},
		label: signal.New("input.label", ""),
	}
}

// NodeIdentity returns the instance key.
func (s *SampleInput) NodeIdentity() string { return "sample-input" }

// Render returns the input's render tree.
func (s *SampleInput) Render(props any) *ui.Node {
	return ui.Col(
		ui.JustifyContent(ui.JustifyCenter),
		ui.AlignItems(ui.AlignCenter),
		ui.InputField(s.text, s.cursor, s.selStart, s.selEnd, s.props.Placeholder,
			ui.WithStyle(inputIdle),
			ui.WithHover(inputHover),
			ui.WithFocused(inputFocus),
			ui.OnChange(func(text string) { s.label.Set(text) }),
			ui.WithCursor(1), // text cursor
			ui.ItemWidth(292),
			ui.ItemHeight(38),
		),
	)
}

// HandleEvent implements core.Target for event dispatch.
func (s *SampleInput) HandleEvent(evt core.Event) { s.OnEvent(evt) }

// OnEvent handles change events.
func (s *SampleInput) OnEvent(evt core.Event) {
	// Text changes are handled via closures in the render tree.
}

// Binding returns nil for focus routing compatibility.
func (s *SampleInput) Binding() any { return nil }

// InputBinding returns the input binding reference for focus routing.
func (s *SampleInput) InputBinding() any { return s }

// LabelSignal returns the label signal for testing.
func (s *SampleInput) LabelSignal() *signal.Signal[string] {
	return s.label
}
