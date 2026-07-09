package main

import (
	"fmt"
	"os"

	"toolkit/apps/sample/app"
	"toolkit/components"
	"toolkit/flex"
	"toolkit/framework"
	"toolkit/signal"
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

	inputIdle = ui.NewStyle(
		ui.Background(ui.RGBA(15, 23, 42, 235)),
		ui.Foreground(ui.RGB(226, 232, 240)),
		ui.Border(ui.RGBA(100, 116, 139, 165), 1),
		ui.Radius(7),
		ui.Padding(8),
	)
	inputHover = ui.Extend(inputIdle,
		ui.Background(ui.RGBA(30, 41, 59, 245)),
		ui.Foreground(ui.RGB(241, 245, 249)),
		ui.Border(ui.RGBA(148, 163, 184, 190), 1),
	)
	inputFocus = ui.Extend(inputIdle,
		ui.Background(ui.RGBA(15, 23, 42, 250)),
		ui.Foreground(ui.RGB(248, 250, 252)),
		ui.Border(ui.RGB(45, 212, 191), 2),
		ui.Shadow(0, 0, 8, ui.RGBA(45, 212, 191, 70)),
	)
)

// ── App ──

// App is the top-level screen component implementing AppDefinition.
type App struct {
	Count *app.SampleCount
	Text  *signal.Signal[string]
}

// New creates a sample app.
func New() *App {
	return &App{
		Count: app.NewSampleCount(),
		Text:  signal.New(""),
	}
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
				components.InputField(components.InputFieldConfig{
					InstanceKey: "sample:input-field",
					Placeholder: "type here",
					Value:       s.Text.Get(),
					OnTextChanged: func(text string) {
						s.Text.Set(text)
					},
					Style: components.InputFieldStyles{
						Style:   components.StyleFromDescriptor(inputIdle),
						Hover:   components.StyleFromDescriptor(inputHover),
						Focused: components.StyleFromDescriptor(inputFocus),
					},
					ContainerOptions: []ui.Option{
						ui.JustifyContent(flex.JustifyCenter),
						ui.AlignItems(flex.AlignItemsCenter),
						ui.ItemWidth(292),
						ui.ItemHeight(42),
					},
					FieldOptions: []ui.Option{
						ui.ItemWidth(292),
						ui.ItemHeight(38),
					},
				}),
				ui.Text(s.Text.Get(),
					ui.WithStyle(ui.NewStyle(
						ui.Foreground(ui.RGBA(148, 163, 184, 180)),
						ui.FontSize(12),
					)),
				),
			),
		}, ui.WithStyle(cardStyle), ui.ItemWidth(360), ui.ItemHeight(240)),
	)
}

// Close releases resources.
func (s *App) Close() error { return nil }

// main is the process entry point and the only function excluded from the
// unit coverage target: the usage branch calls os.Exit and the success
// branch calls framework.Main, whose Launch blocks on a platform display.
// All other sample-app logic is covered to 100%.
func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: sample")
		os.Exit(2)
	}
	framework.Main(New(), nil)
}
