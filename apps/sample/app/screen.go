package app

import (
	"strings"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/layout"
	"toolkit/ui"
)

// ── Styles ──

var (
	screenStyle = ui.NewStyle(
		ui.Background(ui.RGB(45, 55, 72)),
	)

	cardStyle = ui.NewStyle(
		ui.Background(ui.RGBA(30, 41, 59, 242)),
		ui.Gradient(ui.RGBA(51, 65, 85, 246), ui.RGBA(24, 34, 50, 246)),
		ui.Border(ui.RGBA(100, 116, 139, 180), 1),
		ui.Radius(8),
		ui.Shadow(0, 10, 18, ui.RGBA(0, 0, 0, 96)),
		ui.Padding(12),
	)

	iconMicStyle = ui.NewStyle(
		ui.Foreground(ui.RGB(166, 227, 161)),
	)
)

// ── SampleScreen ──

// SampleScreen is the top-level screen component implementing AppDefinition.
type SampleScreen struct {
	count *SampleCount
	input *SampleInput
}

// DefaultSize returns "640px" x "480px".
func (s *SampleScreen) DefaultSize() (string, string) { return "640px", "480px" }

// NewSampleScreen creates a new sample screen.
func NewSampleScreen() *SampleScreen {
	return &SampleScreen{
		count: NewSampleCount(),
		input: NewSampleInput("type here"),
	}
}

// NodeIdentity returns the instance key for event routing.
func (s *SampleScreen) NodeIdentity() string { return "sample-screen" }

// Render returns the current UI node tree for the given viewport.
func (s *SampleScreen) Render(vp flex.Rect) *ui.Node {
	return ui.Col(
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.WithStyle(screenStyle),
		ui.View([]any{
			ui.Col(
				ui.JustifyContent(flex.JustifyCenter),
				ui.AlignItems(flex.AlignItemsCenter),
				ui.Gap(16),
				ui.Image(IconMicActiveSource, ui.WithStyle(iconMicStyle), ui.ItemWidth(16), ui.ItemHeight(16), ui.WithInstanceKey("sample:mic-icon")),
				s.count,
				s.input,
			),
		}, ui.WithStyle(cardStyle), ui.ItemWidth(360), ui.ItemHeight(210)),
	)
}

// HandleEvent implements core.Target for event dispatch.
func (s *SampleScreen) HandleEvent(evt core.Event) {
	if evt.Type == core.EventClick {
		if action, ok := evt.Data.(string); ok && strings.HasPrefix(action, "ui-handler-") {
			if fn := ui.LookupHandler(action); fn != nil {
				fn()
				return
			}
		}
	}
	s.count.HandleEvent(evt)
	s.input.HandleEvent(evt)
}

// TargetForRegion maps hit regions back to the component that owns their state.
func (s *SampleScreen) TargetForRegion(r layout.HitRegion) core.Target {
	if r.InputBinding != nil && r.InputBinding == s.input.Binding() {
		return s.input
	}
	return s
}

// Close releases resources.
func (s *SampleScreen) Close() error { return nil }

// Count returns the SampleCount child for testing.
func (s *SampleScreen) Count() *SampleCount { return s.count }

// Input returns the SampleInput child for testing.
func (s *SampleScreen) Input() *SampleInput { return s.input }
