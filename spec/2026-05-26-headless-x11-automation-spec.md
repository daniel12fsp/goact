# Specification: Headless, X11, and Automation Platforms

## Purpose

This specification defines platform adapters, renderers, and automation infrastructure for three targets: headless (pixel-buffer rendering with no OS dependencies), X11 (GPU-accelerated desktop via EGL/OpenGL), and automation (framework-generated snapshots with pixel access). It extends the signal-driven component runtime architecture defined in `2026-05-27-signal-architecture-spec.md` and inherits all locked architecture decisions from that document.

---

## Preamble: Shared Contracts

### Changes to `core.Driver`

The `core.Driver` interface is extended with new methods and an updated `Init` signature:

```go
type Driver interface {
    Init(config WindowConfig) (Target, error)
    Poll() error
    Present() error
    Size() (width, height int)
    DPI() float64
    SetCursor(c Cursor)
    Clipboard() Clipboard
    Close() error
}
```

**New/changed methods:**

| Method | Description |
|---|---|
| `Init(config WindowConfig)` | Takes a WindowConfig instead of no-param. |
| `DPI() float64` | Returns display DPI. Static for headless, queried at init for X11 (Xft.dpi or computed from screen dimensions). |
| `SetCursor(c Cursor)` | Sets the active cursor shape. No-op on headless. X11 uses Xcursor fonts. |
| `Clipboard() Clipboard` | Returns the platform clipboard service. Headless uses in-memory fake. X11 uses XCB selections protocol. |

### `WindowConfig`

Single config struct for all drivers. Headless ignores irrelevant fields; X11 uses all.

```go
type WindowConfig struct {
    Width     int
    Height    int
    Title     string     // X11: _NET_WM_NAME
    DPI       float64    // Override; 0 means platform default
    Decorated bool       // X11: MWM hints; defaults to true
    Resizable bool       // X11: window size constraints; defaults to true
    VSync     bool       // X11: eglSwapInterval; headless: ignored
}
```

### Unified `core.Capabilities`

`core.Capabilities` becomes the single canonical capabilities type. `platform.Capabilities` is deleted. Headless and X11 drivers set capability flags at construction. Renderer-specific capabilities extend the struct:

```go
type Capabilities struct {
    // From existing platform.Capabilities
    HardwareAccelerated bool
    HighDPI             bool
    Touch               bool
    Pointer             bool
    Keyboard            bool
    Clipboard           bool
    Accessibility       bool

    // Renderer capabilities
    RasterOutput        bool   // Produces pixel buffers (headless)
    Antialiasing        bool   // Antialiased primitives
    MaxTextureSize      int    // Max GL texture dimension (X11); unbounded for headless
    ColorDepth          int    // 24 or 32 bits per pixel
}
```

Headless: `{HardwareAccelerated: false, RasterOutput: true, Antialiasing: true, ColorDepth: 32, ...}`

X11: `{HardwareAccelerated: true, RasterOutput: false, Antialiasing: true, MaxTextureSize: glMaxTexture, ColorDepth: 32, ...}`

### `core.Cursor`

```go
type Cursor int

const (
    CursorDefault Cursor = iota
    CursorHand
    CursorText
    CursorMove
    CursorNone
    CursorWait
    CursorResizeN
    CursorResizeS
    CursorResizeE
    CursorResizeW
    CursorResizeNE
    CursorResizeNW
    CursorResizeSE
    CursorResizeSW
)
```

### `core.Clipboard`

```go
type Clipboard interface {
    Read(mime string) ([]byte, error)
    Write(mime string, data []byte) error
}
```

- X11 implementation: uses XCB selection protocol (CLIPBOARD atom). `Read` blocks until selection owner responds. Adapter handles timeout internally (default 500ms).
- Headless implementation: in-memory `map[string][]byte`. Deterministic for tests.

### `font.Provider` — Separate Package

New package: `toolkit/font`. No platform dependencies.

