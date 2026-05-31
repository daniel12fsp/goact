// Package render defines rendering abstractions and primitives.
package render

import (
	"toolkit/styles"
	"toolkit/theme"
)

// InstanceKey uniquely identifies a render node across frames.
type InstanceKey string

// Kind classifies a render node's function.
type Kind uint8

const (
	KindUnknown Kind = iota
	KindView
	KindText
	KindImage
	KindStack
)

// ActionID identifies an action within a namespace.
// Format: "namespace:action". Both parts use [a-zA-Z0-9_-]+.
type ActionID string

// Valid reports whether id follows the namespace:action format.
func (id ActionID) Valid() bool {
	if len(id) < 3 {
		return false
	}
	i := 0
	for i < len(id) && id[i] != ':' {
		if !isIDRune(rune(id[i])) {
			return false
		}
		i++
	}
	if i == 0 || i == len(id) || id[i] != ':' {
		return false
	}
	i++ // skip ':'
	if i == len(id) {
		return false
	}
	for i < len(id) {
		if !isIDRune(rune(id[i])) {
			return false
		}
		i++
	}
	return true
}

func isIDRune(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_' || r == '-'
}

// RenderNode is a single node in the render tree.
type RenderNode struct {
	Kind         Kind
	InstanceKey  InstanceKey
	Text         string // text content (for KindText nodes)
	ImageSource  string // image source URL/path (for KindImage nodes)
	InputProps   any    // input props (for KindInputField nodes)
	InputBinding any    // input binding reference for focus/key routing
	Payload      any    // arbitrary payload data
	Actions      map[string]ActionID // content display metadata
	EventActions map[string]ActionID // click, focus, blur, change
	Style        styles.ID
	Children     []RenderNode
}

// RenderTree is the full render tree for a frame.
type RenderTree struct {
	Root  RenderNode
	Theme theme.ID
}

// DrawOp represents a single drawing operation.
type DrawOp struct {
	Type        DrawOpType   // platform-neutral operation category
	Kind        Kind         // render node kind
	InstanceKey InstanceKey
	Style       styles.ID
	Z           int          // draw order, higher is on top
	Payload     any          // arbitrary payload data
}

// Frame describes a render frame with timing metadata.
// This is the timing-aware frame used by the frame loop and testkit.
// For the full render pipeline contract, see RenderFrame.
type Frame struct {
	Delta   float64  // seconds since last frame
	DrawOps []DrawOp // ordered drawing operations
}
