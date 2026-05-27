package component

import "toolkit/render"

// Component is the core contract for a single-node UI component.
// P is the props type parameter.
type Component[P any] interface {
	// Render returns a single render node for this component.
	Render() render.RenderNode
}
