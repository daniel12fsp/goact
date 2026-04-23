//go:build integration

package display

import (
	"image"
	"image/color"
	"testing"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func TestX11BarSurface_UpdateDepthMismatch(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skipf("skipping: no X11 display available: %v", err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no X11 screens available")
	}
	screen := &setup.Roots[0]

	surface := &X11BarSurface{
		conn:   conn,
		window: 100,
		screen: screen,
		width:  1920,
		height: 30,
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 100; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff})
		}
	}

	err = surface.Update(img, nil, nil, nil)

	if err == nil {
		t.Fatal("expected BadMatch error due to depth mismatch (window depth=24, pixmap depth=32), got nil")
	}

	t.Logf("Got expected error: %v", err)
}

func TestX11BarSurface_UpdateDepth24(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skipf("skipping: no X11 display available: %v", err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no X11 screens available")
	}
	screen := &setup.Roots[0]

	t.Logf("Screen root depth: %d, root visual: %d", screen.RootDepth, screen.RootVisual)

	windowID, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, screen.RootDepth, windowID, screen.Root,
		0, 0, 100, 30, 0,
		xproto.WindowClassInputOutput, screen.RootVisual,
		xproto.CwBackPixel|xproto.CwOverrideRedirect,
		[]uint32{screen.BlackPixel, 1}).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, windowID)

	surface := &X11BarSurface{
		conn:   conn,
		window: windowID,
		screen: screen,
		width:  1920,
		height: 30,
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 100; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff})
		}
	}

	err = surface.Update(img, nil, nil, nil)

	if err != nil {
		t.Errorf("expected nil error for depth %d, got %v", screen.RootDepth, err)
	}
}

func TestX11BarSurface_UpdateDepth32(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skipf("skipping: no X11 display available: %v", err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no X11 screens available")
	}
	screen := &setup.Roots[0]

	t.Logf("Screen root depth: %d, root visual: %d", screen.RootDepth, screen.RootVisual)

	windowID, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, screen.RootDepth, windowID, screen.Root,
		0, 0, 100, 30, 0,
		xproto.WindowClassInputOutput, screen.RootVisual,
		xproto.CwBackPixel|xproto.CwOverrideRedirect,
		[]uint32{screen.BlackPixel, 1}).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, windowID)

	surface := &X11BarSurface{
		conn:   conn,
		window: windowID,
		screen: screen,
		width:  1920,
		height: 30,
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 100; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff})
		}
	}

	err = surface.Update(img, nil, nil, nil)

	if err != nil {
		t.Errorf("expected nil error for depth %d, got %v", screen.RootDepth, err)
	}
}

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skipf("skipping: no X11 display available: %v", err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no X11 screens available")
	}
	screen := &setup.Roots[0]

	t.Logf("Screen root depth: %d, root visual: %d", screen.RootDepth, screen.RootVisual)

	windowID, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, 32, windowID, screen.Root,
		0, 0, 100, 30, 0,
		xproto.WindowClassInputOutput, screen.RootVisual,
		xproto.CwBackPixel|xproto.CwOverrideRedirect,
		[]uint32{screen.BlackPixel, 1}).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, windowID)

	pixmapID, err := xproto.NewPixmapId(conn)
	if err != nil {
		t.Fatalf("failed to create pixmap ID: %v", err)
	}

	err = xproto.CreatePixmapChecked(conn, screen.RootDepth, pixmapID, xproto.Drawable(windowID),
		100, 30).Check()
	if err != nil {
		t.Fatalf("failed to create pixmap: %v", err)
	}
	t.Logf("Created pixmap %d with depth %d", pixmapID, screen.RootDepth)
	defer xproto.FreePixmap(conn, pixmapID)

	surface := &X11BarSurface{
		conn:   conn,
		window: windowID,
		screen: screen,
		width:  1920,
		height: 30,
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 100; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff})
		}
	}

	err = surface.Update(img, nil, nil, nil)

	if err != nil {
		t.Errorf("expected nil error for depth %d, got %v", screen.RootDepth, err)
	}
}

func TestX11BarSurface_UpdateDepth32(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skipf("skipping: no X11 display available: %v", err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no X11 screens available")
	}
	screen := &setup.Roots[0]

	windowID, err := xproto.NewWindowId(conn)
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}

	err = xproto.CreateWindowChecked(conn, 32, windowID, screen.Root,
		0, 0, 100, 30, 0,
		xproto.WindowClassInputOutput, screen.RootVisual,
		xproto.CwBackPixel|xproto.CwOverrideRedirect,
		[]uint32{screen.BlackPixel, 1}).Check()
	if err != nil {
		t.Fatalf("failed to create window: %v", err)
	}
	defer xproto.DestroyWindow(conn, windowID)

	surface := &X11BarSurface{
		conn:   conn,
		window: windowID,
		screen: screen,
		width:  1920,
		height: 30,
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 30))
	for y := 0; y < 30; y++ {
		for x := 0; x < 100; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 0xff})
		}
	}

	err = surface.Update(img, nil, nil, nil)

	if err != nil {
		t.Errorf("expected nil error for depth 32, got %v", err)
	}
}

func TestX11BarSurface_UpdateZeroDimensions(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skipf("skipping: no X11 display available: %v", err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no X11 screens available")
	}
	screen := &setup.Roots[0]

	surface := &X11BarSurface{
		conn:   conn,
		window: 100,
		screen: screen,
		width:  0,
		height: 0,
	}

	err = surface.Update(nil, nil, nil, nil)

	if err != nil {
		t.Errorf("expected nil error for nil image, got %v", err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 0, 0))
	err = surface.Update(img, nil, nil, nil)

	if err != nil {
		t.Errorf("expected nil error for zero dimensions, got %v", err)
	}
}

func TestX11BarSurface_UpdateNilImage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	conn, err := xgb.NewConnDisplay("")
	if err != nil {
		t.Skipf("skipping: no X11 display available: %v", err)
	}
	defer conn.Close()

	setup := xproto.Setup(conn)
	if len(setup.Roots) == 0 {
		t.Fatal("no X11 screens available")
	}
	screen := &setup.Roots[0]

	surface := &X11BarSurface{
		conn:   conn,
		window: 100,
		screen: screen,
		width:  1920,
		height: 30,
	}

	err = surface.Update(nil, nil, nil, nil)

	if err != nil {
		t.Errorf("expected nil error for nil image, got %v", err)
	}
}

func TestX11BarSurface_UpdateNotInitialized(t *testing.T) {
	surface := &X11BarSurface{
		conn:   nil,
		window: 0,
		screen: nil,
		width:  1920,
		height: 30,
	}

	img := image.NewRGBA(image.Rect(0, 0, 100, 30))
	err := surface.Update(img, nil, nil, nil)

	if err == nil {
		t.Fatal("expected error for uninitialized surface, got nil")
	}

	if err.Error() != "not initialized" {
		t.Errorf("expected 'not initialized' error, got %v", err)
	}
}
