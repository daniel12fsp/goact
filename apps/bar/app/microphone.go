package app

import (
	"context"
	"fmt"
	"time"

	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// MicSignals exposes Microphone component signals for testing.
type MicSignals struct {
	Level *signal.Signal[float64]
	Muted *signal.Signal[bool]
	Err   *signal.Signal[bool]
}

// Microphone renders mic volume level and mute state.
// State machine: Error → MutedDisplay → ActiveDisplay.
type Microphone struct {
	signals  MicSignals
	svc      MicService
	interval time.Duration
	text     textMeasurer

	ctx    context.Context
	cancel context.CancelFunc
}

// DefaultMicPollInterval is the default poll cadence (2s per spec).
const DefaultMicPollInterval = 2 * time.Second

// NewMicrophone creates a Microphone. Goroutine starts when Mount is called.
func NewMicrophone(svc MicService, pollInterval time.Duration) *Microphone {
	m := &Microphone{
		svc:      svc,
		interval: pollInterval,
		text:     defaultTextMeasurer,
	}
	m.signals.Level = signal.New(0.0)
	m.signals.Muted = signal.New(false)
	m.signals.Err = signal.New(false)
	if svc != nil {
		level, muted, err := svc.Mic()
		if err == nil {
			m.signals.Level.Set(level)
			m.signals.Muted.Set(muted)
		}
		m.signals.Err.Set(err != nil)
	}
	return m
}

// Signals returns the test harness for signal access.
func (m *Microphone) Signals() MicSignals { return m.signals }

// Mount starts the background mic poll goroutine.
func (m *Microphone) Mount(ctx context.Context) error {
	m.ctx, m.cancel = context.WithCancel(ctx)
	if m.svc != nil {
		go m.poll()
	}
	return nil
}

// Unmount stops the poll goroutine.
func (m *Microphone) Unmount() error {
	if m.cancel != nil {
		m.cancel()
	}
	return nil
}

// Render returns the Microphone render tree per state machine.
func (m *Microphone) Render() *ui.Node {
	level := m.signals.Level.Get()
	muted := m.signals.Muted.Get()
	hasErr := m.signals.Err.Get()

	if hasErr {
		return errorRow(m.text, IconMicActiveSource)
	}

	iconSource := IconMicActiveSource
	textStyle := micTextStyle
	iconStyle := micIconStyle

	if muted || level == 0 {
		textStyle = mutedTextStyle
		iconStyle = ui.Extend(micIconStyle, ui.Foreground(dangerRed))
	}

	label := fmt.Sprintf("%d%%", int(level))
	textNode := ui.Text(label, ui.WithStyle(textStyle), ui.ItemWidth(metricTextWidth(m.text, label)), ui.ItemHeight(16))

	b := ui.Row([]ui.Option{
		ui.WithStyle(micSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemWidth(iconTextSegmentWidth(m.text, label, moduleInnerGap)),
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
	return b
}

// refresh immediately re-reads the current mic state from the service
// and updates signals so the visual responds without waiting for the next poll.
func (m *Microphone) refresh() {
	level, muted, err := m.svc.Mic()
	if err == nil {
		m.signals.Level.Set(level)
		m.signals.Muted.Set(muted)
	}
	m.signals.Err.Set(err != nil)
}

func (m *Microphone) poll() {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()
	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			level, muted, err := m.svc.Mic()
			if err == nil {
				m.signals.Level.Set(level)
				m.signals.Muted.Set(muted)
			}
			m.signals.Err.Set(err != nil)
		}
	}
}
