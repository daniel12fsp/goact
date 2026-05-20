package components

import (
	"context"

	flex "toolkit/flex"
)

// TextComponent is a non-interactive text element.
type TextComponent struct {
	text string
}

// ButtonComponent is an interactive clickable button element.
type ButtonComponent struct {
	text  string
	props map[string]any
}

// NewTextComponent creates a new text component.
func NewTextComponent(text string) *TextComponent {
	return &TextComponent{text: text}
}

// NewButtonComponent creates a new button component with the given text and props.
func NewButtonComponent(text string, props map[string]any) *ButtonComponent {
	if props == nil {
		props = make(map[string]any)
	}
	return &ButtonComponent{text: text, props: props}
}

// Trigger implements the Component interface; no-op for text.
func (c *TextComponent) Trigger(_ context.Context, _ func()) {}

// Render returns a render tree with the text content.
func (c *TextComponent) Render(_ context.Context) (*RenderTree, error) {
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: c.text}}, nil
}

// GetLayout returns a zero flex.Item for text.
func (c *TextComponent) GetLayout() flex.Item { return flex.Item{} }

// Handle implements event handling; text is non-interactive.
func (c *TextComponent) Handle(_ context.Context, _ Event) bool { return false }

// Trigger implements the Component interface; no-op for buttons.
func (c *ButtonComponent) Trigger(_ context.Context, _ func()) {}

// Render returns a render tree with button text and click payload.
func (c *ButtonComponent) Render(_ context.Context) (*RenderTree, error) {
	payload := ""
	interactive := false
	if onClickProp := c.props["onClick"]; onClickProp != nil {
		interactive = true
		payload = c.text
		if id := c.ID(); id != "" {
			payload = id
		}
		if fn, ok := onClickProp.(func()); ok {
			RegisterClickHandler(payload, fn)
			if payload != c.text {
				RegisterClickHandler(c.text, fn)
			}
		}
	}
	return &RenderTree{
		Root: &RenderNode{Type: RenderNodeText, Text: c.text, EventPayload: payload, Interactive: interactive},
	}, nil
}

// GetLayout returns a zero flex.Item for buttons.
func (c *ButtonComponent) GetLayout() flex.Item { return flex.Item{} }

// Handle implements event handling; buttons are non-interactive in tree.
func (c *ButtonComponent) Handle(_ context.Context, _ Event) bool { return false }

// ID returns the button's identifier from its name prop.
func (c *ButtonComponent) ID() string {
	if name, ok := c.props["name"].(string); ok {
		return name
	}
	return ""
}

// GetState returns the button's component state.
func (c *ButtonComponent) GetState() ComponentState {
	return ComponentState{
		ID:      c.ID(),
		Type:    "button",
		Value:   c.text,
		Visible: true,
	}
}

// SetState applies a partial state update; no-op for buttons.
func (c *ButtonComponent) SetState(_ context.Context, _ ComponentStatePatch) error {
	return nil
}

// Start is a no-op for old-style components; satisfies RuntimeComponent.
func (c *ButtonComponent) Start(_ context.Context, _ ModuleHost) error { return nil }

// Stop is a no-op for old-style components; satisfies RuntimeComponent.
func (c *ButtonComponent) Stop() error { return nil }

// HandleEvent is a no-op for old-style components; event handling goes through Handle.
func (c *ButtonComponent) HandleEvent(_ context.Context, _ UIEvent) bool { return false }
