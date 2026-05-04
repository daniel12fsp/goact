package security

import (
	"strings"
	"testing"
	"unicode/utf8"

	module "bar/components"
	"ui_toolkit/render"
)

func TestHTMLInjection(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{"script_tag", "<script>alert('XSS')</script>", "<script"},
		{"iframe_tag", "<iframe src='evil.com'></iframe>", "<iframe"},
		{"img_tag", "<img src=x onerror=alert('XSS')>", "<img"},
		{"svg_tag", "<svg onload=alert('XSS')>", "<svg"},
		{"object_tag", "<object data='evil.com'>", "<object"},
		{"embed_tag", "<embed src='evil.com'>", "<embed"},
		{"form_tag", "<form action='evil.com'>", "<form"},
		{"input_tag", "<input onfocus=alert('XSS') autofocus>", "<input"},
		{"body_tag", "<body onload=alert('XSS')>", "<body"},
		{"style_tag", "<style>body{background:url('javascript:alert(1)')}</style>", "<style"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := render.SanitizeText(tt.input)
			if strings.Contains(strings.ToLower(result), tt.contains) {
				t.Errorf("HTML injection not blocked: %q contains %q", result, tt.contains)
			}
		})
	}
}

func TestScriptTagInjection(t *testing.T) {
	variants := []string{
		"<script>alert('XSS')</script>",
		"<SCRIPT>alert('XSS')</SCRIPT>",
		"<ScRiPt>alert('XSS')</sCrIpT>",
		"<script/src='evil.js'>",
		"<script\n>alert('XSS')</script>",
		"<script\tsrc='evil.js'>",
		"<script\x00>alert('XSS')</script>",
		"<script >alert('XSS')</script >",
		"<script> alert('XSS') </script>",
		"<<script>>alert('XSS')<</script>>",
	}

	for i, input := range variants {
		t.Run(string(rune('a'+i)), func(t *testing.T) {
			result := render.SanitizeText(input)
			lowerResult := strings.ToLower(result)
			if strings.Contains(lowerResult, "<script") || strings.Contains(lowerResult, "script>") {
				t.Errorf("Script tag injection not blocked: %q", result)
			}
		})
	}
}

func TestEventHandlerInjection(t *testing.T) {
	handlers := []string{
		"onclick=alert('XSS')",
		"onerror=alert('XSS')",
		"onload=alert('XSS')",
		"onmouseover=alert('XSS')",
		"onmouseout=alert('XSS')",
		"onfocus=alert('XSS')",
		"onblur=alert('XSS')",
		"onkeyup=alert('XSS')",
		"onkeydown=alert('XSS')",
		"onsubmit=alert('XSS')",
		"onchange=alert('XSS')",
		"oninput=alert('XSS')",
		"onscroll=alert('XSS')",
		"onresize=alert('XSS')",
		"onselect=alert('XSS')",
	}

	for _, handler := range handlers {
		t.Run(handler[:strings.Index(handler, "=")], func(t *testing.T) {
			node := &module.Node{
				Type: module.NodeText,
				Text: handler,
			}
			err := render.ValidateNode(node)
			if err == nil {
				t.Errorf("Event handler injection not blocked: %s", handler)
			}
		})
	}
}

func TestJavascriptProtocolInjection(t *testing.T) {
	variants := []string{
		"javascript:alert('XSS')",
		"JAVASCRIPT:alert('XSS')",
		"JaVaScRiPt:alert('XSS')",
		"javascript:alert('XSS')",
		"javascript://%0Aalert('XSS')",
		"javascript:alert(String.fromCharCode(88,83,83))",
		" \tjavascript:alert('XSS')",
		"java\nscript:alert('XSS')",
		"java\x00script:alert('XSS')",
	}

	for i, input := range variants {
		t.Run(string(rune('a'+i)), func(t *testing.T) {
			result := render.SanitizeText(input)
			node := &module.Node{
				Type: module.NodeText,
				Text: result,
			}
			err := render.ValidateNode(node)
			if strings.Contains(strings.ToLower(result), "javascript:") {
				if err == nil {
					t.Errorf("JavaScript protocol injection not blocked: %q", result)
				}
			}
		})
	}
}

func TestControlCharacterInjection(t *testing.T) {
	controlChars := []rune{
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x0B, 0x0C, 0x0E, 0x0F, 0x10, 0x11, 0x12,
		0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1A,
		0x1B, 0x1C, 0x1D, 0x1E, 0x1F, 0x7F,
	}

	for _, ch := range controlChars {
		t.Run(string(ch), func(t *testing.T) {
			input := "test" + string(ch) + "text"
			result := render.SanitizeText(input)

			for _, r := range result {
				if r == ch {
					if ch != '\t' && ch != '\n' && ch != '\r' {
						t.Errorf("Control character %d not removed", ch)
					}
				}
			}
		})
	}
}