```go
package font

type Provider interface {
    LoadFamily(name string, weight Weight, style Style) (Face, error)
}

type Face interface {
    Metrics(size int) FontMetrics
    Rasterize(text string, size int) GlyphRun
}

type FontMetrics struct {
    Ascent  int
    Descent int
    LineGap int
    // advance of 'x' for fallback width estimation
    XWidth  int
}

type GlyphRun struct {
    Glyphs   []Glyph
    AdvanceX int // total advance width
}

type Glyph struct {
    Rune     rune
    X, Y     int    // offset relative to baseline origin
    Width    int
    Height   int
    Advance  int
    Bitmap   []byte // 8-bit alpha, row-major, stride = Width
}

type Weight int
const (
    WeightThin Weight = 100 + iota*100
    WeightExtraLight
    WeightLight
    WeightNormal
    WeightMedium
    WeightSemiBold
    WeightBold
    WeightExtraBold
    WeightBlack
)

type Style int
const (
    StyleNormal Style = iota
    StyleItalic
)
```

Implementations:
- `renderer/headless`: Go font face via `golang.org/x/image/font` (Go Regular, Go Mono, or injected TTF).
- `renderer/x11`: freetype face via CGo.

### `core.ImageProvider`

```go
type ImageProvider interface {
    Load(src string, sizeHint image.Point) (TextureHandle, Size, error)
}

type TextureHandle uint64  // Opaque — GL texture ID for X11, index for headless
type Size = image.Point
```

**Behavior:**
- Synchronous for pre-cached local resources (embedded via `embed.FS`, pre-warmed by adapter at mount time). Returns instantly.
- Cache miss returns `ErrNotCached`. Component shows alt/fallback.
- X11: decodes PNG/JPEG via Go stdlib, uploads to GL texture via `glTexImage2D`.
- Headless: decodes via Go stdlib, keeps pixel buffer in memory. Rasterizer draws from buffer.
- SVG: TBD per adapter. X11 can use librsvg via CGo. Headless may support via a Go SVG library or report capability `SVGSupport: false`.

### Diagnostics

`core.Diagnostic` and `core.DiagnosticSink` are defined in the signal spec (TBD). Headless renderer produces no diagnostics for primitives (full capability). X11 renderer emits diagnostics for resource loading failures and unsupported operations via injected `DiagnosticSink`.

---

## Section 1: Headless Platform

### Architecture

```
FrameLoop.Tick()
  → driver.Poll()           // no-op
  → onFrame()
      → layout.Compute()
      → renderer.Rasterize(renderTree, layoutResult, fontProvider, imageProvider)
      → (writes to back buffer)
  → driver.Present()        // swaps double-buffered framebuffer
  → runtime.EndFrame()
```

Consumer calls `driver.Snapshot() *image.RGBA` to read the front buffer.

### Package: `adapter/headless`

```go
package headless

type Driver struct { /* unexported */ }

func NewDriver(renderer Renderer, font font.Provider, images ImageProvider, config WindowConfig) *Driver
func (d *Driver) Init(config WindowConfig) (core.Target, error)
func (d *Driver) Poll() error                                        // no-op
func (d *Driver) Present() error                                     // swaps buffers
func (d *Driver) Size() (int, int)
func (d *Driver) DPI() float64
func (d *Driver) SetCursor(c core.Cursor)                            // no-op, records for snapshot
func (d *Driver) Clipboard() core.Clipboard                          // in-memory fake
func (d *Driver) Close() error
func (d *Driver) Snapshot() *image.RGBA                              // returns front buffer (or nil before first Present)
```

**Double-buffering:**
- Back buffer: render target during `onFrame`.
- `Present()`: atomically swaps front/back pointers. Front buffer is safe to read.
- `Snapshot()` returns front buffer pointer. Buffer is reused next frame — caller must copy if retention needed.

**Fake clipboard:**
- In-memory `map[string][]byte` keyed by MIME type.
- Initialize via `driver.Clipboard().Write(...)` in test setup before event dispatch.

### Package: `renderer/headless`

Replaces `renderer/fake`. The fake package is deleted.

