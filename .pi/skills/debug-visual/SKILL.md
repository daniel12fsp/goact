---
name: debug-visual
description: Debug blank/invisible UI output in the toolkit rendering pipeline. Use when the screen is blank, panels show nothing, or rendered text/images are invisible despite correct render tree and layout.
---

# Debug Visual Pipeline

Systematic methodology for debugging when UI renders blank or invisible despite correct render tree and layout dimensions.

## Architecture

The pipeline has TWO rasterizer backends that share the same Render Tree → Layout → Draw Ops pipeline but execute DIFFERENT pixel generation code:

```
Render Tree → Layout (Positioned Nodes) → Draw Ops → Rasterizer → Pixel Buffer
                                                          ├── Headless (renderer/headless/renderer.go)
                                                          └── X11      (renderer/x11/raster.go)
```

A bug may appear in one rasterizer but not the other. When headless tests pass but X11 shows blank/invisible output, the bug is in the X11 rasterizer's text rendering, font resolution, or clip handling.

**Core principle:** Start by testing through BOTH rasterizers. If they diverge, the diff points to the exact rasterizer-specific code path.

## Step 0: Check Which Rasterizer Is Affected

Write a test that runs the EXACT scenario through the headless rasterizer:

```go
func TestMyViewHeadless(t *testing.T) {
    m := NewMyViewWithFiles("testdata/a.txt", "testdata/b.txt", 600)
    m.view.Set(MyViewDiff)

    vp := flex.Rect{Width: 960, Height: 600}
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    imgLoader := toolkitimage.NewLoader(toolkitimage.DefaultProvider(0))
    node := m.Render(vp)
    ui.Convert(node, ctx, imgLoader)

    // Wait for async goroutines.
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

    positioned, _ := layout.LayoutNode(&tree.Root, vp)
    ops := layout.BuildDrawOps(positioned)

    fp := resolveTestFontProvider()
    rast := renderhless.NewRasterizer(styles.DefaultRegistry(), fp)
    buf := rast.Snapshot(int(vp.Width), int(vp.Height), ops)

    // Verify text is visible in the pixel buffer.
    b := countBrightPixels(buf, int(vp.Width), expectedY, expectedX, 20, 8)
    if b < 10 {
        t.Errorf("BUG in headless: text invisible at (%d,%d)", expectedX, expectedY)
    }

    if os.Getenv("UPDATE_BASELINE") != "" {
        renderhless.SavePNG(buf, "testdata/myview_baseline.png")
    }
}
```

- **If headless PASSES but X11 is blank:** the bug is in the X11 rasterizer (font, clip, color). Go to Step 5.
- **If headless FAILS:** the bug is upstream (render tree, layout, draw ops). Go to Step 1.
- **If BOTH fail:** use the headless path to debug faster, then verify the fix in X11.

## Step 1: Verify Render Tree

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

## Step 2: Verify Layout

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

## Step 3: Verify Draw Ops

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

## Step 4: Isolate Rasterizer (Headless)

Extract a single text op from the failing scenario and replay it through a FRESH headless rasterizer:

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

- If replay WORKS: the draw ops are valid. Bug is in the FULL op sequence (paint order, clipping, masking) or in the X11 rasterizer. Go to Step 5 or Step 6.
- If replay FAILS: the draw ops themselves are wrong (bad style, missing font, wrong Kind).

## Step 5: Debug X11 Rasterizer (headless passes, X11 blank)

When headless renders text correctly but X11 shows blank/invisible output, check these in order:

### 5a: Check font provider is set

The X11 rasterizer must have a `fontProvider` set. Without it, `rasterizeText` returns nil silently:

```go
// In the X11 renderer setup:
if rast.fontProvider == nil {
    t.Fatal("X11 rasterizer has no font provider — SetFontProvider was never called")
}
```

### 5b: Check font family resolution matches headless

The X11 rasterizer must resolve font family/size from the style, NOT hardcode values. Verify the resolved font exists:

```go
fontFamily, fontSize := rast.resolveFont(op.Style)
t.Logf("X11 resolved font: family=%q size=%.1f", fontFamily, fontSize)

face := rast.getFontFace(fontFamily, fontSize)
if face == nil {
    t.Fatalf("X11 font face is nil for family=%q size=%.1f. Check fontProvider.Available(): %v",
        fontFamily, fontSize, rast.fontProvider.Available())
}
```

If `face == nil`, the font family doesn't exist in the provider. The fallback chain is: style.FontFamily → defaultFontCandidates (arial, dejavu sans, liberation sans, helvetica, noto sans) → first available → "bitmap".

