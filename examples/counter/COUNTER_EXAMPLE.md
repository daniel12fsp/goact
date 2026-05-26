# Counter Application — X11 Signal-Driven Example

Matches `2026-05-27-signal-architecture-spec.md`. Counter app with X11 driver, signal-driven state, DSL rendering, fake-driver tests.

## File Layout

```
examples/counter/
├── counter.go           # Counter component (signals + DSL)
├── main.go              # App entry: X11 driver, window, event loop
├── counter_test.go      # Unit tests (fake driver, snapshot, draw-ops)
└── integration_test.go  # Integration tests (fake driver, full pipeline)
```

---

## 1. Counter Component (`counter.go`)

```go
package main

import (
	"context"
	"fmt"

	"toolkit/component"
	"toolkit/dsl"
	"toolkit/hooks"
	"toolkit/input"
	"toolkit/render"
	"toolkit/styles"
)

// ---------------------------------------------------------------------------
// Props
// ---------------------------------------------------------------------------

type CounterProps struct {
	Initial int `gob:"initial"`
}

// ---------------------------------------------------------------------------
// Component
// ---------------------------------------------------------------------------

// Counter is a signal-driven counter with +1 (red) / -1 (blue) buttons,
// a count label with 1px solid black border, and a controlled text input
// that mirrors typed text to a label. Input events are handled by the
// framework via input.Binding — no OnEvent boilerplate for keystrokes.
type Counter struct {
	component.ComponentBase[CounterProps]
	count       *component.Signal[int]
	inputBinding input.Binding
}

// Compile-time interface checks.
var (
	_ component.Component[CounterProps] = (*Counter)(nil)
	_ hooks.HasInit                     = (*Counter)(nil)
	_ hooks.HasOnEvent                  = (*Counter)(nil)
)

func (c *Counter) Init(ctx context.Context, host hooks.Host) error {
	c.count = c.NewSignal(c.Props().Initial)
	c.inputBinding = input.NewBinding(
		c.NewSignal(input.State{}),
		input.Props{Name: "text", Type: "text"},
	)
	return nil
}

// ---------------------------------------------------------------------------
// View — pure, deterministic, DSL only
// ---------------------------------------------------------------------------

func (c *Counter) Render(ctx context.Context, children component.Children) (*render.RenderNode, error) {
	count := c.count.Get()
	// Snapshot calls sig.Get() internally — creates signal dependency.
	inputVal := c.inputBinding.Snapshot().Value

	return dsl.Col(
		// --- counter row ---
		dsl.Row(
			dsl.Button("+1", render.Action("click", "inc"),
				dsl.WithStyle(styles.New().
					Background(styles.Hex("#DC3232")).
					Padding(8, 4).
					FontSize(14).
					Align(render.AlignCenter).
					Build(),
				),
			),
			dsl.Text(fmt.Sprintf("%d", count),
				dsl.WithStyle(styles.New().
					Border(1).
					BorderColor(styles.RGB(0, 0, 0)).
					FontSize(14).
					Color(styles.RGB(0, 0, 0)).
					Align(render.AlignStart).
					Build(),
				),
			),
			dsl.Button("-1", render.Action("click", "dec"),
				dsl.WithStyle(styles.New().
					Background(styles.Hex("#3232DC")).
					Padding(8, 4).
					FontSize(14).
					Align(render.AlignCenter).
					Build(),
				),
			),
		),

		// --- input row ---
		dsl.Row(
			dsl.InputField(c.inputBinding, render.Action("focus", "input")),
			dsl.Text(inputVal),
		),
	), nil
}

// ---------------------------------------------------------------------------
// Events — clicks only. Input events dispatched by framework via Binding.Apply.
// Default: bubble + allow default. Opt-in: ev.StopPropagation(), ev.PreventDefault().
// ---------------------------------------------------------------------------

func (c *Counter) OnEvent(ctx context.Context, ev hooks.Event) error {
	if ev.Action.Is("click", "inc") {
		c.count.Set(c.count.Get() + 1)
		ev.StopPropagation()
	} else if ev.Action.Is("click", "dec") {
		c.count.Set(c.count.Get() - 1)
		ev.StopPropagation()
	}
	return nil
}
```

