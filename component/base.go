package component

import (
	"fmt"
	"sync/atomic"

	"toolkit/render"
)

var nextInstanceKey uint64

// ComponentBase provides shared lifecycle and scope plumbing for components.
// Embed ComponentBase in concrete component structs.
type ComponentBase struct {
	scope       *Scope
	instanceKey render.InstanceKey
	statusErr   error
}

// NewComponentBase creates a ComponentBase with a fresh scope and auto-generated InstanceKey.
func NewComponentBase() ComponentBase {
	key := fmt.Sprintf("c-%d", atomic.AddUint64(&nextInstanceKey, 1))
	return ComponentBase{
		scope:       NewScope(),
		instanceKey: render.InstanceKey(key),
	}
}

// Scope returns the component's lifecycle scope.
func (b *ComponentBase) Scope() *Scope { return b.scope }

// NodeIdentity returns the InstanceKey for status propagation.
func (b *ComponentBase) NodeIdentity() string { return string(b.instanceKey) }

// SetError stores an error state for StatusError reporting.
func (b *ComponentBase) SetError(err error) { b.statusErr = err }

// ErrorStatus returns the current error state, or nil.
func (b *ComponentBase) ErrorStatus() error { return b.statusErr }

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
