---
name: debug-visual
description: Debug blank/invisible UI output in the toolkit rendering pipeline. Use when the screen is blank, panels show nothing, or rendered text/images are invisible despite correct render tree and layout.
---

# Debug Visual Pipeline

Systematic methodology for debugging when UI renders blank or invisible despite correct render tree and layout dimensions.

## Pipeline Layers (verify in order)

```
Render Tree → Layout (Positioned Nodes) → Draw Ops → Rasterizer → Pixel Buffer
```

Each layer transforms output. A bug at any layer means downstream layers inherit broken input. Verify each layer independently before moving down.

## Step 1: Integration Test With Real Input

Write a test that exercises the EXACT user scenario. Don't use stubs or mock engines — use real files, real diff engines, real everything.

```go
func TestMyViewWithRealFiles(t *testing.T) {
    m := NewMyViewWithFiles("testdata/a.txt", "testdata/b.txt", 600)
    m.view.Set(MyViewDiff)

    vp := flex.Rect{Width: 960, Height: 600}
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Trigger Mount + async computation.
    imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))
    node := m.Render(vp)
    ui.Convert(node, ctx, imgLoader)

    // Wait for async goroutines to finish.
    deadline := time.After(2 * time.Second)
    for !isReady(m) {
        select {
        case <-deadline:
            t.Fatal("async computation timed out")
        default:
        }
        time.Sleep(10 * time.Millisecond)
    }

    // Re-render to pick up computed results.
    node2 := m.Render(vp)
    tree, _ := ui.Convert(node2, ctx, imgLoader)
    ...
}
```

Key pattern: `Render → Convert(wait) → wait → Render → Convert(verify)` — the first Convert triggers Mount, the second picks up async results.

## Step 2: Verify Render Tree

Check that text-bearing nodes exist in the tree and have non-empty text:

```go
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
```

If text is missing from the render tree, the bug is in Component.Render() or ui.Convert(). Don't proceed until text is present.

## Step 3: Verify Layout

Check positioned nodes have non-zero dimensions in the expected area:

```go
positioned, _ := layout.LayoutNode(&tree.Root, vp)
for _, pn := range positioned {
    r := pn.Rect
    if r.X >= expectedX && r.X < expectedX+expectedW &&
       r.Y >= expectedY && r.Y < expectedY+expectedH {
        if pn.Node.Text != "" {
            if r.Width > 0 && r.Height > 0 {
                t.Logf("text node: %q at {x:%.0f y:%.0f w:%.0f h:%.0f}",
                    pn.Node.Text, r.X, r.Y, r.Width, r.Height)
            } else {
                t.Errorf("ZERO-AREA text node: %q at {x:%.0f y:%.0f w:%.0f h:%.0f}",
                    pn.Node.Text, r.X, r.Y, r.Width, r.Height)
            }
        }
    }
}
```

If positioned nodes show correct text and dimensions, the bug is downstream. If zero-area, check flex item props (FlexItem, ItemHeight, etc.) in the Component's Render method.

## Step 4: Verify Draw Ops

Check that text draw ops exist with correct data and style:

```go
ops := layout.BuildDrawOps(positioned)
for _, op := range ops {
    if op.Kind == layout.DrawOpText {
        t.Logf("text op: rect={x:%.0f y:%.0f w:%.0f h:%.0f} style=%q data=%q",
            op.Rect.X, op.Rect.Y, op.Rect.Width, op.Rect.Height,
            op.Style, fmt.Sprint(op.Data))
    }
}
```

Also verify style resolution:
```go
rs, ok := styles.DefaultRegistry().Resolve(op.Style)
t.Logf("style: fg=%+v bg=%+v fontsize=%.1f fontfamily=%q",
    rs.Foreground, rs.Background, rs.FontSize, rs.FontFamily)
```

## Step 5: Isolate Rasterizer (Diff Working vs Broken)

Extract a single text op from the failing scenario and replay it through a FRESH rasterizer:

