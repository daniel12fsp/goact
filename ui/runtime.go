package ui

import (
	"context"
	"sync/atomic"
	"toolkit/signal"
)

// MountedComponent is an optional interface for components that need
// lifecycle management (e.g. background goroutines, resource acquisition).
// The framework discovers MountedComponent instances from the render tree
// and calls Mount before the first frame and Unmount on shutdown.
type MountedComponent interface {
	Mount(ctx context.Context) error
	Unmount() error
}

var nextID uint64

// TrackedComponent wraps a Component with signal-based dirty tracking.
// When any signal read during Render changes, the component marks itself dirty
// and the onDirty callback fires.
type TrackedComponent struct {
	comp    Component
	key     string
	tracker *signal.Tracker
	dirty   atomic.Bool
}

// NewTrackedComponent creates a tracked wrapper around a Component.
// onDirty is called when a subscribed signal changes.
func NewTrackedComponent(comp Component, onDirty func()) *TrackedComponent {
	key := compKey(comp)
	tc := &TrackedComponent{
		comp: comp,
		key:  key,
	}
	tc.tracker = signal.NewTracker(func() {
		tc.dirty.Store(true)
		if onDirty != nil {
			onDirty()
		}
	})
	return tc
}

// Key returns the component's unique key for identity tracking.
func (tc *TrackedComponent) Key() string { return tc.key }

// IsDirty returns whether the component needs re-rendering.
func (tc *TrackedComponent) IsDirty() bool { return tc.dirty.Load() }

// ClearDirty marks the component as clean.
func (tc *TrackedComponent) ClearDirty() { tc.dirty.Store(false) }

// Render renders the component with signal tracking enabled.
// Signal reads during this render register dependencies.
func (tc *TrackedComponent) Render(props any) *Node {
	tc.tracker.Reset()
	var node *Node
	tc.tracker.Track(func() {
		node = tc.comp.Render(props)
	})
	return node
}

func compKey(comp Component) string {
	if ident, ok := comp.(interface{ NodeIdentity() string }); ok {
		return ident.NodeIdentity()
	}
	id := atomic.AddUint64(&nextID, 1)
	return "comp-" + string(rune(id))
}
