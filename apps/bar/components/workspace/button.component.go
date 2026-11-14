// Package workspace provides a bar module that displays workspace indicators.
package workspace

import (
	"context"
	"sync"

	module "bar/components"
	flex "toolkit/flex"
	"toolkit/ui/components"
)

// ButtonComponent is a UI component representing a single workspace
// button in the bar.
type ButtonComponent struct {
	mu           sync.RWMutex
	key          string
	label        string
	payload      string
	style        module.Style
	triggerCalls int
}

var _ components.Component = (*ButtonComponent)(nil)

// NewWorkspaceButtonComponent creates a new ButtonComponent.
func NewWorkspaceButtonComponent(key, label, payload string, style module.Style) *ButtonComponent {
	return &ButtonComponent{key: key, label: label, payload: payload, style: style}
}

// Key returns the component's unique key.
func (c *ButtonComponent) Key() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.key
}

// SetState updates the button's label, payload, and style.
func (c *ButtonComponent) SetState(label, payload string, style module.Style) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.label = label
	c.payload = payload
	c.style = style
}

// Trigger handles a trigger event, incrementing the call counter.
func (c *ButtonComponent) Trigger(_ context.Context, requestUpdate func()) {
	c.mu.Lock()
	c.triggerCalls++
	c.mu.Unlock()
	if requestUpdate != nil {
		requestUpdate()
	}
}

// Render produces the workspace button render tree.
func (c *ButtonComponent) Render(_ context.Context) (*module.RenderTree, error) {
	c.mu.RLock()
	label := c.label
	payload := c.payload
	style := c.style
	c.mu.RUnlock()

	return &module.RenderTree{
		Root: &module.Node{
			Type:         module.NodeContainer,
			EventPayload: payload,
			Interactive:  payload != "",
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

// GetLayout returns the layout configuration for the button.
func (c *ButtonComponent) GetLayout() flex.Item {
	return flex.Item{}
}

// Handle processes component events. Currently a no-op.
func (c *ButtonComponent) Handle(_ context.Context, _ components.Event) bool {
	return false
}

// TriggerCalls returns the number of times Trigger has been called.
func (c *ButtonComponent) TriggerCalls() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.triggerCalls
}
