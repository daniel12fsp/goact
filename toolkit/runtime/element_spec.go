// Package runtime provides shared runtime lifecycle helpers for apps.
package runtime

import (
	dsl "toolkit/dsl"
	"toolkit/ui/components"
)

// ToElementSpec converts a DSL Element tree into a components.ElementSpec tree.
func ToElementSpec(el dsl.Element) components.ElementSpec {
	out := components.ElementSpec{Type: el.Type, Props: el.Props, Text: el.Text}
	if len(el.Children) == 0 {
		return out
	}
	out.Children = make([]components.ElementSpec, 0, len(el.Children))
	for _, child := range el.Children {
		out.Children = append(out.Children, ToElementSpec(child))
	}
	return out
}