```go
package headless

type Renderer struct { /* unexported */ }

func NewRenderer(caps core.Capabilities) *Renderer

// Rasterize produces pixel output into the provided framebuffer.
func (r *Renderer) Rasterize(
    tree *render.RenderTree,
    layout *layout.LayoutResult,
    font font.Provider,
    images core.ImageProvider,
    framebuffer *image.RGBA,
)
```

**Capability set at construction:**
```go
core.Capabilities{
    HardwareAccelerated: false,
    HighDPI:             true,   // DPI scaling via driver.DPI()
    Pointer:             false,
    Keyboard:            false,
    Clipboard:           true,   // fake, not real
    Accessibility:       false,
    RasterOutput:        true,
    Antialiasing:        true,
    ColorDepth:          32,
}
```

**Implementation:**
- Pure Go. Zero CGo. Cross-compiles everywhere.
- Primitives: rectangles, filled rects, rounded rects, borders, text (via `font.Face.Rasterize`), images (via `imageProvider.Load`), clipping rects, opacity.
- Text: uses `font.Face.Rasterize()` → glyph bitmaps blitted to framebuffer.
- Images: decoded by `imageProvider.Load()` → blit to framebuffer.
- Antialiasing: 8-bit alpha on edges (rounded rects, text glyphs).
- Deterministic: same input → identical `*image.RGBA` pixel-for-pixel.

**No unsupported primitives:** Headless reports full capability. Any primitive reaching the renderer is supported. If a new `DrawOp.Kind` is added in a future core version, the renderer must be updated before the capability flag changes.

### Font for Headless

`renderer/headless` includes a default `font.Provider` implementation using `golang.org/x/image/font/gofont` (Go Regular, Go Mono). Tests can inject a custom provider for specific fonts.

### DPI

Headless driver stores DPI from `WindowConfig.DPI`. If config DPI is 0, defaults to 96. Layout multiplies logical units by `dpi/96` for pixel dimensions.

### Test Integration

Tests construct headless driver → wire FrameLoop → tick N frames → call `Snapshot()` → compare pixels or `AutomationSnapshot`.

```go
driver := headless.NewDriver(renderer, fontProvider, imageProvider, core.WindowConfig{
    Width: 800, Height: 600, DPI: 96,
})
fl := core.NewFrameLoop(sched, rt, driver)
// ... set up components ...
fl.Tick(now)                 // one frame
img := driver.Snapshot()     // *image.RGBA
snap := rt.Snapshot()        // AutomationSnapshot
```

---

## Section 2: X11 Platform

### Architecture

```
FrameLoop.Tick()
  → driver.Poll()           // drains XCB event queue, dispatches normalized events
  → onFrame()
      → layout.Compute()
      → renderer.Render(renderTree, layoutResult, fontProvider, imageProvider)
      → (draws to GL back buffer via EGL/OpenGL)
  → driver.Present()        // eglSwapBuffers
  → runtime.EndFrame()
```

### Package: `adapter/x11`

```go
package x11

type Driver struct { /* unexported */ }

func NewDriver(font font.Provider, images core.ImageProvider, renderer Renderer) *Driver
func (d *Driver) Init(config core.WindowConfig) (core.Target, error)
func (d *Driver) Poll() error
func (d *Driver) Present() error
func (d *Driver) Size() (int, int)
func (d *Driver) DPI() float64
func (d *Driver) SetCursor(c core.Cursor)
func (d *Driver) Clipboard() core.Clipboard
func (d *Driver) Close() error
```

### Window Creation (`Init`)

