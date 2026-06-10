package ui

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"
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
// and the onDirty callback fires. The component identity is auto-derived
// from the source file path via runtime.Caller.
type TrackedComponent struct {
	comp    Component
	key     string
	tracker *signal.Tracker
	dirty   atomic.Bool
	id      string // auto-generated NodeIdentity
}

// NewTrackedComponent creates a tracked wrapper around a Component.
// onDirty is called when a subscribed signal changes.
// The component identity is auto-derived from the caller's source file:
// parentDir/fileName → ParentDir/FileName (underscores → CamelCase).
func NewTrackedComponent(comp Component, onDirty func()) *TrackedComponent {
	id := autoIdentity()
	key := id
	if key == "" {
		// Fallback: use component's explicit NodeIdentity if available.
		if ident, ok := comp.(interface{ NodeIdentity() string }); ok {
			key = ident.NodeIdentity()
		}
	}
	if key == "" {
		key = "comp-" + string(rune(atomic.AddUint64(&nextID, 1)))
	}

	tc := &TrackedComponent{
		comp: comp,
		key:  key,
		id:   id,
	}
	tc.tracker = signal.NewTracker(func() {
		tc.dirty.Store(true)
		if onDirty != nil {
			onDirty()
		}
	})
	return tc
}

// autoIdentity derives a component identity from the caller's source file path.
// Uses runtime.Caller(2) to skip NewTrackedComponent and the caller's own frame.
// Returns e.g. "App/Screen" for "/path/to/app/screen.go".
func autoIdentity() string {
	_, file, _, ok := runtime.Caller(3) // skip autoIdentity, NewTrackedComponent, caller
	if !ok {
		return ""
	}
	dir := filepath.Base(filepath.Dir(file))
	name := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	// Strip suffixes like _test, _linux, _amd64.
	name = stripBuildSuffix(name)
	if dir == "." || dir == "" {
		return capitalizeUnderscore(name)
	}
	return capitalizeUnderscore(dir) + "/" + capitalizeUnderscore(name)
}

// stripBuildSuffix removes known Go build suffixes from a file name.
func stripBuildSuffix(name string) string {
	// Common suffixes: _test, _linux, _windows, _darwin, _amd64, _arm64, etc.
	suffixes := []string{"_test", "_linux", "_windows", "_darwin", "_amd64", "_arm64", "_arm", "_386"}
	for _, s := range suffixes {
		if strings.HasSuffix(name, s) {
			return strings.TrimSuffix(name, s)
		}
	}
	return name
}

// capitalizeUnderscore converts "tree_view" to "TreeView".
func capitalizeUnderscore(s string) string {
	parts := strings.Split(s, "_")
	for i, p := range parts {
		if p != "" {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, "")
}

// NodeIdentity returns the auto-generated component identity.
func (tc *TrackedComponent) NodeIdentity() string { return tc.id }

// Key returns the component's unique key for identity tracking.
func (tc *TrackedComponent) Key() string { return tc.key }

// IsDirty returns whether the component needs re-rendering.
func (tc *TrackedComponent) IsDirty() bool { return tc.dirty.Load() }

// ClearDirty marks the component as clean.
func (tc *TrackedComponent) ClearDirty() { tc.dirty.Store(false) }

// Render renders the component with signal tracking enabled.
// Signal reads during this render register dependencies.
func (tc *TrackedComponent) Render(props ComponentProps) *Node {
	tc.tracker.Reset()
	var node *Node
	tc.tracker.Track(func() {
		node = tc.comp.Render(props)
	})
	return node
}
