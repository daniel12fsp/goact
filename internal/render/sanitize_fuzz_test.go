package render

import (
	"runtime/debug"
	"strings"
	"testing"
	"unicode/utf8"

	module "my_bar/internal/bar/components"
)

func FuzzSanitizeText(f *testing.F) {
	f.Add("hello world")
	f.Add("<script>alert('xss')</script>")
	f.Add("test\x00null\x1Bescape")
	f.Add("日本語テスト")
	f.Add("normal\"text'with<special>&chars")
	f.Add("")
	f.Add(strings.Repeat("a", 10000))

	f.Fuzz(func(t *testing.T, input string) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("SanitizeText panicked on input: %v", r)
				t.Logf("Stack: %s", debug.Stack())
			}
		}()

		result := SanitizeText(input)

		if !utf8.ValidString(result) {
			t.Errorf("SanitizeText produced invalid UTF-8: %q", result)
		}

		if strings.Contains(result, "<script") {
			t.Errorf("SanitizeText should escape <script tags")
		}
		if strings.Contains(result, "javascript:") {
			t.Errorf("SanitizeText should escape javascript: protocol")
		}

		if strings.Contains(input, "\x00") && strings.Contains(result, "\x00") {
			t.Errorf("SanitizeText should remove null bytes.")
		}
	})
}

func FuzzValidateNode(f *testing.F) {
	f.Add("test", 0)
	f.Add("<script>", 1)
	f.Add("", 0)
	f.Add("日本語", 2)
	f.Add(strings.Repeat("a", 10000), 3)

	f.Fuzz(func(t *testing.T, text string, nodeType int) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ValidateNode panicked on input: %v", r)
				t.Logf("Stack: %s", debug.Stack())
			}
		}()

		nodeTypeVal := module.NodeType(nodeType % 4)
		if nodeTypeVal < module.NodeContainer || nodeTypeVal > module.NodeProgress {
			nodeTypeVal = module.NodeContainer
		}

		node := &module.Node{
			Type: nodeTypeVal,
			Text: text,
		}

		_ = ValidateNode(node)
	})
}

func FuzzValidateNodeDeep(f *testing.F) {
	f.Add(3, "root", "child1", "child2")
	f.Add(10, "root", strings.Repeat("a", 1000), "")
	f.Add(5, "", "", "")

	f.Fuzz(func(t *testing.T, depth int, rootText, child1Text, child2Text string) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ValidateNodeDeep panicked on input: %v", r)
				t.Logf("Stack: %s", debug.Stack())
			}
		}()

		if depth < 0 {
			depth = 1
		}
		if depth > 20 {
			depth = 20
		}

		root := &module.Node{
			Type: module.NodeContainer,
			Text: rootText,
		}

		current := root
		for i := 0; i < depth; i++ {
			child := &module.Node{
				Type: module.NodeContainer,
				Text: child1Text,
			}
			if i == depth-1 {
				child.Type = module.NodeText
				child.Text = child2Text
			}
			current.Children = append(current.Children, child)
			current = child
		}

		_ = ValidateNode(root)
	})
}

func generateLargeNode(size int) *module.Node {
	root := &module.Node{
		Type: module.NodeContainer,
	}

	current := root
	for i := 0; i < size; i++ {
		child := &module.Node{
			Type: module.NodeText,
			Text: strings.Repeat("a", 100),
		}
		current.Children = []*module.Node{child}
		current = child
	}

	return root
}

func TestValidateNodeLargePayload(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("ValidateNode panicked on large payload: %v", r)
		}
	}()

	largeText := strings.Repeat("a", 1000000)
	node := &module.Node{
		Type: module.NodeText,
		Text: largeText,
	}

	_ = ValidateNode(node)
}

func TestSanitizeTextFuzzExhaustive(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"null_bytes", "test\x00\x00\x00null"},
		{"control_chars", "test\x01\x02\x03\x04\x05\x06\x07"},
		{"escape_chars", "<>&\"'"},
		{"unicode", "日本語中文한국어"},
		{"mixed", "test\x00<script>日本語&\"'"},
		{"high_unicode", "\U0001F600\U0001F601\U0001F602"},
		{"invalid_utf8_sequences", "\xff\xfe\xfd"},
		{"very_long", strings.Repeat("a", 100000)},
		{"alternating", strings.Repeat("<>", 10000)},
		{"nested_tags", strings.Repeat("<div>", 1000) + "content" + strings.Repeat("</div>", 1000)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("panicked on input: %v", r)
				}
			}()

			result := SanitizeText(tc.input)

			if !utf8.ValidString(result) {
				t.Errorf("result is not valid UTF-8")
			}
		})
	}
}
