package app

import (
	"strconv"

	"toolkit/components"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// ── Shared styles ──

var (
	btnIdle = ui.NewStyle(
		ui.Background(ui.RGB(37, 99, 235)),
		ui.Foreground(ui.RGB(248, 250, 252)),
		ui.Gradient(ui.RGB(59, 130, 246), ui.RGB(29, 78, 216)),
		ui.Border(ui.RGBA(147, 197, 253, 150), 1),
		ui.Radius(7),
		ui.Shadow(0, 3, 7, ui.RGBA(0, 0, 0, 70)),
		ui.Padding(7),
		ui.Bold,
	)
	btnHover  = ui.Extend(btnIdle, ui.Gradient(ui.RGB(96, 165, 250), ui.RGB(37, 99, 235)), ui.Border(ui.RGBA(191, 219, 254, 180), 1))
	btnActive = ui.Extend(btnIdle, ui.Gradient(ui.RGB(30, 64, 175), ui.RGB(30, 58, 138)), ui.Shadow(0, 1, 2, ui.RGBA(0, 0, 0, 90)))
	btnMinus  = ui.Extend(btnIdle, ui.Gradient(ui.RGB(71, 85, 105), ui.RGB(51, 65, 85)), ui.Border(ui.RGBA(148, 163, 184, 150), 1))

	counterPanel = ui.NewStyle(
		ui.Background(ui.RGBA(15, 23, 42, 210)),
		ui.Gradient(ui.RGBA(30, 41, 59, 240), ui.RGBA(15, 23, 42, 240)),
		ui.Border(ui.RGBA(148, 163, 184, 88), 1),
		ui.Radius(8),
		ui.Padding(8),
	)
	counterDisplay = ui.NewStyle(
		ui.Background(ui.RGBA(2, 6, 23, 230)),
		ui.Foreground(ui.RGB(226, 232, 240)),
		ui.Border(ui.RGBA(148, 163, 184, 80), 1),
		ui.Radius(7),
		ui.FontSize(18),
		ui.Bold,
	)
)

// ── SampleCount ──

// SampleCount is a stateful counter component.
type SampleCount struct {
	Count *signal.Signal[int]
}

// NewSampleCount creates a counter starting at zero.
func NewSampleCount() *SampleCount {
	return &SampleCount{Count: signal.New(0)}
}

// Render returns the counter's render tree.
func (c *SampleCount) Render(_ interface{}) *ui.Node {
	n := c.Count.Get()
	countStr := strconv.Itoa(n)

	return ui.Row([]ui.Option{
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(12),
		ui.WithStyle(counterPanel),
		ui.ItemWidth(292),
		ui.ItemHeight(48),
	},
		components.Button(components.ButtonConfig{
			Label:       "-1",
			InstanceKey: "sample:decrement-button",
			OnClick:     func() { c.Count.Set(n - 1) },
			Style: components.ButtonStyles{
				Style:   components.StyleFromDescriptor(btnMinus),
				Hover:   components.StyleFromDescriptor(btnHover),
				Pressed: components.StyleFromDescriptor(btnActive),
			},
			Options: []ui.Option{
				ui.ItemWidth(62),
				ui.ItemHeight(32),
			},
		}),
		ui.View([]ui.NodeChild{
			ui.Text(countStr,
				ui.WithStyle(ui.Extend(counterDisplay, ui.Background(ui.RGBA(0, 0, 0, 0)), ui.Foreground(ui.RGB(226, 232, 240)))),
			),
		}, ui.WithStyle(counterDisplay), ui.ItemWidth(72), ui.ItemHeight(32)),
		components.Button(components.ButtonConfig{
			Label:       "+1",
			InstanceKey: "sample:increment-button",
			OnClick:     func() { c.Count.Set(n + 1) },
			Style: components.ButtonStyles{
				Style:   components.StyleFromDescriptor(btnIdle),
				Hover:   components.StyleFromDescriptor(btnHover),
				Pressed: components.StyleFromDescriptor(btnActive),
			},
			Options: []ui.Option{
				ui.ItemWidth(62),
				ui.ItemHeight(32),
			},
		}),
	)
}
