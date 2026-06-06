package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"toolkit/core"
	"toolkit/flex"
	"toolkit/font"
	fontsystem "toolkit/font/system"
	toolkitimage "toolkit/image"
	"toolkit/layout"
	"toolkit/render"
	renderhless "toolkit/renderer/headless"
	"toolkit/styles"
	"toolkit/ui"
)

func countRenderNodes(rn *render.RenderNode) int {
	if rn == nil {
		return 0
	}
	count := 0
	for i := range rn.Children {
		count += countRenderNodes(&rn.Children[i])
	}
	if rn.Text != "" {
		count++
	}
	return count
}

func findRenderText(rn *render.RenderNode, substr string) bool {
	if rn == nil {
		return false
	}
	if containsStr(rn.Text, substr) {
		return true
	}
	for i := range rn.Children {
		if findRenderText(&rn.Children[i], substr) {
			return true
		}
	}
	return false
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func findTextContent(n *ui.Node, substr string) bool {
	if n == nil {
		return false
	}
	for _, child := range n.Children {
		cn, ok := child.(*ui.Node)
		if !ok {
			continue
		}
		if cn.Kind == ui.KindText {
			if tp, ok := cn.Props.(*ui.TextProps); ok {
				if containsStr(tp.Content, substr) {
					return true
				}
			}
		}
		if findTextContent(cn, substr) {
			return true
		}
	}
	return false
}

// TestMeldRenderThroughConvert verifies the full rendering pipeline
// after an expand via Right arrow.
func TestMeldRenderThroughConvert(t *testing.T) {
	tmpDir := t.TempDir()
	for i := range 10 {
		os.WriteFile(filepath.Join(tmpDir, "file_"+string(rune('a'+i))), []byte("x"), 0o644)
	}

	m := NewMeld(tmpDir, 600)
	fp := m.LeftPicker()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fp.Tree().Mount(ctx)
	defer fp.Tree().Unmount()

	vp := flex.Rect{Width: 960, Height: 600}

	// Before expand: convert and count rendered nodes.
	node := m.Render(vp)
	beforeTree, _ := ui.Convert(node, ctx, nil)
	beforeCount := countRenderNodes(&beforeTree.Root)
	t.Logf("render nodes before expand: %d", beforeCount)
	if beforeCount < 2 {
		t.Fatalf("expected at least 2 render nodes (status bar + panes), got %d", beforeCount)
	}

	// Expand via Right arrow on left picker.
	fp.HandleEvent(core.Event{
		Type: core.EventKeyDown,
		Data: core.KeyEventData{Key: "ArrowRight"},
	})
	time.Sleep(100 * time.Millisecond)

	if fp.Tree().Data()[0].Children == nil {
		t.Fatal("children not loaded after expand")
	}
	if len(fp.Tree().Data()[0].Children) != 10 {
		t.Fatalf("expected 10 children, got %d", len(fp.Tree().Data()[0].Children))
	}

	if !fp.Tree().IsExpanded(tmpDir) {
		t.Fatal("root should be expanded after Right arrow")
	}

	totalLines := fp.Tree().TotalLines()
	t.Logf("total lines in tree: %d", totalLines)
	if totalLines < 11 {
		t.Fatalf("expected at least 11 lines (root + 10 children), got %d", totalLines)
	}

	// Render again after expand.
	node2 := m.Render(vp)
	afterTree, _ := ui.Convert(node2, ctx, nil)
	afterCount := countRenderNodes(&afterTree.Root)
	t.Logf("render nodes after expand: %d", afterCount)

	if afterCount < beforeCount+5 {
		t.Fatalf("expected significantly more render nodes after expand (got %d vs %d)",
			afterCount, beforeCount)
	}

	for i := range 5 {
		name := "file_" + string(rune('a'+i))
		if !findRenderText(&afterTree.Root, name) {
			t.Errorf("file %q not found in converted render tree after expand", name)
		}
	}
}

// TestMeldStatusBarShowsSelection verifies that selecting files updates
// the status bar text.
func TestMeldStatusBarShowsSelection(t *testing.T) {
	m := NewMeld("/", 600)
	vp := flex.Rect{Width: 960, Height: 600}

	// Before selection.
	node := m.Render(vp)
	if !findTextContent(node, "Select files or directories") {
		t.Error("status bar should show 'Select files or directories'")
	}

	// Set left path.
	m.LeftPath().Set("/tmp/a.txt")
	node = m.Render(vp)
	if !findTextContent(node, "/tmp/a.txt") {
		t.Error("status bar should show left path")
	}
	if !findTextContent(node, "Select right file") {
		t.Error("status bar should prompt for right file after left is set")
	}

	// Set right path.
	m.RightPath().Set("/tmp/b.txt")
	node = m.Render(vp)
	if !findTextContent(node, "Right:") {
		t.Error("status bar should show 'Right:' when both files set")
	}
	if !findTextContent(node, "Enter to compare") {
		t.Error("status bar should show 'Enter to compare' when both set")
	}
}

// TestMeldDiffViewRendersHeader verifies the diff view renders file names
// in the header bar.
func TestMeldDiffViewRendersHeader(t *testing.T) {
	m := NewMeld("/", 600)

	m.LeftPath().Set("/tmp/a.txt")
	m.RightPath().Set("/tmp/b.txt")
	m.View().Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	node := m.Render(vp)

	if !findTextContent(node, "/tmp/a.txt") {
		t.Error("diff header should show left file name")
	}
	if !findTextContent(node, "/tmp/b.txt") {
		t.Error("diff header should show right file name")
	}
	if !findTextContent(node, "vs") {
		t.Error("diff header should show 'vs'")
	}
}

// TestMeldRenderShowsDualPanes verifies picker view renders two panes.
func TestMeldRenderShowsDualPanes(t *testing.T) {
	m := NewMeld("/", 600)
	vp := flex.Rect{Width: 960, Height: 600}

	node := m.Render(vp)
	if node == nil {
		t.Fatal("expected node from render")
	}

	// The picker row (second child of top Col) should contain left and right panes.
	if len(node.Children) < 2 {
		t.Fatal("expected at least 2 top-level children")
	}

	// Verify both pickers have tree data.
	leftData := m.LeftPicker().Tree().Data()
	rightData := m.RightPicker().Tree().Data()
	if len(leftData) != 1 || len(rightData) != 1 {
		t.Fatal("both left and right pickers should have tree data")
	}
}

// TestMeldDiffViewSnapshotBaseline renders the diff view with real files
// through the headless rasterizer and verifies visible text output.
func TestMeldDiffViewSnapshotBaseline(t *testing.T) {
	m := NewMeldWithFiles("testdata/file_a.txt", "testdata/file_b.txt", 600)
	m.view.Set(MeldViewDiff)

	vp := flex.Rect{Width: 960, Height: 600}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))

	node := m.Render(vp)
	ui.Convert(node, ctx, imgLoader)

	deadline := time.After(2 * time.Second)
	for m.Diff() == nil || m.Diff().Result().Get() == nil {
		select {
		case <-deadline:
			t.Fatal("timed out waiting for async diff computation")
		default:
		}
		time.Sleep(10 * time.Millisecond)
	}

	node2 := m.Render(vp)
	tree, _ := ui.Convert(node2, ctx, imgLoader)
	positioned, _ := layout.LayoutNode(&tree.Root, vp)
	ops := layout.BuildDrawOps(positioned)

	// Match the X11 runtime font provider: system fonts first, bitmap fallback.
	fp := resolveTestFontProvider()
	rast := renderhless.NewRasterizer(styles.DefaultRegistry(), fp)
	buf := rast.Snapshot(int(vp.Width), int(vp.Height), ops)
	if buf == nil {
		t.Fatal("rasterizer snapshot returned nil")
	}

	// Verify visible text in the left pane at known glyph positions.
	b1 := countBright(buf.Pixels, int(vp.Width), 28, 40, 8)
	b3 := countBright(buf.Pixels, int(vp.Width), 68, 40, 8)
	t.Logf("bright pixels: line1=%d line3=%d", b1, b3)
	if b1 < 10 || b3 < 10 {
		t.Errorf("diff text not visible: line1=%d line3=%d", b1, b3)
	}

	if os.Getenv("UPDATE_BASELINE") != "" {
		pngPath := filepath.Join("testdata", "diff_baseline.png")
		if err := renderhless.SavePNG(buf, pngPath); err != nil {
			t.Fatalf("SavePNG: %v", err)
		}
		t.Logf("baseline written to %s", pngPath)
	}
}

// resolveTestFontProvider mirrors framework.resolveFontProvider to match X11 rendering.
func resolveTestFontProvider() font.Provider {
	sp := fontsystem.NewProvider()
	if len(sp.Available()) > 0 {
		return sp
	}
	return font.BitmapProvider()
}

func countBright(pixels []byte, width, y, w, h int) int {
	const x = 50
	c := 0
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			idx := ((y+dy)*width + (x + dx)) * 4
			if idx+2 >= len(pixels) {
				continue
			}
			r, g, b := pixels[idx], pixels[idx+1], pixels[idx+2]
			if r > 150 || g > 150 || b > 150 {
				c++
			}
		}
	}
	return c
}
