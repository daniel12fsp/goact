package app

import (
	"toolkit/flex"
	"toolkit/styles"
	"toolkit/ui"
)

// errorRow returns a shared error display: red icon + "ERR" label.
func errorRow(text textMeasurer, iconSource string) *ui.Node {
	label := "ERR"
	return ui.Row([]ui.Option{
		ui.WithStyle(segmentBaseStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemWidth(iconTextSegmentWidth(text, label, moduleInnerGap)),
		ui.ItemHeight(barSegmentHeight),
	},
		ui.Image(iconSource, ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
		ui.Text(label, ui.WithStyle(errTextStyle), ui.ItemWidth(metricTextWidth(text, label)), ui.ItemHeight(16)),
	)
}

// metricRow builds a standard non-interactive metric segment:
// icon + text, sizing the text and segment from content so long storage labels
// stay inside the pill border instead of painting through it.
func metricRow(text textMeasurer, iconSource, label string,
	segStyle, iconStyle, textStyle styles.Descriptor,
	instanceKey string,
) *ui.Node {
	return metricRowWithStyles(text, iconSource, label,
		segStyle, iconStyle, textStyle,
		instanceKey)
}

// metricRowWithStyles is like metricRow but allows overriding icon and text styles separately.
func metricRowWithStyles(text textMeasurer, iconSource, label string,
	segStyle, iconStyle, textStyle styles.Descriptor,
	instanceKey string,
) *ui.Node {
	fitValueWidth := metricTextWidth(text, label)
	fitSegmentWidth := iconTextSegmentWidth(text, label, moduleInnerGap)
	return ui.Row([]ui.Option{
		ui.WithStyle(segStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemWidth(fitSegmentWidth),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey(ui.InstanceKey(instanceKey)),
	},
		ui.Image(iconSource, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey(ui.InstanceKey(instanceKey+"-icon"))),
		ui.Text(label, ui.WithStyle(textStyle), ui.ItemWidth(fitValueWidth), ui.ItemHeight(16)),
	)
}

func metricTextWidth(text textMeasurer, label string) float64 {
	if text == nil {
		text = defaultTextMeasurer
	}
	return text.TextWidth(label)
}

func iconTextSegmentWidth(text textMeasurer, label string, gap float64) float64 {
	return barIconSize + gap + metricTextWidth(text, label) + rightSegmentHorizontalPadding*2
}

func textSegmentWidth(text textMeasurer, label string) float64 {
	return metricTextWidth(text, label) + rightSegmentHorizontalPadding*2
}
