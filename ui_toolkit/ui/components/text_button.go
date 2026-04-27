package components

import (
	"context"

	flex "ui_toolkit/flex"
)

type TextComponent struct {
	text string
}

type ButtonComponent struct {
	text  string
	props map[string]any
}

func NewTextComponent(text string) *TextComponent {
	return &TextComponent{text: text}
}

func NewButtonComponent(text string, props map[string]any) *ButtonComponent {
	if props == nil {
		props = make(map[string]any)
	}
	return &ButtonComponent{text: text, props: props}
}

func (c *TextComponent) Trigger(_ context.Context, _ func()) {}

func (c *TextComponent) Render(_ context.Context) (*RenderTree, error) {
	return &RenderTree{Root: &RenderNode{Type: RenderNodeText, Text: c.text}}, nil
}

func (c *TextComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *TextComponent) Handle(_ context.Context, _ Event) bool { return false }

func (c *ButtonComponent) Trigger(_ context.Context, _ func()) {}

func (c *ButtonComponent) Render(_ context.Context) (*RenderTree, error) {
	payload := ""
	interactive := false
	if onClickProp := c.props["onClick"]; onClickProp != nil {
		payload = c.text
		interactive = true
		if fn, ok := onClickProp.(func()); ok {
			RegisterClickHandler(c.text, fn)
		}
	}
	return &RenderTree{
		Root: &RenderNode{Type: RenderNodeText, Text: c.text, EventPayload: payload, Interactive: interactive},
	}, nil
}

func (c *ButtonComponent) GetLayout() flex.Item { return flex.Item{} }

func (c *ButtonComponent) Handle(_ context.Context, _ Event) bool { return false }

func (c *ButtonComponent) ID() string {
	if name, ok := c.props["name"].(string); ok {
		return name
	}
	return ""
}

func (c *ButtonComponent) GetState() ComponentState {
	return ComponentState{
		ID:      c.ID(),
		Type:    "button",
		Value:   c.text,
		Visible: true,
	}
}

func (c *ButtonComponent) SetState(_ context.Context, _ ComponentStatePatch) error {
	return nil
}