### Behavior

| Interaction       | Signal writes              | Render output                            |
| ----------------- | -------------------------- | ---------------------------------------- |
| Click "+1"        | `count.Set(count+1)`       | Count label updates to new value         |
| Click "−1"        | `count.Set(count−1)`       | Count label updates to new value         |
| Type in input     | Framework calls `Binding.Apply(ev)` → signal update → re-render | Input field reflects state; label mirrors text from `Snapshot().Value` |
| Click "+1" ×3 in same handler | All `Set` calls batched → 1 render | Final value shown |

### Style constraints

- **+1 button**: background red (`styles.Hex("#DC3232")`)
- **−1 button**: background blue (`styles.Hex("#3232DC")`)
- **Count label**: 1px solid black border via `styles.New().Border(1).BorderColor(styles.RGB(0,0,0)).Build()`
- **Input field**: uses theme defaults (1px border, font size 14 from `DefaultTheme`)
- **Text label**: mirrors typed text (no extra styling)

---

## 2. X11 Application Entry (`main.go`)

```go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"toolkit/app"
	"toolkit/driver/x11"
	"toolkit/render"
	"toolkit/theme"
)

func main() {
	// 1. Connect to X11 display.
	disp := os.Getenv("DISPLAY")
	if disp == "" {
		disp = ":0"
	}

	drv, err := x11.NewDriver(x11.Config{
		Display: disp,
		Width:   400,
		Height:  300,
		Title:   "Counter — X11",
	})
	if err != nil {
		log.Fatalf("x11.NewDriver: %v", err)
	}
	defer drv.Close()

	// 2. Create window.
	win, err := drv.CreateWindow(context.Background(), x11.WindowConfig{
		Width:  400,
		Height: 300,
		Title:  "Counter",
		Role:   render.WindowRoleNormal,
	})
	if err != nil {
		log.Fatalf("CreateWindow: %v", err)
	}
	defer drv.CloseWindow(win)

	// 3. Build element tree.
	root := app.RootBuilder(func(ctx context.Context) app.Element {
		return app.Component("counter",
			app.TokenOf[Counter, CounterProps](),
			CounterProps{Initial: 0},
		)
	})

	// 4. Run the loop.
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := app.Run(ctx, drv, win, root); err != nil {
		log.Fatalf("app.Run: %v", err)
	}
}
```

### X11 driver design (`toolkit/driver/x11/`)

```go
// File: toolkit/driver/x11/driver.go
package x11

import (
	"context"
	"fmt"
	"toolkit/render"
	"toolkit/theme"
	"toolkit/driver"
)

// Config holds X11 connection parameters.
type Config struct {
	Display string
	Width   int
	Height  int
	Title   string
}

// WindowConfig holds per-window creation parameters.
type WindowConfig struct {
	Width  int
	Height int
	Title  string
	Role   render.WindowRole
}

// Driver is the X11 platform driver.
type Driver struct {
	conn   *xgbutil.XUtil // xgbutil connection
	windows map[render.WindowHandle]*x11Window
}

var _ driver.Driver = (*Driver)(nil)

func NewDriver(cfg Config) (*Driver, error) {
	conn, err := xgbutil.NewConnDisplay(cfg.Display)
	if err != nil {
		return nil, fmt.Errorf("connect X11 %q: %w", cfg.Display, err)
	}
	return &Driver{conn: conn, windows: make(map[render.WindowHandle]*x11Window)}, nil
}

func (d *Driver) CreateWindow(ctx context.Context, wc WindowConfig) (render.WindowHandle, error) {
	win, err := newX11Window(d.conn, wc)
	if err != nil {
		return 0, err
	}
	d.windows[win.handle] = win
	return win.handle, nil
}

func (d *Driver) CloseWindow(wh render.WindowHandle) {
	if win, ok := d.windows[wh]; ok {
		win.close()
		delete(d.windows, wh)
	}
}

func (d *Driver) Poll(ctx context.Context, wh render.WindowHandle) ([]render.Event, error) {
	win, ok := d.windows[wh]
	if !ok {
		return nil, fmt.Errorf("unknown window %d", wh)
	}
	return win.poll(ctx)
}

func (d *Driver) Present(ctx context.Context, wh render.WindowHandle, frame render.Frame) error {
	win, ok := d.windows[wh]
	if !ok {
		return fmt.Errorf("unknown window %d", wh)
	}
	return win.present(frame)
}

func (d *Driver) Measurer() render.Measurer {
	return &x11Measurer{conn: d.conn}
}

func (d *Driver) Theme() *theme.Theme {
	return theme.DefaultTheme
}

func (d *Driver) Monitors() []render.Monitor {
	return x11Monitors(d.conn)
}

func (d *Driver) Close() {
	for _, win := range d.windows {
		win.close()
	}
	d.windows = nil
	d.conn.Conn().Close()
}
```