```go
// Find one text op from the failing ops.
var replayOps []layout.DrawOp
for _, op := range ops {
    if op.Kind == layout.DrawOpText && fmt.Sprint(op.Data) == "expected text" {
        replayOps = append(replayOps, op)
        break
    }
}

// Replay through fresh rasterizer.
rast := renderhless.NewRasterizer(styles.DefaultRegistry(), font.BitmapProvider())
buf := rast.Snapshot(200, 100, replayOps)

// Check specific glyph pixels.
bright := countBrightPixels(buf, 50, 28, 8, 8)
t.Logf("replay bright pixels: %d (expected > 10)", bright)
```

- If replay WORKS: the draw ops are valid. Bug is in the FULL op sequence (paint order, clipping, masking).
- If replay FAILS: the draw ops themselves are wrong (bad style, missing font, wrong Kind).

## Step 6: Inspect Full Op Sequence

When isolated ops work but full sequence fails, the problem is paint order or clipping.

### Check for missing ClipPop

Stack nodes emit `DrawOpClip` (kind=4) and MUST emit `DrawOpClipPop` (kind=5). Count ops by kind:

```go
kindCounts := map[layout.DrawOpKind]int{}
for _, op := range ops {
    kindCounts[op.Kind]++
}
t.Logf("op kinds: %v", kindCounts)
```

If kind=4 exists but kind=5 is missing, a clip is pushed but never popped, clipping all subsequent ops. This is a framework bug in `layout/draw.go` — add the missing `DrawOpClipPop`.

### Check for background rects covering text

Dump ops near the text region and check the order:

```go
for _, op := range ops {
    y := int(op.Rect.Y)
    if y >= textY && y <= textY + textH {
        t.Logf("op: kind=%d rect={x:%.0f y:%.0f w:%.0f h:%.0f} data=%v",
            op.Kind, op.Rect.X, op.Rect.Y, op.Rect.Width, op.Rect.Height,
            fmt.Sprint(op.Data))
    }
}
```

Background rects (kind=0) with non-transparent fill drawn AFTER text ops will cover the text.

## Step 7: Pixel-Level Verification

Check exact pixel positions where glyphs should render:

```go
func countBright(pixels []byte, width, x, y, w, h int) int {
    c := 0
    for dy := 0; dy < h; dy++ {
        for dx := 0; dx < w; dx++ {
            idx := ((y+dy)*width + (x+dx)) * 4
            if idx+2 >= len(pixels) { continue }
            r, g, b := pixels[idx], pixels[idx+1], pixels[idx+2]
            if r > 150 || g > 150 || b > 150 { c++ }
        }
    }
    return c
}
```

Glyph position calculation:
- baseline = rect.Y + font.Ascent
- drawY = baseline - glyph.BearingY

For the bitmap font (8x8, ascent=6, bearingY=6): drawY = rect.Y + 6 - 6 = rect.Y.

## Headless Snapshot Baseline

Save a reference PNG for regression testing:

```go
if os.Getenv("UPDATE_BASELINE") != "" {
    rast := renderhless.NewRasterizer(styles.DefaultRegistry(), font.BitmapProvider())
    buf := rast.Snapshot(int(vp.Width), int(vp.Height), ops)
    pngPath := filepath.Join("testdata", "myview_baseline.png")
    if err := renderhless.SavePNG(buf, pngPath); err != nil {
        t.Fatalf("SavePNG: %v", err)
    }
}
```

Run with `UPDATE_BASELINE=1 go test -run MyBaselineTest -count=1`.

## Common Root Causes (by layer)

| Layer | Common Bug | Check |
|---|---|---|
| Render Tree | Component returns nil/empty | `findRenderText` |
| Render Tree | Async result not propagated | Wait + re-render |
| Layout | Zero width/height | Missing FlexItem/ItemHeight |
| Layout | Stack positions all at same y:0 | Stack doesn't handle Row children |
| Draw Ops | Text op has wrong Kind/no Data | `op.Kind != DrawOpText` |
| Draw Ops | Style resolves to transparent fg | `rs.Foreground` alpha check |
| Op Sequence | Clip without ClipPop | Kind counts: 4 present, 5 missing |
| Op Sequence | Background rect after text | Op order inspection |
| Rasterizer | Font not loading | `face == nil` in getFontFace |
| Rasterizer | Wrong font family | Style.FontFamily resolves to unknown name |
