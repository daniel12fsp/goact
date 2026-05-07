package render

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"toolkit/ui/components"
)

var htmlEscapes = map[rune]string{
	'<':  "&lt;",
	'>':  "&gt;",
	'&':  "&amp;",
	'"':  "&quot;",
	'\'': "&#39;",
}

// SanitizeText escapes HTML entities, strips null bytes, and removes control
// characters (except newline, tab, carriage return) from the input string.
func SanitizeText(text string) string {
	var builder strings.Builder
	builder.Grow(len(text) + len(text)/10)

	for _, r := range text {
		if esc, ok := htmlEscapes[r]; ok {
			builder.WriteString(esc)
			continue
		}
		if r == '\x00' {
			continue
		}
		if unicode.IsControl(r) && r != '\n' && r != '\t' && r != '\r' {
			continue
		}
		builder.WriteRune(r)
	}

	return builder.String()
}

// ValidateNode recursively validates a render node, checking type, style ranges,
// UTF-8 correctness, dangerous content, and payload size.
func ValidateNode(node *components.RenderNode) error {
	if node == nil {
		return fmt.Errorf("node is nil")
	}

	if err := validateNodeText(node); err != nil {
		return err
	}

	if err := validateNodeType(node); err != nil {
		return err
	}

	if err := validateNodeStyle(node); err != nil {
		return err
	}

	if len(node.EventPayload) > 10000 {
		return fmt.Errorf("event payload too large: %d bytes", len(node.EventPayload))
	}

	for i, child := range node.Children {
		if err := ValidateNode(child); err != nil {
			return fmt.Errorf("child[%d]: %w", i, err)
		}
	}

	return nil
}

func validateNodeText(node *components.RenderNode) error {
	if !utf8.ValidString(node.Text) {
		return fmt.Errorf("node text contains invalid UTF-8")
	}

	lowerText := strings.ToLower(node.Text)
	for _, pattern := range dangerousPatterns() {
		if strings.Contains(lowerText, pattern) {
			return fmt.Errorf("node text contains potentially dangerous content: %s", pattern)
		}
	}
	return nil
}

func dangerousPatterns() []string {
	return []string{
		"<script",
		"javascript:",
		"onerror=", "onclick=", "onload=",
		"onmouseover=", "onmouseout=",
		"onfocus=", "onblur=",
		"onkeyup=", "onkeydown=",
		"onsubmit=", "onchange=", "oninput=",
		"onscroll=", "onresize=", "onselect=",
		"ondblclick=", "oncontextmenu=",
		"ondrag=", "ondragstart=", "ondragend=",
		"ondragover=", "ondragenter=", "ondragleave=",
		"ondrop=",
	}
}

func validateNodeType(node *components.RenderNode) error {
	if node.Type < components.RenderNodeContainer || node.Type > components.RenderNodeProgress {
		return fmt.Errorf("invalid node type: %d", node.Type)
	}
	return nil
}

func validateNodeStyle(node *components.RenderNode) error {
	if node.Style.FontSize < 0 || node.Style.FontSize > 1000 {
		return fmt.Errorf("invalid font size: %d", node.Style.FontSize)
	}

	if node.Style.FontWeight < 0 || node.Style.FontWeight > 1000 {
		return fmt.Errorf("invalid font weight: %d", node.Style.FontWeight)
	}

	for i, padding := range node.Style.Padding {
		if padding < 0 {
			return fmt.Errorf("invalid padding[%d]: %d", i, padding)
		}
	}

	for i, margin := range node.Style.Margin {
		if margin < 0 {
			return fmt.Errorf("invalid margin[%d]: %d", i, margin)
		}
	}
	return nil
}

// ValidateRenderTree ensures the render tree and its root node are non-nil, then
// delegates to ValidateNode.
func ValidateRenderTree(tree *components.RenderTree) error {
	if tree == nil {
		return fmt.Errorf("render tree is nil")
	}

	if tree.Root == nil {
		return fmt.Errorf("root node is nil")
	}

	return ValidateNode(tree.Root)
}
