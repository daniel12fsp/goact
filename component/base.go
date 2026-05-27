package component

import "toolkit/render"

// ComponentBase provides shared lifecycle and scope plumbing for components.
// Embed ComponentBase in concrete component structs.
type ComponentBase struct {
	scope *Scope
}

// NewComponentBase creates a ComponentBase with a fresh scope.
func NewComponentBase() ComponentBase {
	return ComponentBase{scope: NewScope()}
}

// Scope returns the component's lifecycle scope.
func (b *ComponentBase) Scope() *Scope { return b.scope }

// InternalRender wraps a render root node with scope lifecycle management.
// It fires mount hooks and attaches scope metadata to the returned node.
// Call this from internal framework code, not from component Render methods.
func (b *ComponentBase) InternalRender(root render.RenderNode) render.RenderNode {
	if b.scope != nil && !b.scope.mounted() {
		b.scope.setMounted()
		if b.scope.onMount != nil {
			b.scope.onMount()
		}
	}
	return root
}
