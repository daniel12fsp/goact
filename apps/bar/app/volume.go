package app

import (
	"fmt"

	"toolkit/apps/bar/app/services"
	"toolkit/flex"
	"toolkit/signal"
	"toolkit/ui"
)

// Volume renders volume level from signals.
// svc is retained for click/scroll handlers (ToggleMute, AdjustVolume, LaunchMixer).
type Volume struct {
	Level *signal.Signal[float64]
	Muted *signal.Signal[bool]
	Err   *signal.Signal[bool]
	svc   services.VolumeService

	lastLevel, lastMuted, lastErr int
	cached                        *ui.Node
}

// NewVolume creates a Volume component.
func NewVolume(svc services.VolumeService) *Volume {
	return &Volume{
		Level: signal.New(0.0),
		Muted: signal.New(false),
		Err:   signal.New(false),
		svc:   svc,
	}
}

// Render returns the volume render tree per state machine.
func (v *Volume) Render(_ interface{}) *ui.Node {
	if v.Level.Generation() == v.lastLevel && v.Muted.Generation() == v.lastMuted && v.Err.Generation() == v.lastErr && v.cached != nil {
		return v.cached
	}
	v.lastLevel = v.Level.Generation()
	v.lastMuted = v.Muted.Generation()
	v.lastErr = v.Err.Generation()

	level := v.Level.Get()
	muted := v.Muted.Get()
	hasErr := v.Err.Get()

	if hasErr {
		v.cached = errorRow("volume-muted.svg")
		return v.cached
	}

	iconSource := iconForLevel(level, muted)
	label := fmt.Sprintf("%d%%", int(level))
	textStyle := volumeTextStyle
	iconStyle := volumeIconStyle

	if muted || level == 0 {
		textStyle = mutedTextStyle
		iconStyle = ui.Extend(volumeIconStyle, ui.Foreground(dangerRed))
	}

	textNode := ui.Text(label, ui.WithStyle(textStyle), ui.ItemHeight(16))

	v.cached = ui.Row([]ui.Option{
		ui.WithStyle(volumeSegmentStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey("bar:volume"),
		ui.OnClick(func() {
			if v.svc != nil {
				v.svc.ToggleMute()
				v.svc.LaunchMixer()
				v.refresh()
			}
		}),
		ui.OnScrollUp(func() {
			if v.svc != nil {
				v.svc.AdjustVolume(+5)
				v.refresh()
			}
		}),
		ui.OnScrollDown(func() {
			if v.svc != nil {
				v.svc.AdjustVolume(-5)
				v.refresh()
			}
		}),
	},
		ui.Image(iconSource, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey("bar:volume-icon")),
		textNode,
	)
	return v.cached
}

// refresh immediately re-reads the current volume state from the service
// and updates signals so the visual responds without waiting for the next poll.
func (v *Volume) refresh() {
	if v.svc == nil {
		return
	}
	level, muted, err := v.svc.Volume()
	if err == nil {
		v.Level.Set(level)
		v.Muted.Set(muted)
	}
	v.Err.Set(err != nil)
}

func iconForLevel(level float64, muted bool) string {
	if muted || level == 0 {
		return "volume-muted.svg"
	}
	switch {
	case level < 30:
		return "volume-low.svg"
	case level < 70:
		return "volume-medium.svg"
	default:
		return "volume-high.svg"
	}
}
