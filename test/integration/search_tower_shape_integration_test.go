//go:build integration && !wayland

package integration

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shape"
	"github.com/jezek/xgb/xproto"

	searchtower "search_tower"
	display "toolkit/displayer"
	"toolkit/render"
	"toolkit/ui"
)

type roundedLauncherBackend struct {
	display.Backend
	surface display.BarSurface
}

func (b *roundedLauncherBackend) CreateBar(opts display.BarOptions) (display.BarSurface, error) {
	surface, err := b.Backend.CreateBar(opts)
	b.surface = surface
	return surface, err
}

func newRoundedLauncher(t *testing.T) (*ui.FrameworkRuntime, display.BarSurface, *xgb.Conn, xproto.Window) {
	t.Helper()
	runtime := searchtower.NewRuntime(searchtower.DefaultConfig(), nil, nil)
	if err := runtime.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { runtime.Stop() })
	backend, err := display.NewBackend("x11")
	if err != nil {
		t.Fatal(err)
	}
	observed := &roundedLauncherBackend{Backend: backend}
	fonts, err := render.NewFontManager("DejaVu Sans")
	if err != nil {
		t.Fatal(err)
	}
	canvas, err := render.NewCanvasRendererWithImages(fonts, searchtower.NewIconProvider(nil))
	if err != nil {
		t.Fatal(err)
	}
	framework, err := ui.NewFrameworkRuntime(runtime, ui.FrameworkDeps{Backend: observed, FontManager: fonts, CanvasRender: canvas})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { framework.Close() })
	if err := framework.RenderFrame(context.Background()); err != nil {
		t.Fatal(err)
	}
	handle, ok := observed.surface.GetWindow().(interface {
		X11Window() xproto.Window
		X11Conn() *xgb.Conn
	})
	if !ok {
		t.Fatal("missing public X11 surface handle")
	}
	if err := observed.surface.Show(); err != nil {
		t.Fatal(err)
	}
	// Mapping generates Expose; model the framework's subsequent repaint.
	if err := framework.RenderFrame(context.Background()); err != nil {
		t.Fatal(err)
	}
	handle.X11Conn().Sync()
	return framework, observed.surface, handle.X11Conn(), handle.X11Window()
}

