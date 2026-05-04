// Package demo provides the demo application.
package demo

import (
	dsl "ui_toolkit/dsl"
	uicomponent "ui_toolkit/ui/components"
)

func toElementSpec(el dsl.Element) uicomponent.ElementSpec {
	out := uicomponent.ElementSpec{Type: el.Type, Props: el.Props, Text: el.Text}
	if len(el.Children) == 0 {
		return out
	}
	out.Children = make([]uicomponent.ElementSpec, 0, len(el.Children))
	for _, child := range el.Children {
		out.Children = append(out.Children, toElementSpec(child))
	}
	return out
}
