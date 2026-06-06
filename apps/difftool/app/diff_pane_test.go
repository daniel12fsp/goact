package app

import (
	"testing"

	"toolkit/signal"
)

func TestDiffPaneRenderingDefault(t *testing.T) {
	result := signal.New[*DiffResult](nil)
	offset := signal.New(0)
	state := NewDiffState(result, offset, 600, NewDiffEngine())

	pane := NewDiffPane(result, offset, 600, paneLeft, state)
	node := pane.Render(nil)

	if node == nil {
		t.Fatal("expected node")
	}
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
	state := NewDiffState(result, offset, 600, NewDiffEngine())

	pane := NewDiffPane(result, offset, 600, paneLeft, state)
	node := pane.Render(nil)

	if node == nil {
		t.Fatal("expected node")
	}
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(node.Children))
	}
}

func TestDiffPaneRenderingIdenticalEmpty(t *testing.T) {
	result := signal.New(&DiffResult{
		LeftFile:  "a.txt",
		RightFile: "b.txt",
		Lines:     nil,
		Status:    DiffStatusIdentical,
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 600, NewDiffEngine())

	pane := NewDiffPane(result, offset, 600, paneLeft, state)
	node := pane.Render(nil)

	if node == nil {
		t.Fatal("expected node")
	}
	// Message text should be "Files are identical (empty)."
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(node.Children))
	}
}

func TestDiffPaneRenderingIdenticalNonEmpty(t *testing.T) {
	result := signal.New(&DiffResult{
		LeftFile:  "a.txt",
		RightFile: "b.txt",
		Status:    DiffStatusIdentical,
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "hello", RightText: "hello"},
			{Op: DiffContext, LeftLineNo: 2, RightLineNo: 2, LeftText: "world", RightText: "world"},
		},
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 600, NewDiffEngine())

	pane := NewDiffPane(result, offset, 600, paneLeft, state)
	node := pane.Render(nil)

	if node == nil {
		t.Fatal("expected node")
	}
	// Should render both context lines, not a message.
	if len(node.Children) != 2 {
		t.Fatalf("expected 2 line rows for identical non-empty, got %d", len(node.Children))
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
	state := NewDiffState(result, offset, 600, NewDiffEngine())

	pane := NewDiffPane(result, offset, 600, paneLeft, state)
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
	state := NewDiffState(result, offset, 200, NewDiffEngine())

	pane := NewDiffPane(result, offset, 200, paneLeft, state)
	node := pane.Render(nil)

	if node.Children != nil {
		t.Logf("visible children: %d", len(node.Children))
	}
}

func TestDiffPaneSelectedChunkBorder(t *testing.T) {
	result := signal.New(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffContext, LeftLineNo: 1, RightLineNo: 1, LeftText: "ctx1", RightText: "ctx1"},
			{Op: DiffModified, LeftLineNo: 2, RightLineNo: 2, LeftText: "old", RightText: "new"},
			{Op: DiffContext, LeftLineNo: 3, RightLineNo: 3, LeftText: "ctx2", RightText: "ctx2"},
		},
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 600, NewDiffEngine())
	state.DetectChunks()
	state.SelectChunk(0)

	pane := NewDiffPane(result, offset, 600, paneLeft, state)
	node := pane.Render(nil)
	if node == nil {
		t.Fatal("expected node")
	}
	// Each line row should be rendered.
	if len(node.Children) != 3 {
		t.Fatalf("expected 3 line rows, got %d", len(node.Children))
	}
}

func TestDiffPaneSelectedChunkNone(t *testing.T) {
	result := signal.New(&DiffResult{
		Lines: []DiffLine{
			{Op: DiffModified, LeftLineNo: 1, RightLineNo: 1, LeftText: "a", RightText: "b"},
		},
	})
	offset := signal.New(0)
	state := NewDiffState(result, offset, 600, NewDiffEngine())
	state.DetectChunks()
	// Don't select any chunk — no border.

	pane := NewDiffPane(result, offset, 600, paneLeft, state)
	node := pane.Render(nil)
	if node == nil {
		t.Fatal("expected node")
	}
	if len(node.Children) != 1 {
		t.Fatalf("expected 1 line, got %d", len(node.Children))
	}
}
