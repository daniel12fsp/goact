package module

import components "my_bar/internal/ui_toolkit/ui/components"

type EventType = components.HostEventType

const (
	EventTypeWorkspaceChange EventType = components.HostEventWorkspaceChange
	EventTypeWindowFocus     EventType = components.HostEventWindowFocus
	EventTypeConfigReload    EventType = components.HostEventConfigReload
	EventTypeDisplayChange   EventType = components.HostEventDisplayChange
)

type Event = components.HostEvent

type Module = components.RuntimeComponent

type ConfigurableModule = components.ConfigurableRuntimeComponent

type WindowHandle = components.WindowHandle

type ModuleHost = components.ModuleHost

type RenderTree = components.RenderTree

type NodeType = components.RenderNodeType

const (
	NodeContainer NodeType = components.RenderNodeContainer
	NodeText      NodeType = components.RenderNodeText
	NodeImage     NodeType = components.RenderNodeImage
	NodeProgress  NodeType = components.RenderNodeProgress
)

type Node = components.RenderNode

type Style = components.RenderStyle

type Color = components.RenderColor

type UIEventType = components.UIEventType

const (
	UIEventButtonPress UIEventType = components.UIEventButtonPress
	UIEventMotion      UIEventType = components.UIEventMotion
	UIEventKeyPress    UIEventType = components.UIEventKeyPress
	UIEventExpose      UIEventType = components.UIEventExpose
)

type UIEvent = components.UIEvent

type SegmentStyle = components.SegmentStyle

type LayoutUnit = components.LayoutUnit