1. Open XCB connection to the display (`$DISPLAY` or default `:0`).
2. Choose EGL config matching desired attributes (RGBA8888, depth 24, double-buffered).
3. Create X11 window via `xcb.CreateWindow` with the chosen visual/colormap.
4. Set `_NET_WM_NAME`, `WM_CLASS`, `WM_PROTOCOLS` (WM_DELETE_WINDOW).
5. If `config.Decorated == false`: set `_MOTIF_WM_HINTS` decorations=0.
6. If `config.Resizable == false`: set `WM_NORMAL_HINTS` min=max=configured size.
7. Create EGL surface via `eglCreateWindowSurface`.
8. Create EGL context (OpenGL ES 3.0 or OpenGL 2.1 via `EGL_RENDERABLE_TYPE`).
9. Make context current.
10. If `config.VSync`: `eglSwapInterval(1)`.
11. Query DPI: `Xft.dpi` via XResources, or fallback: screen width in mm / pixel width * 25.4.
12. Query `glGetIntegerv(GL_MAX_TEXTURE_SIZE)` → set `Capabilities.MaxTextureSize`.
13. Return `Target` (window XID as handle).

**Failure:** If any step fails (no XCB connection, no EGL, no valid GL context), `Init()` returns an error. No software fallback. The app fails to start.

### Event Loop (`Poll`)

`Poll()` drains all pending XCB events. For each event:

| XCB Event | Core Event |
|---|---|
| `KeyPress` | `Event{Kind: KeyDown, Key: KeyEvent{Key: ..., Rune: ..., Modifiers: ...}}` |
| `KeyRelease` | `Event{Kind: KeyUp, Key: KeyEvent{...}}` |
| `ButtonPress` | `Event{Kind: Click, Button: 1/2/3, Target: hit-tested}` |
| `ButtonRelease` | (no direct event; may complete a drag) |
| `MotionNotify` | Coalesced pointer move → updates hit-test target |
| `ConfigureNotify` | Updates `driver.Size()` return value |
| `ClientMessage` (WM_DELETE_WINDOW) | `Event{Kind: WindowClose}` |
| `SelectionNotify` | Internal clipboard completion |
| `SelectionRequest` | Internal clipboard handler |

**Key translation:** XKB keycode → keysym via `xcb.KeySymbols`. Modifier mask extracted (Shift, Control, Alt, Super). Dead keys and compose sequences TBD (IME/text input contract from signal spec).

**Input normalization:** All coordinates are in logical pixels (DPI-scaled from physical pixels).

### Renderer (`renderer/x11`)

```go
package x11

type Renderer struct { /* unexported */ }

func NewRenderer() *Renderer

func (r *Renderer) Render(
    tree *render.RenderTree,
    layout *layout.LayoutResult,
    font font.Provider,
    images core.ImageProvider,
)
```

**Capability set:**
```go
core.Capabilities{
    HardwareAccelerated: true,
    HighDPI:             true,
    Pointer:             true,
    Keyboard:            true,
    Clipboard:           true,
    Accessibility:       false,   // TBD: AT-SPI bridge
    RasterOutput:        false,
    Antialiasing:        true,
    MaxTextureSize:      0,       // queried at Init
    ColorDepth:          32,
}
```

**Implementation:**
- OpenGL ES 3.0 (or OpenGL 2.1 fallback). EGL for context/window binding.
- Primitives: rectangles, filled rects, rounded rects (via shader or tessellation), borders, text (glyph atlas), images (GL textures), clipping (scissor), opacity (blend).
- Text: glyph atlas. freetype rasterizes glyphs to an atlas texture at `Init()` and on first use of each glyph. Text drawn as textured quads. Atlas LRU-evicts unused glyphs. New font/size invalidates the atlas for that font.
- Images: PNG/JPEG decoded stdlib, uploaded `glTexImage2D`. Textures cached by `src` string.
- VSync: `eglSwapBuffers` in `Present()`.

### `Present`

Calls `eglSwapBuffers(display, surface)`. If VSync is enabled, blocks until vertical retrace.

### Clipboard

Uses XCB selection protocol:
- `Clipboard.Read(mime)`: sends `ConvertSelection` for CLIPBOARD atom with target matching MIME type. Blocks with timeout (500ms) for `SelectionNotify`. Returns data on success, error on timeout/invalid target.
- `Clipboard.Write(mime, data)`: claims CLIPBOARD selection ownership. Stores (mime, data). Responds to `SelectionRequest` from other clients via `SendEvent(SelectionNotify)`.

### Cursors