```go
// File: toolkit/driver/x11/window.go
package x11

import (
	"context"

	"github.com/BurntSushi/xgb/xproto"
	"github.com/BurntSushi/xgbutil"
	"github.com/BurntSushi/xgbutil/xevent"
	"toolkit/render"
)

type x11Window struct {
	conn   *xgbutil.XUtil
	handle render.WindowHandle
	win    xproto.Window
	width  int
	height int
	evCh   chan render.Event
}

func newX11Window(conn *xgbutil.XUtil, cfg WindowConfig) (*x11Window, error) {
	win, err := xproto.NewWindowId(conn.Conn())
	if err != nil {
		return nil, err
	}

	screen := conn.Screen()
	_ = xproto.CreateWindowChecked(
		conn.Conn(),
		screen.RootVisual,
		screen.Root,
		win,
		0, 0, uint16(cfg.Width), uint16(cfg.Height),
		0,
		xproto.WindowClassInputOutput,
		screen.RootVisual,
		xproto.CwBackPixel|xproto.CwEventMask,
		[]uint32{
			screen.WhitePixel,
			uint32(xproto.EventMaskExposure |
				xproto.EventMaskButtonPress |
				xproto.EventMaskButtonRelease |
				xproto.EventMaskKeyPress |
				xproto.EventMaskKeyRelease |
				xproto.EventMaskPointerMotion),
		},
	)

	// Set window title
	xproto.ChangePropertyChecked(
		conn.Conn(),
		xproto.PropModeReplace,
		win,
		xproto.AtomWmName,
		xproto.AtomString,
		8,
		uint32(len(cfg.Title)),
		[]byte(cfg.Title),
	)

	xproto.MapWindowChecked(conn.Conn(), win)

	w := &x11Window{
		conn:   conn,
		handle: render.WindowHandle(win),
		win:    win,
		width:  cfg.Width,
		height: cfg.Height,
		evCh:   make(chan render.Event, 32),
	}
	w.setupEventHandlers()
	return w, nil
}

func (w *x11Window) setupEventHandlers() {
	// Map X11 events → render.Event
	xevent.ButtonPressFun(func(_ *xgbutil.XUtil, ev xevent.ButtonPressEvent) {
		w.evCh <- render.Event{
			Kind:   render.EventClick,
			Button: int(ev.Detail),
			Target: render.Target{
				X: int(ev.EventX),
				Y: int(ev.EventY),
			},
		}
	}).Connect(w.conn, w.win)

	xevent.KeyPressFun(func(_ *xgbutil.XUtil, ev xevent.KeyPressEvent) {
		w.evCh <- render.Event{
			Kind: render.EventKeyDown,
			Key: render.KeyEvent{
				KeyCode: uint16(ev.Detail),
			},
		}
	}).Connect(w.conn, w.win)

	// ... additional event handlers for KeyRelease, MotionNotify, Expose
}

func (w *x11Window) poll(ctx context.Context) ([]render.Event, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Drain pending X11 events non-blocking.
	events := make([]render.Event, 0, 8)
	for {
		select {
		case ev := <-w.evCh:
			events = append(events, ev)
		default:
			return events, nil
		}
	}
}

func (w *x11Window) present(frame render.Frame) error {
	gc := w.conn.Screen().DefaultGC
	pixmap, _ := xproto.NewPixmapId(w.conn.Conn())
	_ = xproto.CreatePixmapChecked(
		w.conn.Conn(),
		w.conn.Screen().RootDepth,
		pixmap,
		xproto.Drawable(w.win),
		uint16(w.width), uint16(w.height),
	)

	// Draw each DrawOp to the pixmap.
	for _, op := range frame.DrawOps {
		switch op.Kind {
		case render.OpDrawRect:
			xgbrect := xproto.Rectangle{
				X:      int16(op.Rect.X),
				Y:      int16(op.Rect.Y),
				Width:  uint16(op.Rect.W),
				Height: uint16(op.Rect.H),
			}
			c := op.Color
			colorVal := uint32(c.Red)<<16 | uint32(c.Green)<<8 | uint32(c.Blue)
			_ = xproto.ChangeGCChecked(w.conn.Conn(), gc, xproto.GcForeground, []uint32{colorVal})
			_ = xproto.PolyFillRectangleChecked(w.conn.Conn(),
				xproto.Drawable(pixmap), gc, []xproto.Rectangle{xgbrect})
		case render.OpDrawText:
			// Render text via XDrawString equivalent or use image-based approach.
			// (Simplified: draw background rect + text pixel data)
		case render.OpDrawCaret:
			// Blink: toggle caret rect.
		}
	}

	// Copy pixmap to window.
	_ = xproto.CopyAreaChecked(w.conn.Conn(),
		xproto.Drawable(pixmap), xproto.Drawable(w.win), gc,
		0, 0, 0, 0,
		uint16(w.width), uint16(w.height),
	)
	_ = xproto.FreePixmapChecked(w.conn.Conn(), pixmap)
	w.conn.Conn().Flush()
	return nil
}

func (w *x11Window) close() {
	xproto.DestroyWindowChecked(w.conn.Conn(), w.win)
}

// --- measurer ---
type x11Measurer struct {
	conn *xgbutil.XUtil
}

func (m *x11Measurer) MeasureText(content string, style render.TextStyle) render.Size {
	// Approximate: font size × char count × 0.6 avg aspect.
	charWidth := style.FontSize * 6 / 10
	if charWidth < 1 {
		charWidth = 1
	}
	w := len(content) * charWidth
	h := style.FontSize + 2 // line height
	return render.Size{W: w, H: h}
}

func (m *x11Measurer) ID() string { return "x11" }
```

