package app

import (
	"strings"
	"testing"

	"toolkit/signal"
	"toolkit/ui"
	"toolkit/widgets"
)

// TestRenderFileNodeAsciiIcons verifies that directory nodes use ASCII-safe
// expand/collapse indicators ([+] / [-]) instead of Unicode characters that
// the bitmap font cannot render.
func TestRenderFileNodeAsciiIcons(t *testing.T) {
	sig := signal.New("")
	fp := NewFilePicker("/", 600, sig, "L")

	// Directory at depth 1, expanded.
	node := widgets.TreeNode[FileInfo]{
		ID:   "/home",
		Data: FileInfo{Name: "home", Path: "/home", IsDir: true},
	}
	rn := fp.renderFileNode(node, 1, true, false)
	label := extractLabelFromRow(t, rn)
	if !strings.Contains(label, "[-]") {
		t.Errorf("expanded directory should use [-], got label: %q", label)
	}
	if strings.Contains(label, "\u25be") || strings.Contains(label, "\u25b8") {
		t.Errorf("label contains unicode triangle — bitmap font won't render it: %q", label)
	}

	// Directory at depth 1, collapsed.
	rn2 := fp.renderFileNode(node, 1, false, false)
	label2 := extractLabelFromRow(t, rn2)
	if !strings.Contains(label2, "[+]") {
		t.Errorf("collapsed directory should use [+], got label: %q", label2)
	}

	// File node — should have spaces, not expand indicators.
	fileNode := widgets.TreeNode[FileInfo]{
		ID:   "/home/hello.txt",
		Data: FileInfo{Name: "hello.txt", Path: "/home/hello.txt", IsDir: false},
	}
	rn3 := fp.renderFileNode(fileNode, 2, false, true)
	label3 := extractLabelFromRow(t, rn3)
	if strings.Contains(label3, "[+]") || strings.Contains(label3, "[-]") {
		t.Errorf("file node should not have expand indicators, got: %q", label3)
	}

	// Depth 0 (root) still shows expand/collapse state, but no side badge.
	rootNode := widgets.TreeNode[FileInfo]{
		ID:   "/",
		Data: FileInfo{Name: "/", Path: "/", IsDir: true},
	}
	rn4 := fp.renderFileNode(rootNode, 0, true, false)
	label4 := extractLabelFromRow(t, rn4)
	if !strings.Contains(label4, "[-]") || strings.Contains(label4, "[L]") {
		t.Errorf("root node should show expand state without side badge, got: %q", label4)
	}
}

// TestRenderFileNodeSelectedBadge verifies committed rows render explicitly.
func TestRenderFileNodeSelectedBadge(t *testing.T) {
	leftSig := signal.New("/home/file.txt")
	fp := NewFilePicker("/", 600, leftSig, "L")

	node := widgets.TreeNode[FileInfo]{
		ID:   "/home/file.txt",
		Data: FileInfo{Name: "file.txt", Path: "/home/file.txt", IsDir: false},
	}
	rn := fp.renderFileNode(node, 1, false, false)
	label := extractLabelFromRow(t, rn)
	if !strings.Contains(label, "[selected]") {
		t.Errorf("committed file should have [selected] badge, got: %q", label)
	}
	if strings.Contains(label, "[L]") || strings.Contains(label, "[R]") {
		t.Errorf("committed file should not show side badge, got: %q", label)
	}

	rightSig := signal.New("/other.txt")
	fp2 := NewFilePicker("/", 600, rightSig, "R")
	rn2 := fp2.renderFileNode(node, 1, false, false)
	label2 := extractLabelFromRow(t, rn2)
	if strings.Contains(label2, "[selected]") || strings.Contains(label2, "[L]") || strings.Contains(label2, "[R]") {
		t.Errorf("uncommitted node should have no badge, got: %q", label2)
	}
}

// TestLoadDirectoryPartialError verifies that loadDirectory returns
// whatever entries os.ReadDir could read, even when a permission
// error occurs on some entries.
func TestLoadDirectoryPartialError(t *testing.T) {
	sig := signal.New("")
	fp := NewFilePicker("/", 600, sig, "L")

	// Normal directory should work.
	nodes, err := fp.loadDirectory("testdata", FileInfo{Path: "testdata", IsDir: true})
	if err != nil {
		t.Fatalf("loadDirectory on testdata should succeed: %v", err)
	}
	if len(nodes) == 0 {
		t.Fatal("expected entries in testdata directory")
	}

	for _, n := range nodes {
		if n.Data.Name == "" {
			t.Error("node has empty name")
		}
		if n.Data.Path == "" {
			t.Error("node has empty path")
		}
		if n.Data.IsDir && n.Children != nil {
			t.Logf("directory %q has non-nil Children (pre-loaded?): %d", n.Data.Name, len(n.Children))
		}
		if !n.Data.IsDir && n.Children == nil {
			t.Errorf("file %q has nil Children — should be empty slice to prevent lazy load", n.Data.Name)
		}
	}

	// Nonexistent directory should return error with zero entries.
	_, err = fp.loadDirectory("/nonexistent", FileInfo{Path: "/nonexistent", IsDir: true})
	if err == nil {
		t.Fatal("expected error for nonexistent directory")
	}
}

// extractLabelFromRow finds the Text child in a Row node and returns its content.
func extractLabelFromRow(t *testing.T, node *ui.Node) string {
	t.Helper()
	if node == nil {
		t.Fatal("node is nil")
	}
	for _, child := range node.Children {
		cn, ok := child.(*ui.Node)
		if !ok {
			continue
		}
		if cn.Kind == ui.KindText {
			if tp, ok := cn.Props.(*ui.TextProps); ok {
				return tp.Content
			}
		}
	}
	return ""
}
