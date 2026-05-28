// Package dsl provides declarative leaf node constructors for building
// render trees. Each constructor returns a *render.RenderNode and accepts
// functional options for style, actions, and validation.
package dsl

import (
	"sync"

	"toolkit/render"
	"toolkit/styles"
)

// DiagnosticKind categorises a diagnostic message.
type DiagnosticKind int

const (
	DiagWarning DiagnosticKind = iota
	DiagInfo
)

// Diagnostic carries a warning or info message about DSL configuration.
type Diagnostic struct {
	Kind    DiagnosticKind
	Node    string // node type name, e.g. "Text", "Button"
	Option  string // option name, e.g. "OnClick"
	Message string
}

// DiagnosticsHook is a callback for receiving diagnostic messages.
type DiagnosticsHook func(Diagnostic)

var (
	diagnosticsMu sync.Mutex
	diagnostics   DiagnosticsHook
)

// SetDiagnosticsHook registers a hook to receive diagnostic warnings.
// Pass nil to clear. Not safe for concurrent use with leaf constructors.
func SetDiagnosticsHook(hook DiagnosticsHook) {
	diagnosticsMu.Lock()
	defer diagnosticsMu.Unlock()
	diagnostics = hook
}

// emitDiagnostic sends a diagnostic to the registered hook, if any.
func emitDiagnostic(d Diagnostic) {
	diagnosticsMu.Lock()
	h := diagnostics
	diagnosticsMu.Unlock()
	if h != nil {
		h(d)
	}
}

// styleStore maps render nodes to their raw style descriptors.
// Style descriptors are resolved later during render.
var (
	styleMu    sync.RWMutex
	styleStore = make(map[*render.RenderNode]styles.Descriptor)
)

// StyleFor returns the resolved style descriptor for the node, or the zero value.
func StyleFor(n *render.RenderNode) styles.Descriptor {
	styleMu.RLock()
	defer styleMu.RUnlock()
	return styleStore[n]
}

// InstanceKeyFor returns the InstanceKey for the node.
func InstanceKeyFor(n *render.RenderNode) render.InstanceKey {
	return n.InstanceKey
}

// PayloadFor returns the payload data for the node, or nil.
func PayloadFor(n *render.RenderNode) any {
	return n.Payload
}

// SetInstanceKey sets the InstanceKey on a render node and returns the node.
// This is a convenience for setting the key during node construction.
func SetInstanceKey(n *render.RenderNode, key render.InstanceKey) *render.RenderNode {
	n.InstanceKey = key
	return n
}

// SetPayload sets the payload data on a render node and returns the node.
func SetPayload(n *render.RenderNode, data any) *render.RenderNode {
	n.Payload = data
	return n
}
