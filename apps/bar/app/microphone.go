package app

import (
	"fmt"

	"toolkit/apps/bar/app/services"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// Microphone renders mic volume level and mute state.
// svc is retained for click/scroll handlers (ToggleMic, AdjustMic, LaunchMixer).
type Microphone struct {
	Level *signal.Signal[float64]
	Muted *signal.Signal[bool]
	Err   *signal.Signal[bool]
	svc   services.MicService

	lastLevel, lastMuted, lastErr int
	cached                        *ui.Node
}

// NewMicrophone creates a Microphone component.
func NewMicrophone(svc services.MicService) *Microphone {
	return &Microphone{
		Level: signal.New(0.0),
		Muted: signal.New(false),
		Err:   signal.New(false),
		svc:   svc,
	}
}

// Render returns the Microphone render tree per state machine.
func (m *Microphone) Render(_ interface{}) *ui.Node {
	if m.Level.Generation() == m.lastLevel && m.Muted.Generation() == m.lastMuted && m.Err.Generation() == m.lastErr && m.cached != nil {
		return m.cached
	}
	m.lastLevel = m.Level.Generation()
	m.lastMuted = m.Muted.Generation()
	m.lastErr = m.Err.Generation()

	level := m.Level.Get()
	muted := m.Muted.Get()
	hasErr := m.Err.Get()

	if hasErr {
		m.cached = errorRow("microphone-active.svg")
		return m.cached
	}

	iconSource := "microphone-active.svg"
	textStyle := micTextStyle
	iconStyle := micIconStyle

	if muted || level == 0 {
		textStyle = mutedTextStyle
		iconStyle = ui.Extend(micIconStyle, ui.Foreground(dangerRed))
	}

	label := fmt.Sprintf("%d%%", int(level))
	textNode := ui.Text(label, ui.WithStyle(textStyle), ui.ItemHeight(16))

	m.cached = ui.Row([]ui.Option{
		ui.WithStyle(micSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:mic"),
		ui.OnClick(func() {
			if m.svc == nil {
				return
			}
			m.svc.ToggleMic()
			m.svc.LaunchMixer()
			m.refresh()
		}),
		ui.OnScrollUp(func() {
			if m.svc == nil {
				return
			}
			m.svc.AdjustMic(+5)
			m.refresh()
		}),
		ui.OnScrollDown(func() {
			if m.svc == nil {
				return
			}
			m.svc.AdjustMic(-5)
			m.refresh()
		}),
	},
		ui.Image(iconSource, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey("bar:mic-icon")),
		textNode,
	)
	return m.cached
}

// refresh immediately re-reads the current mic state from the service
// and updates signals so the visual responds without waiting for the next poll.
func (m *Microphone) refresh() {
	if m.svc == nil {
		return
	}
	level, muted, err := m.svc.Mic()
	if err == nil {
		m.Level.Set(level)
		m.Muted.Set(muted)
	}
	m.Err.Set(err != nil)
}
