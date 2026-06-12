package app

import (
	"toolkit/flex"
	"toolkit/styles"
	"toolkit/ui"
)

// errorRow returns a shared error display: red icon + "ERR" label.
func errorRow(iconSource string) *ui.Node {
	label := "ERR"
	return ui.Row([]ui.Option{
		ui.WithStyle(segmentBaseStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemHeight(barSegmentHeight),
	},
		ui.Image(iconSource, ui.WithStyle(ui.NewStyle(ui.Foreground(dangerRed))), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize)),
		ui.Text(label, ui.WithStyle(errTextStyle), ui.ItemHeight(16)),
	)
}

// metricRow builds a standard non-interactive metric segment: icon + text.
func metricRow(iconSource, label string,
	segStyle, iconStyle, textStyle styles.Descriptor,
	instanceKey string,
) *ui.Node {
	return metricRowWithStyles(iconSource, label,
		segStyle, iconStyle, textStyle,
		instanceKey)
}

// metricRowWithStyles is like metricRow but allows overriding icon and text styles separately.
func metricRowWithStyles(iconSource, label string,
	segStyle, iconStyle, textStyle styles.Descriptor,
	instanceKey string,
) *ui.Node {
	return ui.Row([]ui.Option{
		ui.WithStyle(segStyle),
		ui.AlignItems(flex.AlignItemsCenter),
		ui.JustifyContent(flex.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey(ui.InstanceKey(instanceKey)),
	},
		ui.Image(iconSource, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey(ui.InstanceKey(instanceKey+"-icon"))),
		ui.Text(label, ui.WithStyle(textStyle), ui.ItemHeight(16)),
	)
}
