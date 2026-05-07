// Package module provides type aliases for the components package to simplify
// imports within the bar application.
package module

import components "toolkit/ui/components"

// EventType represents the type of a module event.
type EventType = components.HostEventType

const (
	// EventTypeWorkspaceChange is emitted when workspaces change.
	EventTypeWorkspaceChange EventType = components.HostEventWorkspaceChange
	// EventTypeWindowFocus is emitted when window focus changes.
	EventTypeWindowFocus EventType = components.HostEventWindowFocus
	// EventTypeConfigReload is emitted when configuration is reloaded.
	EventTypeConfigReload EventType = components.HostEventConfigReload
	// EventTypeDisplayChange is emitted when display configuration changes.
	EventTypeDisplayChange EventType = components.HostEventDisplayChange
)

// Event is a module event.
type Event = components.HostEvent

// Component is a runtime UI component.
type Component = components.RuntimeComponent

// ConfigurableComponent is a component that can be configured at runtime.
type ConfigurableComponent = components.ConfigurableRuntimeComponent

// WindowHandle is an opaque handle for a window.
type WindowHandle = components.WindowHandle

// Host provides the environment for bar modules.
type Host = components.ModuleHost

// RenderTree is the output of a component's Render method.
type RenderTree = components.RenderTree

// NodeType identifies the type of a render node.
type NodeType = components.RenderNodeType

const (
	// NodeContainer is a container node that holds children.
	NodeContainer NodeType = components.RenderNodeContainer
	// NodeText is a text node.
	NodeText NodeType = components.RenderNodeText
	// NodeImage is an image node.
	NodeImage NodeType = components.RenderNodeImage
	// NodeProgress is a progress bar node.
	NodeProgress NodeType = components.RenderNodeProgress
)

// Node is a single node in a render tree.
type Node = components.RenderNode

// Style defines visual styling for a render node.
type Style = components.RenderStyle

// Color represents an RGBA color.
type Color = components.RenderColor

// UIEventType identifies the type of a UI event.
type UIEventType = components.UIEventType

const (
	// UIEventButtonPress is a mouse button press event.
	UIEventButtonPress UIEventType = components.UIEventButtonPress
	// UIEventMotion is a mouse motion event.
	UIEventMotion UIEventType = components.UIEventMotion
	// UIEventKeyPress is a key press event.
	UIEventKeyPress UIEventType = components.UIEventKeyPress
	// UIEventExpose is an expose/draw event.
	UIEventExpose UIEventType = components.UIEventExpose
)

// UIEvent represents a user interface event.
type UIEvent = components.UIEvent

// SegmentStyle defines the visual style of a bar segment.
type SegmentStyle = components.SegmentStyle

// LayoutUnit defines a unit of layout measurement.
type LayoutUnit = components.LayoutUnit
