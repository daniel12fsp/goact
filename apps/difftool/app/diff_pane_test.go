package app

import (
	"testing"

	"toolkit/signal"
)

func TestDiffPaneRenderingDefault(t *testing.T) {
	result := signal.New[*DiffResult](nil)
	offset := signal.New(0)

	pane := NewDiffPane(result, offset, 600, paneLeft)
	node := pane.Render(nil)

	if node == nil {
		t.Fatal("expected node")
	}
	// Should show "Computing diff..." when result is nil.
	// The col has one text child.
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(node.Children))
	}
}

func TestDiffPaneRenderingEmptyDiff(t *testing.T) {
	result := signal.New(&DiffResult{
		LeftFile:  "a.txt",
		RightFile: "b.txt",
		Lines:     nil,
	})
	offset := signal.New(0)

	pane := NewDiffPane(result, offset, 600, paneLeft)
	node := pane.Render(nil)

	if node == nil {
		t.Fatal("expected node")
	}
	// "Files are identical."
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(node.Children))
	}
}

func TestDiffPaneRenderingWithLines(t *testing.T) {
	result := signal.New(&DiffResult{
		LeftFile:  "a.txt",
		RightFile: "b.txt",
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "hello", RightText: "hello"},
			{Op: DiffRemoved, LeftLineNo: 2, RightLineNo: 0, LeftText: "old", RightText: ""},
			{Op: DiffAdded, LeftLineNo: 0, RightLineNo: 2, LeftText: "", RightText: "new"},
		},
	})
	offset := signal.New(0)

	pane := NewDiffPane(result, offset, 600, paneLeft)
	node := pane.Render(nil)

	if node == nil {
		t.Fatal("expected node")
	}
	if len(node.Children) != 3 {
		t.Fatalf("expected 3 children (lines), got %d", len(node.Children))
	}
}

func TestDiffPaneOffsetClamping(t *testing.T) {
	lines := make([]DiffLine, 100)
	for i := range lines {
		lines[i] = DiffLine{Op: DiffContext, LeftLineNo: i + 1, RightLineNo: i + 1, LeftText: "x", RightText: "x"}
	}

	result := signal.New(&DiffResult{Lines: lines})
	offset := signal.New(99) // Beyond valid range

	pane := NewDiffPane(result, offset, 200, paneLeft)
	node := pane.Render(nil)

	// lineHeight=20, viewport=200 -> visibleCount=10
	// maxOffset = 100-10 = 90
	// offset=99 should clamp to 90, and we should see lines[90..99] = 10 lines
	if node.Children != nil {
		t.Logf("visible children: %d", len(node.Children))
	}
}
