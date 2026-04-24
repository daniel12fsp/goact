package components

import "testing"

func TestBuildTextHighlightNode_SplitsAndStylesSelection(t *testing.T) {
	base := RenderStyle{Color: &RenderColor{R: 1, G: 2, B: 3, A: 255}, FontSize: 12, Width: 200, Background: &RenderColor{R: 9, G: 9, B: 9, A: 255}, BorderWidth: 1}
	highlight := RenderStyle{Background: &RenderColor{R: 20, G: 40, B: 60, A: 255}, Color: &RenderColor{R: 255, G: 255, B: 255, A: 255}}

	node := BuildTextHighlightNode("hello", 3, 5, base, highlight)
	if node == nil {
		t.Fatal("expected node")
	}
	if node.Type != RenderNodeContainer {
		t.Fatalf("node type = %d, want container", node.Type)
	}
	if node.Style.Background != nil {
		t.Fatal("expected container not to carry block background")
	}
	if node.Style.Width != 0 {
		t.Fatalf("container width = %d, want 0", node.Style.Width)
	}
	if len(node.Children) != 2 {
		t.Fatalf("children = %d, want 2", len(node.Children))
	}
	if node.Children[0].Text != "hel" {
		t.Fatalf("prefix text = %q, want hel", node.Children[0].Text)
	}
	if node.Children[1].Text != "lo" {
		t.Fatalf("selected text = %q, want lo", node.Children[1].Text)
	}
	if node.Children[1].Style.Background == nil {
		t.Fatal("expected selected segment background")
	}
}

func TestBuildTextHighlightNode_InvalidRangeFallsBackToTextNode(t *testing.T) {
	base := RenderStyle{Color: &RenderColor{R: 1, G: 2, B: 3, A: 255}, Width: 120, Background: &RenderColor{R: 9, G: 9, B: 9, A: 255}, BorderWidth: 1}
	highlight := RenderStyle{Background: &RenderColor{R: 20, G: 40, B: 60, A: 255}}

	node := BuildTextHighlightNode("abc", 2, 2, base, highlight)
	if node == nil {
		t.Fatal("expected node")
	}
	if node.Type != RenderNodeText {
		t.Fatalf("node type = %d, want text", node.Type)
	}
	if node.Style.Width != 120 {
		t.Fatalf("style width = %d, want 120", node.Style.Width)
	}
}
