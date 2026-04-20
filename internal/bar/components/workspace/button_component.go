package workspace

import (
	"context"
	"sync"

	module "my_bar/internal/bar/components"
	flex "my_bar/internal/ui_toolkit/flex"
	"my_bar/internal/ui_toolkit/ui/components"
)

type WorkspaceButtonComponent struct {
	mu           sync.RWMutex
	key          string
	label        string
	payload      string
	style        module.Style
	triggerCalls int
}

var _ components.Component = (*WorkspaceButtonComponent)(nil)

func NewWorkspaceButtonComponent(key, label, payload string, style module.Style) *WorkspaceButtonComponent {
	return &WorkspaceButtonComponent{key: key, label: label, payload: payload, style: style}
}

func (c *WorkspaceButtonComponent) Key() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.key
}

func (c *WorkspaceButtonComponent) SetState(label, payload string, style module.Style) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.label = label
	c.payload = payload
	c.style = style
}

func (c *WorkspaceButtonComponent) Trigger(_ context.Context, requestUpdate func()) {
	c.mu.Lock()
	c.triggerCalls++
	c.mu.Unlock()
	if requestUpdate != nil {
		requestUpdate()
	}
}

func (c *WorkspaceButtonComponent) Render(_ context.Context) (*module.RenderTree, error) {
	c.mu.RLock()
	label := c.label
	payload := c.payload
	style := c.style
	c.mu.RUnlock()

	return &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{{
				Type:         module.NodeText,
				Text:         label,
				Style:        style,
				EventPayload: payload,
				Interactive:  payload != "",
			}},
		},
	}, nil
}

func (c *WorkspaceButtonComponent) GetLayout() flex.Item {
	return flex.Item{}
}

func (c *WorkspaceButtonComponent) Handle(_ context.Context, _ components.Event) bool {
	return false
}

func (c *WorkspaceButtonComponent) TriggerCalls() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.triggerCalls
}