`SetCursor(c Cursor)` maps `core.Cursor` enum to Xcursor font glyph. Creates `Cursor` XID at `Init()` for each shape and caches. Applies via `xcb.ChangeWindowAttributes(cursor=...)`.

### Image Loading

`ImageProvider.Load(src, sizeHint)`:
1. Check cache (map `src → TextureHandle`). Cache hit → return handle.
2. Cache miss: decode PNG/JPEG via `image.Decode`. Upload to GL texture. Cache. Return handle.
3. SVG: TBD (requires librsvg CGo integration or a Go SVG rasterizer).

Pre-warming: the adapter can call `Load()` on known image resources during `Init()` to populate the cache. Runtime image loads (dynamic `src`) return `ErrNotCached` on first frame; component renders fallback. Adapter posts an `ImageReady` message after background load completes.

### Font

`font.Provider` implemented via freetype CGo:
- `LoadFamily(name, weight, style)`: searches system font paths (/usr/share/fonts, ~/.fonts), loads TTF/OTF via freetype.
- `Face.Rasterize(text, size)`: freetype renders glyphs to 8-bit alpha bitmaps.

---

## Section 3: Automation

### Framework-Generated Snapshots

Defined in the signal architecture spec (§Data Contract: AutomationSnapshot). Extended with pixel access.

### Pixel Access via `RuntimeSnapshot.Image()`

```go
type RuntimeSnapshot struct { /* unexported */ }

// Image returns the pixel buffer for the current frame.
// Only available when the driver supports RasterOutput (headless mode).
// Returns nil for X11 and other non-raster-output platforms.
func (s RuntimeSnapshot) Image() *image.RGBA

// HasImage reports whether pixel output is available.
func (s RuntimeSnapshot) HasImage() bool
```

**Behavior:**
- `Image()` returns the front buffer at the time of snapshot creation (after `Present()`).
- The returned `*image.RGBA` is a reference to the driver's front buffer. It is valid until the next `Present()` call. Callers must copy if retention across frames is needed.
- `HasImage()` returns `true` for headless driver, `false` for X11 and other non-raster-output drivers.
- For X11, automation still has `Signal(name)`, `Input(name)`, `Texts()`, `DrawOps()`, `GetFocused()` — everything except pixels.

### Snapshot Collection Rules

Extended from the signal spec:

- `Image()` captures the framebuffer after `Present()` completes.
- `Signal(name)` reads from component's named signal registry. Named via `.Named("name")` on signal creation.
- `Input(name)` reads `input.Props` from `KindInput` render nodes by `input.Props.Name`.
- `Texts()` reads all `KindText` and button text from the resolved `RenderTree` for the component.
- `DrawOps()` captures the ordered draw operations from the frame (post-layout).
- `GetFocused()` returns the currently focused `Target` (InstanceKey + ActionID).

### Automation Test Pattern

```go
func TestButtonClick(t *testing.T) {
    // Setup
    driver := headless.NewDriver(renderer, fontProvider, imageProvider, core.WindowConfig{
        Width: 400, Height: 300, DPI: 96,
    })
    rt := core.NewRuntime(clock, 0)
    fl := core.NewFrameLoop(sched, rt, driver)

    // Mount components, inject events...

    fl.Tick(now) // first frame
    snap := rt.Snapshot()

    // Structured assertions
    assert.Equal(t, "Click me", snap.Component("myButton").Texts()[0])
    assert.NotEmpty(t, snap.Component("myButton").DrawOps())

    // Pixel assertion (only on headless)
    if snap.HasImage() {
        img := snap.Image()
        assert.Equal(t, color.RGBA{255, 0, 0, 255}, img.At(10, 10))
    }

    // Signal value assertion
    assert.Equal(t, 42, snap.Component("counter").Signal("count"))
}
```

### `RuntimeSnapshot` and `ComponentSnapshot` — Full API

