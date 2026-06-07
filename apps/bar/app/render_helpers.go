package app

import (
	"toolkit/styles"
	"toolkit/ui"
)

// errorRow returns a shared error display: red icon + "ERR" label.
func errorRow(iconSource string) *ui.Node {
	return ui.Row(
		ui.WithStyle(segmentBaseStyle),
		ui.AlignItems(ui.AlignCenter),
		ui.JustifyContent(ui.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemWidth(cpuSegmentWidth),
		ui.ItemHeight(barSegmentHeight),
		ui.Image(iconSource, ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
		ui.Text("ERR", ui.WithStyle(errTextStyle), ui.ItemHeight(16)),
	)
}

// metricRow builds a standard non-interactive metric segment:
// icon + text, with the given styles and widths.
func metricRow(iconSource, label string,
	segStyle, iconStyle, textStyle styles.Descriptor,
	segWidth, valueWidth float64, instanceKey string,
) *ui.Node {
	return ui.Row(
		ui.WithStyle(segStyle),
		ui.AlignItems(ui.AlignCenter),
		ui.JustifyContent(ui.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemWidth(segWidth),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey(ui.InstanceKey(instanceKey)),
		ui.Image(iconSource, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey(ui.InstanceKey(instanceKey+"-icon"))),
		ui.Text(label, ui.WithStyle(textStyle), ui.ItemWidth(valueWidth), ui.ItemHeight(16)),
	)
}

// metricRowWithStyles is like metricRow but allows overriding icon and text styles separately.
func metricRowWithStyles(iconSource, label string,
	segStyle, iconStyle, textStyle styles.Descriptor,
	segWidth, valueWidth float64, instanceKey string,
) *ui.Node {
	return ui.Row(
		ui.WithStyle(segStyle),
		ui.AlignItems(ui.AlignCenter),
		ui.JustifyContent(ui.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemWidth(segWidth),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey(ui.InstanceKey(instanceKey)),
		ui.Image(iconSource, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey(ui.InstanceKey(instanceKey+"-icon"))),
		ui.Text(label, ui.WithStyle(textStyle), ui.ItemWidth(valueWidth), ui.ItemHeight(16)),
	)
}