func shapeTestConnection(t *testing.T) (*xgb.Conn, *xproto.ScreenInfo) {
	t.Helper()
	// Xvfb can reset after the preceding test closes its last client.
	deadline := time.Now().Add(time.Second)
	for {
		conn, err := xgb.NewConn()
		if err == nil {
			t.Cleanup(conn.Close)
			return conn, &xproto.Setup(conn).Roots[0]
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func shapeTestWindow(t *testing.T, conn *xgb.Conn, screen *xproto.ScreenInfo, background uint32) xproto.Window {
	t.Helper()
	window, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatal(err)
	}
	if err := xproto.CreateWindowChecked(conn, screen.RootDepth, window, screen.Root, 0, 0, screen.WidthInPixels, screen.HeightInPixels, 0, xproto.WindowClassInputOutput, screen.RootVisual, xproto.CwBackPixel|xproto.CwOverrideRedirect, []uint32{background, 1}).Check(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { xproto.DestroyWindow(conn, window) })
	return window
}

func TestSearchTowerX11CutsOutCorners(t *testing.T) {
	conn, screen := shapeTestConnection(t)
	backdrop := shapeTestWindow(t, conn, screen, 0x263f58)
	if err := xproto.MapWindowChecked(conn, backdrop).Check(); err != nil {
		t.Fatal(err)
	}
	_, surface, native, window := newRoundedLauncher(t)
	assertNativeRoundedShape(t, native, window, 455, 422)
	assertDesktopThroughCorner(t, conn, screen.Root, window)
	if err := surface.SetSize(480, 450); err != nil {
		t.Fatal(err)
	}
	frame := image.NewRGBA(image.Rect(0, 0, 480, 450))
	draw.Draw(frame, frame.Bounds(), image.NewUniform(color.RGBA{R: 31, G: 35, B: 43, A: 255}), image.Point{}, draw.Src)
	render.ClipRoundedImage(frame, 12)
	if err := surface.Update(frame, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	assertNativeRoundedShape(t, native, window, 480, 450)
	if err := surface.Hide(); err != nil {
		t.Fatal(err)
	}
	if err := surface.Show(); err != nil {
		t.Fatal(err)
	}
	if err := surface.Update(frame, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	native.Sync()
	assertDesktopThroughCorner(t, conn, screen.Root, window)
}

func assertNativeRoundedShape(t *testing.T, conn *xgb.Conn, window xproto.Window, width, height int) {
	t.Helper()
	for _, kind := range []shape.Kind{shape.SkBounding, shape.SkInput} {
		region, err := shape.GetRectangles(conn, window, kind).Reply()
		if err != nil {
			t.Fatal(err)
		}
		for _, point := range []image.Point{{}, {X: width - 1}, {Y: height - 1}, {X: width - 1, Y: height - 1}} {
			if xShapeContains(region.Rectangles, point) {
				t.Fatalf("shape %d intercepts a cut-out corner at %v", kind, point)
			}
		}
		if !xShapeContains(region.Rectangles, image.Pt(width/2, height/2)) {
			t.Fatal("rounded shape lost the opaque interior")
		}
	}
}

func xShapeContains(rectangles []xproto.Rectangle, point image.Point) bool {
	for _, rect := range rectangles {
		bounds := image.Rect(int(rect.X), int(rect.Y), int(rect.X)+int(rect.Width), int(rect.Y)+int(rect.Height))
		if point.In(bounds) {
			return true
		}
	}
	return false
}

func assertDesktopThroughCorner(t *testing.T, conn *xgb.Conn, root, window xproto.Window) {
	t.Helper()
	geometry, err := xproto.GetGeometry(conn, xproto.Drawable(window)).Reply()
	if err != nil {
		t.Fatal(err)
	}
	pixel, err := xproto.GetImage(conn, xproto.ImageFormatZPixmap, xproto.Drawable(root), geometry.X, geometry.Y, 1, 1, ^uint32(0)).Reply()
	if err != nil {
		t.Fatal(err)
	}
	if len(pixel.Data) < 3 || pixel.Data[0] != 0x58 || pixel.Data[1] != 0x3f || pixel.Data[2] != 0x26 {
		t.Fatalf("window corner did not reveal desktop backdrop: %x", pixel.Data)
	}
	center, err := xproto.GetImage(conn, xproto.ImageFormatZPixmap, xproto.Drawable(root), geometry.X+int16(geometry.Width/2), geometry.Y+int16(geometry.Height/2), 1, 1, ^uint32(0)).Reply()
	if err != nil {
		t.Fatal(err)
	}
	if len(center.Data) < 3 || center.Data[0] != 43 || center.Data[1] != 35 || center.Data[2] != 31 {
		t.Fatalf("visible window interior is not opaque: %x", center.Data)
	}
}

// A selection owner exercises ARGB visual selection and alpha transport under
// Xvfb. This is not a compositor or a claim of composited X11 presentation.
func TestSearchTowerX11ARGBUpload(t *testing.T) {
	conn, screen := shapeTestConnection(t)
	atom, err := xproto.InternAtom(conn, false, uint16(len("_NET_WM_CM_S0")), "_NET_WM_CM_S0").Reply()
	if err != nil {
		t.Fatal(err)
	}
	owner, err := xproto.GetSelectionOwner(conn, atom.Atom).Reply()
	if err != nil {
		t.Fatal(err)
	}
	if owner.Owner != 0 {
		t.Skip("ARGB transport test requires isolated Xvfb without a compositor")
	}
	token := shapeTestWindow(t, conn, screen, 0)
	if err := xproto.SetSelectionOwnerChecked(conn, token, atom.Atom, xproto.TimeCurrentTime).Check(); err != nil {
		t.Fatal(err)
	}
	framework, _, native, window := newRoundedLauncher(t)
	frame, err := framework.CaptureScreenshot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	point, alpha := partialFramePixel(t, frame)
	pixel, err := xproto.GetImage(native, xproto.ImageFormatZPixmap, xproto.Drawable(window), int16(point.X), int16(point.Y), 1, 1, ^uint32(0)).Reply()
	if err != nil {
		t.Fatal(err)
	}
	if pixel.Depth != 32 || len(pixel.Data) != 4 || pixel.Data[3] != alpha {
		t.Fatalf("ARGB edge upload depth=%d bytes=%x want alpha=%d", pixel.Depth, pixel.Data, alpha)
	}
}

func partialFramePixel(t *testing.T, frame image.Image) (image.Point, uint8) {
	t.Helper()
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			_, _, _, alpha := frame.At(x, y).RGBA()
			if alpha > 0 && alpha < 65535 {
				return image.Pt(x, y), uint8(alpha >> 8)
			}
		}
	}
	t.Fatal("rounded frame has no antialiased alpha edge")
	return image.Point{}, 0
}