```go
type RuntimeSnapshot struct { /* unexported */ }

func (s RuntimeSnapshot) GetFocused() Target
func (s RuntimeSnapshot) Component(key InstanceKey) ComponentSnapshot
func (s RuntimeSnapshot) Image() *image.RGBA
func (s RuntimeSnapshot) HasImage() bool

type ComponentSnapshot struct { /* unexported */ }

func (s ComponentSnapshot) Signal(name string) any
func (s ComponentSnapshot) Input(name string) input.Props
func (s ComponentSnapshot) Texts() []string
func (s ComponentSnapshot) VisibleText(text string) bool
func (s ComponentSnapshot) DrawOps() []DrawOp
```

### Headless Driver Snapshot (Separate Access)

For direct pixel access without framework snapshot:

```go
// On headless.Driver:
func (d *Driver) Snapshot() *image.RGBA
```

Returns front buffer directly. Use when you only need pixels, not structured automation data. Equivalent to `rt.Snapshot().Image()` but bypasses framework snapshot construction.

---

## Open Questions (TBD)

These are explicitly deferred to follow-up specs or implementation discovery:

| Area | Question | Status |
|---|---|---|
| X11 SVG support | librsvg CGo binding or pure-Go SVG rasterizer? | TBD |
| X11 IME/text input | XIM vs IBus integration for compose/dead keys | Deferred to signal spec IME contract |
| X11 drag-and-drop | XDND protocol integration | TBD |
| X11 accessibility bridge | AT-SPI integration for accessibility tree | TBD |
| Headless SVG support | Go SVG library or capability flag `SVGSupport: false` | TBD |
| macOS adapter | Cocoa/Metal/CoreText adapter following same pattern | Deferred to separate spec |
| Multi-window | Multiple `Driver` instances on shared X11 connection vs separate connections | TBD; per-window connection assumed for v0 |
| Async image loading API | Component-level API for dynamic image sources | TBD; pre-warming model suffices for v0 |

---

## Traceability

| Requirement | Section | Verification |
|---|---|---|
| Headless produces pixel buffers | Section 1 | Golden-pixel tests comparing `Snapshot()` output |
| Headless has full capability, no unsupported primitives | Section 1 | Renderer panics on unknown DrawOp kind (fail-fast); capability flags enforced |
| Headless double-buffered via Present() | Section 1 | Test: Snapshot() before Present() returns old frame, after returns new |
| Pure Go, zero CGo for headless | Section 1 | CI builds with CGO_ENABLED=0 |
| X11 uses EGL/OpenGL, EGL for context | Section 2 | `go build -tags x11` links EGL; smoke test on Linux with GL |
| X11 Init fails on missing GL, no fallback | Section 2 | Test on headless CI without GL: `Init()` returns error, no X11 connection attempted |
| XCB event loop, non-blocking Poll | Section 2 | Fake XCB event source tests: all events drained per Poll call |
| Glyph atlas for X11 text | Section 2 | Atlas LRU test: render text with many unique glyphs, verify atlas usage |
| X11 clipboard via XCB selections | Section 2 | Fake XCB selection source: Read/Write roundtrip |
| Image loading: synchronous for cached, ErrNotCached for miss | Section 1, 2 | Test: Load() of pre-warmed image returns immediately; unknown src returns ErrNotCached |
| Font provider via `toolkit/font` | Preamble | `font.Provider` has no platform imports; Go font and freetype both implement it |
| Unified `core.Capabilities` | Preamble | `core.Capabilities` is the only capabilities type; grep confirms no `platform.Capabilities` |
| Automation snapshot includes Image() | Section 3 | Test: headless driver → tick → Snapshot().Image() is non-nil, correct dimensions |
| Automation snapshot excludes Image() on X11 | Section 3 | Test: X11 driver stub → Snapshot().HasImage() returns false |
| WindowConfig shared across drivers | Preamble | Headless and X11 constructors accept `core.WindowConfig` |
| DPI via driver.DPI(), override from config | Preamble, Sections 1/2 | Headless: DPI=96 default; X11: DPI from Xft.dpi. Config.DPI overrides both. |
| Cursor via driver.SetCursor() | Preamble, Sections 1/2 | Headless: records cursor for snapshot; X11: applies Xcursor glyph |
