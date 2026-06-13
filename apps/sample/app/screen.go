package app

import (
	"toolkit/flex"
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

// ── App ──

// Config configures the sample app.
type Config struct{}

// DefaultConfig returns the default sample app configuration.
func DefaultConfig() Config { return Config{} }

// App is the top-level screen component implementing AppDefinition.
type App struct {
	Count *SampleCount
	Input *SampleInput
}

// New creates a sample app.
func New(Config) (*App, error) {
	return &App{
		Count: NewSampleCount(),
		Input: NewSampleInput("type here"),
	}, nil
}

// DefaultSize returns "640px" x "480px".
func (s *App) DefaultSize() (string, string) { return "640px", "480px" }

// AssetDir returns the sample app icon directory.
func (s *App) AssetDir() string { return "apps/sample/assets/icons" }

// NodeIdentity returns the instance key for event routing.
func (s *App) NodeIdentity() string { return "sample-screen" }

// Render returns the current UI node tree for the given viewport.
func (s *App) Render(vp flex.Rect) *ui.Node {
	return ui.Col([]ui.Option{
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.WithStyle(screenStyle),
	},
		ui.View([]ui.NodeChild{
			ui.Col([]ui.Option{
				ui.JustifyContent(flex.JustifyCenter),
				ui.AlignItems(flex.AlignItemsCenter),
				ui.Gap(16),
			},
				ui.Image("microphone-active.svg", ui.WithStyle(iconMicStyle), ui.ItemWidth(16), ui.ItemHeight(16), ui.WithInstanceKey("sample:mic-icon")),
				ui.Child(s.Count),
				ui.Child(s.Input),
			),
		}, ui.WithStyle(cardStyle), ui.ItemWidth(360), ui.ItemHeight(210)),
	)
}

// Close releases resources.
func (s *App) Close() error { return nil }
