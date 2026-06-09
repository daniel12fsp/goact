package app

import (
	"strconv"

	"toolkit/core"
	"toolkit/cursor"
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
	count *signal.Signal[int]
}

// NewSampleCount creates a counter starting at zero.
func NewSampleCount() *SampleCount {
	return &SampleCount{count: signal.New(0)}
}

// NodeIdentity returns the instance key for status propagation.
func (c *SampleCount) NodeIdentity() string { return "sample-count" }

// Render returns the counter's render tree.
func (c *SampleCount) Render(props any) *ui.Node {
	n := c.count.Get()
	countStr := strconv.Itoa(n)

	return ui.Row(
		ui.JustifyContent(flex.JustifyCenter),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.Gap(12),
		ui.WithStyle(counterPanel),
		ui.ItemWidth(292),
		ui.ItemHeight(48),
		ui.Button("-1",
			ui.WithStyle(btnMinus),
			ui.WithHover(btnHover),
			ui.WithPressed(btnActive),
			ui.WithCursor(cursor.Hand),
			ui.WithInstanceKey("sample:decrement-button"),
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
			ui.WithCursor(cursor.Hand),
			ui.WithInstanceKey("sample:increment-button"),
			ui.OnClick(func() { c.count.Set(n + 1) }),
			ui.ItemWidth(62),
			ui.ItemHeight(32),
		),
	)
}

// HandleEvent handles events (delegated from screen).
func (c *SampleCount) HandleEvent(evt core.Event) {}

// CountSignal returns the count signal for testing.
func (c *SampleCount) CountSignal() *signal.Signal[int] {
	return c.count
}