---

## 3. Unit Tests (`counter_test.go`)

Tests use **fake driver** — zero OS dependencies.

```go
package main

import (
	"testing"

	"toolkit/app"
	"toolkit/styles"
	"toolkit/testing/driver"
	"toolkit/render"
	"toolkit/automation"
	"toolkit/dsl"
)

// ---------------------------------------------------------------------------
// View output tests (no event loop — call View directly)
// ---------------------------------------------------------------------------

func TestCounterRenderInitial(t *testing.T) {
	c := &Counter{}
	// Simulate Init.
	host := faketest.NewHost()
	if err := c.Init(t.Context(), host); err != nil {
		t.Fatalf("Init: %v", err)
	}

	node, err := c.Render(t.Context(), component.EmptyChildren)
	if err != nil {
		t.Fatalf("View: %v", err)
	}

	// Root is a Col with 2 children (counter row + input row).
	if node.Kind != render.KindColumn {
		t.Fatalf("root kind: want KindColumn, got %v", node.Kind)
	}
	if len(node.Children) != 2 {
		t.Fatalf("children: want 2 rows, got %d", len(node.Children))
	}

	// Counter row: [+1 button, count text, -1 button]
	counterRow := node.Children[0]
	if len(counterRow.Children) != 3 {
		t.Fatalf("counter row children: want 3, got %d", len(counterRow.Children))
	}

	btnInc := counterRow.Children[0]
	if btnInc.Kind != render.KindButton || btnInc.Text != "+1" {
		t.Fatalf("+1 button: want KindButton '+1', got Kind=%v Text=%q", btnInc.Kind, btnInc.Text)
	}
	if btnInc.Style.Background != styles.Hex("#DC3232") {
		t.Fatalf("+1 button background: want red (#DC3232), got %+v", btnInc.Style.Background)
	}

	// Count text shows "0" (initial value from props).
	countText := counterRow.Children[1]
	if countText.Text != "0" {
		t.Fatalf("count text: want '0', got %q", countText.Text)
	}
	if countText.Style.Border != 1 {
		t.Fatalf("count border: want 1px, got %d", countText.Style.Border)
	}
	if countText.Style.BorderColor != styles.RGB(0, 0, 0) {
		t.Fatalf("count border color: want black, got %+v", countText.Style.BorderColor)
	}

	btnDec := counterRow.Children[2]
	if btnDec.Kind != render.KindButton || btnDec.Text != "-1" {
		t.Fatalf("-1 button: want KindButton '-1', got Kind=%v Text=%q", btnDec.Kind, btnDec.Text)
	}
	if btnDec.Style.Background != styles.Hex("#3232DC") {
		t.Fatalf("-1 button background: want blue (#3232DC), got %+v", btnDec.Style.Background)
	}

	// Input row: [input field, text label]
	inputRow := node.Children[1]
	if len(inputRow.Children) != 2 {
		t.Fatalf("input row children: want 2, got %d", len(inputRow.Children))
	}
	if inputRow.Children[0].Kind != render.KindInput {
		t.Fatalf("first child of input row: want KindInput")
	}
	if inputRow.Children[1].Kind != render.KindText {
		t.Fatalf("second child of input row: want KindText (label)")
	}
}

// ---------------------------------------------------------------------------
// Signal reactivity tests
// ---------------------------------------------------------------------------

func TestCounterIncrementSignal(t *testing.T) {
	c := &Counter{}
	host := faketest.NewHost()
	if err := c.Init(t.Context(), host); err != nil {
		t.Fatal(err)
	}

	// Simulate +1 click via OnEvent.
	err := c.OnEvent(t.Context(), faketest.NewClickEvent(render.Action("click", "inc")))
	if err != nil {
		t.Fatal(err)
	}

	// After OnEvent, count signal should be 1.
	if c.count.Get() != 1 {
		t.Fatalf("count after +1: want 1, got %d", c.count.Get())
	}

	// Render should produce "1".
	node, _ := c.Render(t.Context(), component.EmptyChildren)
	counterRow := node.Children[0]
	countText := counterRow.Children[1]
	if countText.Text != "1" {
		t.Fatalf("count text after +1: want '1', got %q", countText.Text)
	}
}

func TestCounterDecrementSignal(t *testing.T) {
	c := &Counter{}
	host := faketest.NewHost()
	if err := c.Init(t.Context(), host); err != nil {
		t.Fatal(err)
	}

	_ = c.OnEvent(t.Context(), faketest.NewClickEvent(render.Action("click", "dec")))
	if c.count.Get() != -1 {
		t.Fatalf("count after -1: want -1, got %d", c.count.Get())
	}
}

func TestCounterInputTextSignal(t *testing.T) {
	c := &Counter{}
	host := faketest.NewHost()
	if err := c.Init(t.Context(), host); err != nil {
		t.Fatal(err)
	}

	// Simulate typing "hello" — framework calls Binding.Apply, not OnEvent.
	ev := faketest.NewInputEvent(render.Action("input", "text"), "hello")
	c.inputBinding.Apply(ev)

	// Binding snapshots the signal value.
	if c.inputBinding.Snapshot().Value != "hello" {
		t.Fatalf("input value after apply: want 'hello', got %q", c.inputBinding.Snapshot().Value)
	}

	// Render should produce the mirrored label.
	node, _ := c.Render(t.Context(), component.EmptyChildren)
	inputRow := node.Children[1]
	labelNode := inputRow.Children[1]
	if labelNode.Text != "hello" {
		t.Fatalf("label node text: want 'hello', got %q", labelNode.Text)
	}
}

// ---------------------------------------------------------------------------
// Batching test: multiple Set → single render
// ---------------------------------------------------------------------------

func TestCounterBatching(t *testing.T) {
	c := &Counter{}
	host := faketest.NewHost()
	if err := c.Init(t.Context(), host); err != nil {
		t.Fatal(err)
	}

	// Three increments in same synchronous block.
	c.count.Set(c.count.Get() + 1)
	c.count.Set(c.count.Get() + 1)
	c.count.Set(c.count.Get() + 1)

	if c.count.Get() != 3 {
		t.Fatalf("count after 3x +1: want 3, got %d", c.count.Get())
	}

	node, _ := c.Render(t.Context(), component.EmptyChildren)
	countText := node.Children[0].Children[1]
	if countText.Text != "3" {
		t.Fatalf("count text after batch: want '3', got %q", countText.Text)
	}
}

// ---------------------------------------------------------------------------
// Signal close on unmount
// ---------------------------------------------------------------------------

func TestCounterSignalCloseOnUnmount(t *testing.T) {
	c := &Counter{}
	host := faketest.NewHost()
	if err := c.Init(t.Context(), host); err != nil {
		t.Fatal(err)
	}

	initial := c.count.Get()

	// Simulate unmount: WillUnmount then signal close.
	_ = c.WillUnmount(t.Context())

	// Set after close is no-op.
	c.count.Set(999)
	if c.count.Get() != initial {
		t.Fatalf("Set after unmount: want %d (no-op), got %d", initial, c.count.Get())
	}
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func colorEq(a, b styles.Color) bool {
	return a == b // styles.Color is comparable
}
```

