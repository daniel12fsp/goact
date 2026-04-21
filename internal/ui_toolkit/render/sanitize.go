package render

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"my_bar/internal/ui_toolkit/ui/components"
)

//nolint:nestif // sanitization maps runes to escaped output through explicit branches
func SanitizeText(text string) string {
	var builder strings.Builder
	builder.Grow(len(text) + len(text)/10)

	for _, r := range text {
		if r == '<' {
			builder.WriteString("&lt;")
		} else if r == '>' {
			builder.WriteString("&gt;")
		} else if r == '&' {
			builder.WriteString("&amp;")
		} else if r == '"' {
			builder.WriteString("&quot;")
		} else if r == '\'' {
			builder.WriteString("&#39;")
		} else if r == '\x00' {
		} else if unicode.IsControl(r) && r != '\n' && r != '\t' && r != '\r' {
			continue
		} else {
			builder.WriteRune(r)
		}
	}

	return builder.String()
}

//nolint:gocyclo // validation checks many independent safety invariants
func ValidateNode(node *components.RenderNode) error {
	if node == nil {
		return fmt.Errorf("node is nil")
	}

	if !utf8.ValidString(node.Text) {
		return fmt.Errorf("node text contains invalid UTF-8")
	}

	lowerText := strings.ToLower(node.Text)
	dangerousPatterns := []string{
		"<script",
		"javascript:",
		"onerror=",
		"onclick=",
		"onload=",
		"onmouseover=",
		"onmouseout=",
		"onfocus=",
		"onblur=",
		"onkeyup=",
		"onkeydown=",
		"onsubmit=",
		"onchange=",
		"oninput=",
		"onscroll=",
		"onresize=",
		"onselect=",
		"ondblclick=",
		"oncontextmenu=",
		"ondrag=",
		"ondragstart=",
		"ondragend=",
		"ondragover=",
		"ondragenter=",
		"ondragleave=",
		"ondrop=",
	}
	for _, pattern := range dangerousPatterns {
		if strings.Contains(lowerText, pattern) {
			return fmt.Errorf("node text contains potentially dangerous content: %s", pattern)
		}
	}

	if node.Type < components.RenderNodeContainer || node.Type > components.RenderNodeProgress {
		return fmt.Errorf("invalid node type: %d", node.Type)
	}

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

func ValidateRenderTree(tree *components.RenderTree) error {
	if tree == nil {
		return fmt.Errorf("render tree is nil")
	}

	if tree.Root == nil {
		return fmt.Errorf("root node is nil")
	}

	return ValidateNode(tree.Root)
}
