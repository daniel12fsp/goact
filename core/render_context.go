package core

import (
	"toolkit/render"
)

// RenderContext orchestrates per-frame component rendering with status injection.
type RenderContext struct {
	pipeline *EventPipeline
}

// NewRenderContext creates a RenderContext backed by the given event pipeline.
func NewRenderContext(pipeline *EventPipeline) *RenderContext {
	return &RenderContext{pipeline: pipeline}
}

// RenderComponent calls render with the correct Context, stamps InstanceKey,
// and returns the resulting node. After all components render, call Finalize
// on the assembled tree root.
func (rc *RenderContext) RenderComponent(
	t Target,
	renderFn func(render.Context) render.RenderNode,
) render.RenderNode {
	ctx := render.Context{Status: rc.pipeline.StatusFor(t)}
	node := renderFn(ctx)
	node.InstanceKey = render.InstanceKey(t.NodeIdentity())
	return node
}

// Finalize propagates pipeline state flags onto the render tree.
// Call once after all RenderComponent calls, before layout.
func (rc *RenderContext) Finalize(root *render.RenderNode) {
	rc.pipeline.PropagateStatus(root)
}