### 5c: Capture X11 window snapshot and compare to headless

The X11 renderer has `CaptureWindow()` which reads back the rendered window pixels. Compare to headless output:

```go
// Headless snapshot.
rastHL := renderhless.NewRasterizer(styles.DefaultRegistry(), fp)
bufHL := rastHL.Snapshot(width, height, ops)

// X11 snapshot — requires a running X11 display (real or Xvfb).
bufX11, err := x11Renderer.CaptureWindow()
if err != nil {
    t.Fatalf("X11 CaptureWindow: %v", err)
}

// Compare.
if !renderhless.Equal(bufHL, bufX11) {
    // Find first differing pixel.
    for i := 0; i < len(bufHL.Pixels); i++ {
        if bufHL.Pixels[i] != bufX11.Pixels[i] {
            px := i / 4
            t.Errorf("first pixel diff at (%d,%d): headless=%02x%02x%02x%02x x11=%02x%02x%02x%02x",
                px%width, px/width,
                bufHL.Pixels[i], bufHL.Pixels[i+1], bufHL.Pixels[i+2], bufHL.Pixels[i+3],
                bufX11.Pixels[i], bufX11.Pixels[i+1], bufX11.Pixels[i+2], bufX11.Pixels[i+3])
            break
        }
    }
}
```

### 5d: Check X11 clip stack

The X11 rasterizer uses its own clip stack (`rasterClipStack`). Verify text ops aren't being clipped out:

```go
// In the X11 rasterizer trace output, check if clip rect is valid:
// cr = cs.current() should be non-empty for the text region.
// If the text rect is fully outside the current clip, nothing renders.
```

### 5e: Check X11 glyph pixel placement

The X11 `renderTextPixels` computes `baseline - g.BearingY + row`. Verify the glyphs land within the destination buffer:

```go
for _, rn := range runes {
    g := face.Glyph(rn)
    if g == nil { continue }
    px := drawOriginX + g.BearingX
    py := baseline - g.BearingY
    if px < dstX0 || px+g.Width > dstX1 || py < dstY0 || py+g.Height > dstY1 {
        t.Errorf("glyph %c falls outside dst buffer: glyph=(%d,%d) dst=(%d,%d,%d,%d)",
            rn, px, py, dstX0, dstY0, dstX1, dstY1)
    }
}
```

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

## X11 Snapshot Baseline

For X11 rendering (requires a display), capture the real window output:

```go
// After rendering one frame through the X11 pipeline:
buf, err := x11Renderer.CaptureWindow()
if err != nil {
    t.Fatalf("CaptureWindow: %v", err)
}
if os.Getenv("UPDATE_X11_BASELINE") != "" {
    renderhless.SavePNG(buf, "testdata/myview_x11_baseline.png")
}
```

## Common Root Causes (by layer)

| Layer | Rasterizer | Common Bug | Check |
|---|---|---|---|
| Render Tree | Both | Component returns nil/empty | `findRenderText` |
| Render Tree | Both | Async result not propagated | Wait + re-render |
| Layout | Both | Zero width/height | Missing FlexItem/ItemHeight |
| Layout | Both | Stack positions all at same y:0 | Stack doesn't handle Row children |
| Draw Ops | Both | Text op has wrong Kind/no Data | `op.Kind != DrawOpText` |
| Draw Ops | Both | Style resolves to transparent fg | `rs.Foreground` alpha check |
| Op Sequence | Both | Clip without ClipPop | Kind counts: 4 present, 5 missing |
| Op Sequence | Both | Background rect after text | Op order inspection |
| Rasterizer | Headless | Font not loading | `face == nil` in getFontFace |
| Rasterizer | Headless | Wrong font family | Style.FontFamily resolves to unknown name |
| Rasterizer | **X11** | **Font provider not set** | `r.fontProvider == nil` — text ops silently return nil |
| Rasterizer | **X11** | **Hardcoded font family** | `Face("bitmap", 12)` ignores style.FontFamily — font doesn't exist in system provider |
| Rasterizer | **X11** | **Font face load fails silently** | `face, err := ...; if err != nil { return nil }` — no fallback |
| Rasterizer | **X11** | **Style.FontSize ignored** | Hardcoded size 12 instead of resolving from style |
| Rasterizer | **X11** | **No font cache** | Every Face() call re-parses the font, unlike headless which caches |
| Rasterizer | **X11** | **Clip rect excludes text** | X11 clip stack may differ from headless clip stack |
| Rasterizer | **X11** | **Glyph placement off-screen** | `PutImage` coordinates or `dstX0/dstY0` don't match actual glyph positions |