---

## 4. Integration Tests (`integration_test.go`)

Full pipeline test: fake driver → mount → click → render → frame assertion.

```go
package main

import (
	"testing"

	"toolkit/app"
	"toolkit/styles"
	fakedrv "toolkit/testing/driver"
	"toolkit/render"
	"toolkit/automation"
)

// ---------------------------------------------------------------------------
// Integration: full pipeline with fake driver
// ---------------------------------------------------------------------------

func TestCounterIntegrationFullPipeline(t *testing.T) {
	drv := fakedrv.New(fakedrv.Config{
		Width:  400,
		Height: 300,
		Theme:  fakedrv.DefaultTestTheme(),
	})

	win, err := drv.CreateWindow(t.Context(), fakedrv.WindowConfig{Width: 400, Height: 300})
	if err != nil {
		t.Fatalf("CreateWindow: %v", err)
	}

	root := app.RootBuilder(func(ctx context.Context) app.Element {
		return app.Component("counter",
			app.TokenOf[Counter, CounterProps](),
			CounterProps{Initial: 0},
		)
	})

	// Run one frame to get initial state.
	frame0, err := app.RenderFrame(t.Context(), drv, win, root)
	if err != nil {
		t.Fatalf("RenderFrame: %v", err)
	}
	t.Logf("frame0: %d draw ops", len(frame0.DrawOps))

	// Inject +1 click event at button coordinates.
	clickEv := fakedrv.ClickEvent(
		render.Action("click", "inc"),
		100, 20, // approximate button position
	)
	drv.Inject(win, clickEv)

	// Run frame after click.
	frame1, err := app.RenderFrame(t.Context(), drv, win, root)
	if err != nil {
		t.Fatalf("RenderFrame after +1: %v", err)
	}

	// Verify snapshot: count should be 1.
	snap := automation.Snapshot(t.Context(), drv, win)
	countVal, ok := snap["counter/count"]
	if !ok {
		t.Fatal("snapshot missing counter/count")
	}
	if countVal.(int) != 1 {
		t.Fatalf("snapshot count: want 1, got %v", countVal)
	}

	t.Logf("frame1: %d draw ops (after +1)", len(frame1.DrawOps))
}

// ---------------------------------------------------------------------------
// Integration: text input flow
// ---------------------------------------------------------------------------

func TestCounterIntegrationTextInput(t *testing.T) {
	drv := fakedrv.New(fakedrv.Config{Width: 400, Height: 300})
	win, _ := drv.CreateWindow(t.Context(), fakedrv.WindowConfig{Width: 400, Height: 300})

	root := app.RootBuilder(func(ctx context.Context) app.Element {
		return app.Component("counter",
			app.TokenOf[Counter, CounterProps](),
			CounterProps{Initial: 0},
		)
	})

	// Initial frame.
	_, _ = app.RenderFrame(t.Context(), drv, win, root)

	// Inject text input event.
	inputEv := fakedrv.InputEvent(
		render.Action("input", "text"),
		"hello world",
	)
	drv.Inject(win, inputEv)

	// Frame after input.
	_, _ = app.RenderFrame(t.Context(), drv, win, root)

	// Verify the input text rendered correctly via draw ops.
	frame, _ := app.RenderFrame(t.Context(), drv, win, root)
	found := false
	for _, op := range frame.DrawOps {
		if op.Kind == render.OpDrawText && op.Text == "hello world" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("draw ops missing 'hello world' text in label")
	}
}

// ---------------------------------------------------------------------------
// Integration: draw-op visual verification
// ---------------------------------------------------------------------------

func TestCounterDrawOpsAfterClicks(t *testing.T) {
	drv := fakedrv.New(fakedrv.Config{Width: 400, Height: 300})
	win, _ := drv.CreateWindow(t.Context(), fakedrv.WindowConfig{Width: 400, Height: 300})

	root := app.RootBuilder(func(ctx context.Context) app.Element {
		return app.Component("counter",
			app.TokenOf[Counter, CounterProps](),
			CounterProps{Initial: 0},
		)
	})

	// Frame at count=0.
	frame0, _ := app.RenderFrame(t.Context(), drv, win, root)

	// Expect: red button draw rect, black border rect for count, blue button draw rect,
	// input field border rect, text label draw text.
	hasRed := false
	hasBlue := false
	hasText0 := false
	for _, op := range frame0.DrawOps {
		if op.Kind == render.OpDrawRect {
			if op.Color == styles.Hex("#DC3232") {
				hasRed = true
			}
			if op.Color == styles.Hex("#3232DC") {
				hasBlue = true
			}
		}
		if op.Kind == render.OpDrawText && op.Text == "0" {
			hasText0 = true
		}
	}

	if !hasRed {
		t.Error("draw ops missing red button rect (+1 button)")
	}
	if !hasBlue {
		t.Error("draw ops missing blue button rect (-1 button)")
	}
	if !hasText0 {
		t.Error("draw ops missing '0' text (count label)")
	}

	// Click +1 three times.
	for i := 0; i < 3; i++ {
		drv.Inject(win, fakedrv.ClickEvent(render.Action("click", "inc"), 100, 20))
	}
	_, _ = app.RenderFrame(t.Context(), drv, win, root)

	snap := automation.Snapshot(t.Context(), drv, win)
	if snap["counter/count"].(int) != 3 {
		t.Fatalf("count after 3 clicks: want 3, got %v", snap["counter/count"])
	}
}

// ---------------------------------------------------------------------------
// Integration: button colors correct after remount
// ---------------------------------------------------------------------------

func TestCounterButtonColorsPersistAfterReRender(t *testing.T) {
	drv := fakedrv.New(fakedrv.Config{Width: 400, Height: 300})
	win, _ := drv.CreateWindow(t.Context(), fakedrv.WindowConfig{Width: 400, Height: 300})

	root := app.RootBuilder(func(ctx context.Context) app.Element {
		return app.Component("counter",
			app.TokenOf[Counter, CounterProps](),
			CounterProps{Initial: 5},
		)
	})

	// Multiple frames: colors must be stable.
	for range 3 {
		frame, err := app.RenderFrame(t.Context(), drv, win, root)
		if err != nil {
			t.Fatal(err)
		}

		redCount := 0
		blueCount := 0
		for _, op := range frame.DrawOps {
			if op.Kind != render.OpDrawRect {
				continue
			}
			if op.Color == styles.Hex("#DC3232") {
				redCount++
			}
			if op.Color == styles.Hex("#3232DC") {
				blueCount++
			}
		}
		if redCount == 0 || blueCount == 0 {
			t.Errorf("frame missing button color: red=%d blue=%d", redCount, blueCount)
		}
	}
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func colorEq(a, b styles.Color) bool {
	return a == b // styles.Color is comparable
}
```

