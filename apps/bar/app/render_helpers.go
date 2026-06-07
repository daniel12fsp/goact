package app

import (
	"math"
	"unicode/utf8"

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

const (
	metricTextAdvancePX      = 7
	metricSegmentInlineInset = 8
)

// metricRow builds a standard non-interactive metric segment:
// icon + text, sizing the text and segment from content so long storage labels
// stay inside the pill border instead of painting through it.
func metricRow(iconSource, label string,
	segStyle, iconStyle, textStyle styles.Descriptor,
	segWidth, valueWidth float64, instanceKey string,
) *ui.Node {
	return metricRowWithStyles(iconSource, label,
		segStyle, iconStyle, textStyle,
		segWidth, valueWidth, instanceKey)
}

// metricRowWithStyles is like metricRow but allows overriding icon and text styles separately.
func metricRowWithStyles(iconSource, label string,
	segStyle, iconStyle, textStyle styles.Descriptor,
	segWidth, valueWidth float64, instanceKey string,
) *ui.Node {
	fitValueWidth := metricValueWidth(label, valueWidth)
	fitSegmentWidth := metricSegmentWidth(segWidth, fitValueWidth)
	return ui.Row(
		ui.WithStyle(segStyle),
		ui.AlignItems(ui.AlignCenter),
		ui.JustifyContent(ui.JustifyCenter),
		ui.Gap(moduleInnerGap),
		ui.ItemWidth(fitSegmentWidth),
		ui.ItemHeight(barSegmentHeight),
		ui.WithInstanceKey(ui.InstanceKey(instanceKey)),
		ui.Image(iconSource, ui.WithStyle(iconStyle), ui.ItemWidth(barIconSize), ui.ItemHeight(barIconSize), ui.WithInstanceKey(ui.InstanceKey(instanceKey+"-icon"))),
		ui.Text(label, ui.WithStyle(textStyle), ui.ItemWidth(fitValueWidth), ui.ItemHeight(16)),
	)
}

func metricValueWidth(label string, fallback float64) float64 {
	contentWidth := float64(utf8.RuneCountInString(label) * metricTextAdvancePX)
	return math.Max(fallback, contentWidth)
}

func metricSegmentWidth(fallback, valueWidth float64) float64 {
	contentWidth := barIconSize + moduleInnerGap + valueWidth + metricSegmentInlineInset
	return math.Max(fallback, contentWidth)
}
