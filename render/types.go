// Package render defines rendering abstractions and primitives.
package render

import (
	"toolkit/styles"
	"toolkit/theme"
)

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
	Kind     Kind
	Actions  map[string]ActionID
	Style    styles.ID
	Children []RenderNode
}

// RenderTree is the full render tree for a frame.
type RenderTree struct {
	Root  RenderNode
	Theme theme.ID
}

// DrawOp represents a single drawing operation.
type DrawOp struct {
	Kind  Kind
	Style styles.ID
	Z     int // draw order, higher is on top
}

// Frame describes a render frame with timing metadata.
type Frame struct {
	Delta   float64 // seconds since last frame
	DrawOps []DrawOp
}