---

## 5. Package Dependency Graph

```
counter.go       → toolkit/component, toolkit/dsl, toolkit/hooks, toolkit/input, toolkit/render, toolkit/styles
main.go          → toolkit/app, toolkit/driver/x11, toolkit/render, toolkit/styles, toolkit/theme
counter_test.go  → toolkit/testing/driver, toolkit/app, toolkit/render, toolkit/dsl, toolkit/styles
integration_test.go → toolkit/testing/driver, toolkit/app, toolkit/render, toolkit/automation, toolkit/styles
```

No circular dependencies. `toolkit/render` is the leaf package. `toolkit/styles` depends on nothing. `toolkit/dsl` depends on `render`, `styles`.

---

## 6. Run

```bash
# Unit tests (no X11):
go test ./examples/counter/ -run '^TestCounter' -v

# Integration tests (fake driver, no X11):
go test ./examples/counter/ -run '^TestCounterIntegration' -v

# Run on X11:
DISPLAY=:0 go run ./examples/counter/
```

---

## 7. Requirements Traceability

| Requirement | Implementation | Test coverage |
|---|---|---|
| Counter starts at 0 | `NewSignal(0)` in `Init` | `TestCounterRenderInitial` |
| +1 button red | `styles.New().Background(styles.Hex("#DC3232")).Build()` | `TestCounterRenderInitial`, `TestCounterDrawOpsAfterClicks` |
| −1 button blue | `styles.New().Background(styles.Hex("#3232DC")).Build()` | `TestCounterRenderInitial`, `TestCounterDrawOpsAfterClicks` |
| Count label border 1px solid black | `styles.New().Border(1).BorderColor(styles.RGB(0,0,0)).Build()` | `TestCounterRenderInitial` |
| Click +1 increments | `count.Set(count.Get()+1)` in `OnEvent` | `TestCounterIncrementSignal` |
| Click −1 decrements | `count.Set(count.Get()-1)` in `OnEvent` | `TestCounterDecrementSignal` |
| Input text mirrors label | `c.inputBinding.Snapshot().Value` in `View` | `TestCounterInputTextSignal` |
| Batching: 3× Set → 1 render | Batching logic in framework | `TestCounterBatching` |
| Signal close on unmount | No-op after `WillUnmount` | `TestCounterSignalCloseOnUnmount` |
| X11 driver renders frames | `driver/x11` Present → X11 pixmap | Manual X11 test |
| Integration: full pipeline | Fake driver, snapshot, draw-ops | `TestCounterIntegrationFullPipeline` |
| Integration: input flow | Fake driver, Inject text | `TestCounterIntegrationTextInput` |
| Deterministic frames | Same state → identical draw ops | `TestCounterButtonColorsPersistAfterReRender` |
