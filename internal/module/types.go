package module

import (
	"context"
	"io"
	"time"
)

type Capability string

const (
	CapFilesystem Capability = "filesystem"
	CapNetwork    Capability = "network"
	CapIPC        Capability = "ipc"
	CapExec       Capability = "exec"
)

type EventType string

const (
	EventTypeWorkspaceChange EventType = "workspace_change"
	EventTypeWindowFocus     EventType = "window_focus"
	EventTypeConfigReload    EventType = "config_reload"
	EventTypeDisplayChange   EventType = "display_change"
)

type Event struct {
	Type    EventType
	Payload interface{}
}

type Module interface {
	Name() string
	Capabilities() []Capability
	Render(ctx context.Context) (*RenderTree, error)
	Start(ctx context.Context, host ModuleHost) error
	Stop() error
	SetPosition(x int)
	HandleEvent(ctx context.Context, ev UIEvent) bool
}

type ConfigurableModule interface {
	Module
	Configure(config interface{}) error
}

type WindowHandle interface{}

type ModuleHost interface {
	OpenConfig(path string) (io.ReadCloser, error)
	Subscribe(events ...EventType) <-chan Event
	Schedule(d time.Duration, fn func())
	GetWindow() WindowHandle
	GetBarHeight() int
}

type RenderTree struct {
	Root *Node
}

type NodeType int

const (
	NodeContainer NodeType = iota
	NodeText
	NodeIcon
	NodeProgress
)

type Node struct {
	Type         NodeType
	Children     []*Node
	Text         string
	IconSrc      string
	Style        Style
	EventPayload string
	Interactive  bool
	Tooltip      string
	ModuleName   string
}

type Style struct {
	Color        *Color
	Background   *Color
	FontSize     int
	FontWeight   int
	Padding      [4]int
	Margin       [4]int
	BorderWidth  int
	BorderColor  *Color
	Width        int
	Flex         int
	FlexShrink   int
	FlexBasis    int
	BorderRadius int
	SeparatorBg  *Color
}

type Color struct {
	R uint8
	G uint8
	B uint8
	A uint8
}

type UIEventType int

const (
	UIEventButtonPress UIEventType = iota
	UIEventMotion
	UIEventKeyPress
	UIEventExpose
)

type UIEvent struct {
	Type    UIEventType
	Target  WindowHandle
	X       int
	Y       int
	KeySym  uint32
	Payload string
}

type SegmentStyle struct {
	Background   *Color
	Foreground   *Color
	SeparatorBg  *Color
	BorderRadius int
}

type LayoutUnit struct {
	Name          string
	ModuleIndices []int
	Flex          int
	Justify       string
	Position      string
	Width         int
	XOffset       int
	YOffset       int
	ContentHeight int
	Segment       SegmentStyle
	Margin        [4]int
	Padding       [4]int
}