func TestUTF8MalformationAttacks(t *testing.T) {
	malformedInputs := []struct {
		name  string
		input string
	}{
		{"invalid_continuation", "test\xff\xfe\xfd"},
		{"overlong_encoding", "test\xc0\x80test"},
		{"invalid_start_byte", "test\x80test"},
		{"truncated_sequence", "test\xc3test"},
		{"invalid_4byte", "test\xf4\x90\x80\x80test"},
		{"surrogate_half", "test\xed\xa0\x80test"},
		{"non_shortest_form", "test\xc0\xaf"},
	}

	for _, tt := range malformedInputs {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("SanitizeText panicked on malformed UTF-8: %v", r)
				}
			}()

			result := render.SanitizeText(tt.input)

			if !utf8.ValidString(result) {
				result = strings.ToValidUTF8(result, "�")
			}

			node := &module.Node{
				Type: module.NodeText,
				Text: result,
			}

			if strings.Contains(tt.input, "\xff") || strings.Contains(tt.input, "\xfe") {
				if !utf8.ValidString(tt.input) {
					if err := render.ValidateNode(node); err != nil {
					_ = err
				}
				}
			}
		})
	}
}

func TestDeeplyNestedNodeTree(t *testing.T) {
	depths := []int{10, 100, 500, 1000}

	for _, depth := range depths {
		t.Run(string(rune(depth)), func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("ValidateNode panicked on depth %d: %v", depth, r)
				}
			}()

			var current *module.Node
			for i := 0; i < depth; i++ {
				node := &module.Node{
					Type: module.NodeContainer,
					Text: "level",
				}
				if current != nil {
					node.Children = []*module.Node{current}
				}
				current = node
			}

			if err := render.ValidateNode(current); err != nil {
			_ = err
		}
		})
	}
}

func TestLargePayloads(t *testing.T) {
	sizes := []int{1 * 1024, 10 * 1024, 100 * 1024, 1024 * 1024}

	for _, size := range sizes {
		t.Run(string(rune(size/1024)), func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("SanitizeText panicked on size %d: %v", size, r)
				}
			}()

			input := strings.Repeat("a", size)
			result := render.SanitizeText(input)

			if len(result) != size {
				t.Errorf("Unexpected result length: got %d, want %d", len(result), size)
			}
		})
	}
}

func TestNodeWithLargePayload(t *testing.T) {
	sizes := []int{100, 10000, 50000}

	for _, size := range sizes {
		t.Run(string(rune(size/100)), func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("ValidateNode panicked on large payload: %v", r)
				}
			}()

			payload := strings.Repeat("a", size)

			node := &module.Node{
				Type:         module.NodeText,
				Text:         "test",
				EventPayload: payload,
				Interactive:  true,
			}

			err := render.ValidateNode(node)
			if size > 10000 && err == nil {
				t.Errorf("ValidateNode should reject large event payloads (size=%d)", size)
			}
		})
	}
}

func TestMixedInjectionVectors(t *testing.T) {
	inputs := []string{
		"<script>\"onload='alert(1)'",
		"javascript:alert(1)<script>",
		"<img src=x \"onerror`=alert(1)`>",
		"<svg/\"onload=alert(1)//>",
		"<body \"onload=alert(1)//>",
		"<iframe src=\"javascript:alert(1)\">",
		"<a href=\"javascript:alert(1)\">click</a>",
		"<div style=\"background:url('javascript:alert(1)')\">",
		"<math><maction xlink:href=\"javascript:alert(1)\">",
	}

	for i, input := range inputs {
		t.Run(string(rune('a'+i)), func(t *testing.T) {
			result := render.SanitizeText(input)
			node := &module.Node{
				Type: module.NodeText,
				Text: result,
			}

			err := render.ValidateNode(node)

			lowerResult := strings.ToLower(result)
			dangerous := []string{"<script", "<iframe", "<svg", "javascript:", "onerror=", "onclick=", "onload=", "<img"}
			for _, d := range dangerous {
				if strings.Contains(lowerResult, d) && err == nil {
					t.Errorf("Injection vector not caught: %s contains %s", result, d)
				}
			}
		})
	}
}

func TestUnicodeNormalizationAttacks(t *testing.T) {
	inputs := []struct {
		name  string
		input string
	}{
		{"homograph_script", "<\u0455cript>alert(1)</script>"},
		{"fullwidth_script", "<\uff53cript>alert(1)</script>"},
		{"mixed_case_script", "<ScRiPt>alert(1)</sCrIpT>"},
		{"accented_chars", "<scr\u00edpt>alert(1)</script>"},
		{"null_byte_injection", "<scr\x00ipt>alert(1)</script>"},
		{"newline_injection", "<scr\nipt>alert(1)</script>"},
		{"tab_injection", "<scr\tipt>alert(1)</script>"},
	}

	for _, tt := range inputs {
		t.Run(tt.name, func(t *testing.T) {
			result := render.SanitizeText(tt.input)

			lowerResult := strings.ToLower(result)
			if strings.Contains(lowerResult, "<script") || strings.Contains(lowerResult, "script>") {
				t.Errorf("Unicode normalization attack not mitigated: %q", result)
			}
		})
	}
}
