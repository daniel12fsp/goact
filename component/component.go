package component

import "toolkit/render"

// Status is a bitmask of component interaction states.
// Alias for render.Status for backward compatibility.
type Status = render.Status

const (
	StatusHovered      = render.StatusHovered
	StatusFocused      = render.StatusFocused
	StatusPressed      = render.StatusPressed
	StatusDisabled     = render.StatusDisabled
	StatusError        = render.StatusError
	StatusFocusVisible = render.StatusFocusVisible
)

// FocusMode controls whether a component participates in toolkit focus.
type FocusMode = render.FocusMode

const (
	FocusAuto     = render.FocusAuto
	FocusEnabled  = render.FocusEnabled
	FocusDisabled = render.FocusDisabled
)

// Context carries per-frame interaction state into Render.
// Alias for render.Context.
type Context = render.Context

// Component is the core contract for a single-node UI component.
// P is the props type parameter.
type Component[P any] interface {
	// Render returns a single render node for this component.
	Render(ctx Context) render.RenderNode
}
