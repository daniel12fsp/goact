package render

import (
	"testing"

	"my_bar/internal/module"
)

func TestSanitizeText_BasicEscape(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "hello"},
		{"<script>", "&lt;script&gt;"},
		{"a&b", "a&amp;b"},
		{`"quoted"`, "&quot;quoted&quot;"},
		{`'single'`, "&#39;single&#39;"},
		{"<div>test</div>", "&lt;div&gt;test&lt;/div&gt;"},
		{"normal text", "normal text"},
		{"line\nbreak", "line\nbreak"},
		{"tab\there", "tab\there"},
	}

	for _, tt := range tests {
		result := SanitizeText(tt.input)
		if result != tt.expected {
			t.Errorf("SanitizeText(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestSanitizeText_ControlCharacters(t *testing.T) {
	input := "test\x00null\x1Bescape"
	result := SanitizeText(input)
	expected := "testnullescape"
	if result != expected {
		t.Errorf("SanitizeText() = %q, want %q", result, expected)
	}
}

func TestSanitizeText_MultipleSpecialChars(t *testing.T) {
	input := `<div onclick="alert('XSS')">&test</div>`
	result := SanitizeText(input)
	expected := "&lt;div onclick=&quot;alert(&#39;XSS&#39;)&quot;&gt;&amp;test&lt;/div&gt;"
	if result != expected {
		t.Errorf("SanitizeText() = %q, want %q", result, expected)
	}
}

func TestValidateNode_ValidNode(t *testing.T) {
	node := &module.Node{
		Type: module.NodeText,
		Text: "Hello World",
		Style: module.Style{
			FontSize:   14,
			FontWeight: 400,
		},
	}

	if err := ValidateNode(node); err != nil {
		t.Errorf("ValidateNode() error = %v", err)
	}
}

func TestValidateNode_NilNode(t *testing.T) {
	if err := ValidateNode(nil); err == nil {
		t.Error("ValidateNode(nil) should return error")
	}
}

func TestValidateNode_InvalidUTF8(t *testing.T) {
	node := &module.Node{
		Type: module.NodeText,
		Text: "test\xff\xfe\xfd",
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject invalid UTF-8")
	}
}

func TestValidateNode_ScriptTag(t *testing.T) {
	node := &module.Node{
		Type: module.NodeText,
		Text: "<script>alert('XSS')</script>",
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject script tags")
	}
}

func TestValidateNode_JavascriptProtocol(t *testing.T) {
	node := &module.Node{
		Type: module.NodeText,
		Text: "javascript:alert('XSS')",
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject javascript: protocol")
	}
}

func TestValidateNode_EventHandlers(t *testing.T) {
	tests := []string{
		"onclick=alert('XSS')",
		"onerror=alert('XSS')",
		"onload=alert('XSS')",
		"onmouseover=alert('XSS')",
	}

	for _, input := range tests {
		node := &module.Node{
			Type: module.NodeText,
			Text: input,
		}
		if err := ValidateNode(node); err == nil {
			t.Errorf("ValidateNode() should reject %q", input)
		}
	}
}

func TestValidateNode_InvalidFontSize(t *testing.T) {
	node := &module.Node{
		Type: module.NodeText,
		Text: "test",
		Style: module.Style{
			FontSize: -1,
		},
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject negative font size")
	}
}

func TestValidateNode_InvalidNodeType(t *testing.T) {
	node := &module.Node{
		Type: module.NodeType(999),
		Text: "test",
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject invalid node type")
	}
}

func TestValidateNode_Children(t *testing.T) {
	node := &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{Type: module.NodeText, Text: "child1"},
			{Type: module.NodeText, Text: "child2"},
		},
	}

	if err := ValidateNode(node); err != nil {
		t.Errorf("ValidateNode() error = %v", err)
	}
}

func TestValidateNode_InvalidChild(t *testing.T) {
	node := &module.Node{
		Type: module.NodeContainer,
		Children: []*module.Node{
			{Type: module.NodeText, Text: "<script>"},
		},
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject child with script tag")
	}
}

func TestValidateNode_InvalidPadding(t *testing.T) {
	node := &module.Node{
		Type: module.NodeText,
		Text: "test",
		Style: module.Style{
			Padding: [4]int{-1, 0, 0, 0},
		},
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject negative padding")
	}
}

func TestValidateNode_InvalidMargin(t *testing.T) {
	node := &module.Node{
		Type: module.NodeText,
		Text: "test",
		Style: module.Style{
			Margin: [4]int{0, 0, -1, 0},
		},
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject negative margin")
	}
}

func TestValidateNode_Action(t *testing.T) {
	node := &module.Node{
		Type: module.NodeText,
		Text: "test",
		Action: &module.Action{
			Type:    module.ActionClick,
			Payload: "workspace:1",
		},
	}

	if err := ValidateNode(node); err != nil {
		t.Errorf("ValidateNode() error = %v", err)
	}
}

func TestValidateNode_InvalidActionType(t *testing.T) {
	node := &module.Node{
		Type: module.NodeText,
		Text: "test",
		Action: &module.Action{
			Type: module.ActionType(999),
		},
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject invalid action type")
	}
}

func TestValidateNode_ActionPayloadTooLarge(t *testing.T) {
	payload := make([]byte, 10001)
	for i := range payload {
		payload[i] = 'a'
	}

	node := &module.Node{
		Type: module.NodeText,
		Text: "test",
		Action: &module.Action{
			Type:    module.ActionClick,
			Payload: string(payload),
		},
	}

	if err := ValidateNode(node); err == nil {
		t.Error("ValidateNode() should reject large payload")
	}
}

func TestValidateRenderTree_ValidTree(t *testing.T) {
	tree := &module.RenderTree{
		Root: &module.Node{
			Type: module.NodeContainer,
			Children: []*module.Node{
				{Type: module.NodeText, Text: "Hello"},
			},
		},
	}

	if err := ValidateRenderTree(tree); err != nil {
		t.Errorf("ValidateRenderTree() error = %v", err)
	}
}

func TestValidateRenderTree_NilTree(t *testing.T) {
	if err := ValidateRenderTree(nil); err == nil {
		t.Error("ValidateRenderTree(nil) should return error")
	}
}

func TestValidateRenderTree_NilRoot(t *testing.T) {
	tree := &module.RenderTree{Root: nil}

	if err := ValidateRenderTree(tree); err == nil {
		t.Error("ValidateRenderTree() should reject nil root")
	}
}
