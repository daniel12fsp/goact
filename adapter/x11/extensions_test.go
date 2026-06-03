package x11

import (
	"errors"
	"testing"
	"time"

	"toolkit/core"
)

// ---------------------------------------------------------------------------
// IME seam tests
// ---------------------------------------------------------------------------

func TestDefaultIMESeamsStart(t *testing.T) {
	s := DefaultIMESeams()
	ctx, err := s.Start(42, "en_US.UTF-8")
	if !errors.Is(err, ErrX11IMENotAvailable) {
		t.Errorf("Start error = %v, want %v", err, ErrX11IMENotAvailable)
	}
	if ctx != nil {
		t.Errorf("Start ctx = %v, want nil", ctx)
	}
}

func TestDefaultIMESeamsStop(t *testing.T) {
	s := DefaultIMESeams()
	err := s.Stop(nil)
	if !errors.Is(err, ErrX11IMENotAvailable) {
		t.Errorf("Stop error = %v, want %v", err, ErrX11IMENotAvailable)
	}
}

func TestDefaultIMESeamsForwardEvent(t *testing.T) {
	s := DefaultIMESeams()
	err := s.ForwardEvent(nil, core.IMEEvent{Type: core.IMECompositionStart})
	if !errors.Is(err, ErrX11IMENotAvailable) {
		t.Errorf("ForwardEvent error = %v, want %v", err, ErrX11IMENotAvailable)
	}
}

func TestIMESeamsAreReplaceable(t *testing.T) {
	startCalled := false
	stopCalled := false
	forwardCalled := false

	s := IMESeams{
		Start: func(window uint, locale string) (*IMEContext, error) {
			startCalled = true
			return &IMEContext{connectionID: window, locale: locale}, nil
		},
		Stop: func(ctx *IMEContext) error {
			stopCalled = true
			return nil
		},
		ForwardEvent: func(ctx *IMEContext, evt core.IMEEvent) error {
			forwardCalled = true
			return nil
		},
	}

	ctx, err := s.Start(100, "ja_JP.UTF-8")
	if !startCalled {
		t.Error("Start fake was not called")
	}
	if err != nil {
		t.Errorf("Start error = %v, want nil", err)
	}
	if ctx == nil {
		t.Fatal("Start returned nil context")
	}
	if ctx.connectionID != 100 {
		t.Errorf("connectionID = %d, want 100", ctx.connectionID)
	}
	if ctx.locale != "ja_JP.UTF-8" {
		t.Errorf("locale = %q, want %q", ctx.locale, "ja_JP.UTF-8")
	}

	if err := s.Stop(ctx); err != nil {
		t.Errorf("Stop error = %v, want nil", err)
	}
	if !stopCalled {
		t.Error("Stop fake was not called")
	}

	if err := s.ForwardEvent(ctx, core.IMEEvent{Type: core.IMECompositionStart}); err != nil {
		t.Errorf("ForwardEvent error = %v, want nil", err)
	}
	if !forwardCalled {
		t.Error("ForwardEvent fake was not called")
	}
}

func TestIMESeamsStartErrorPropagation(t *testing.T) {
	injectedErr := errors.New("custom IME error")
	s := IMESeams{
		Start: func(window uint, locale string) (*IMEContext, error) {
			return nil, injectedErr
		},
	}
	_, err := s.Start(1, "")
	if !errors.Is(err, injectedErr) {
		t.Errorf("Start error = %v, want %v", err, injectedErr)
	}
}

// ---------------------------------------------------------------------------
// XDND seam tests
// ---------------------------------------------------------------------------

func TestDefaultXDNDSeamsInitiate(t *testing.T) {
	s := DefaultXDNDSeams()
	err := s.Initiate(&DragContext{Version: 5})
	if !errors.Is(err, ErrX11DnDNotAvailable) {
		t.Errorf("Initiate error = %v, want %v", err, ErrX11DnDNotAvailable)
	}
}

func TestDefaultXDNDSeamsRequestData(t *testing.T) {
	s := DefaultXDNDSeams()
	data, err := s.RequestData(nil, "text/plain")
	if !errors.Is(err, ErrX11DnDNotAvailable) {
		t.Errorf("RequestData error = %v, want %v", err, ErrX11DnDNotAvailable)
	}
	if data != nil {
		t.Errorf("RequestData returned data = %v, want nil", data)
	}
}

func TestDefaultXDNDSeamsEnd(t *testing.T) {
	s := DefaultXDNDSeams()
	err := s.End(nil, true)
	if !errors.Is(err, ErrX11DnDNotAvailable) {
		t.Errorf("End error = %v, want %v", err, ErrX11DnDNotAvailable)
	}
}

func TestDefaultXDNDSeamsEnter(t *testing.T) {
	s := DefaultXDNDSeams()
	ctx, err := s.Enter(100, 5, []string{"text/plain"})
	if !errors.Is(err, ErrX11DnDNotAvailable) {
		t.Errorf("Enter error = %v, want %v", err, ErrX11DnDNotAvailable)
	}
	if ctx != nil {
		t.Error("Enter should return nil context")
	}
}

func TestDefaultXDNDSeamsPosition(t *testing.T) {
	s := DefaultXDNDSeams()
	action, err := s.Position(nil, 100, 200, core.DragActionCopy, core.ModifierKeyState{})
	if !errors.Is(err, ErrX11DnDNotAvailable) {
		t.Errorf("Position error = %v, want %v", err, ErrX11DnDNotAvailable)
	}
	if action != 0 {
		t.Errorf("Position action = %v, want 0", action)
	}
}

func TestDefaultXDNDSeamsDrop(t *testing.T) {
	s := DefaultXDNDSeams()
	err := s.Drop(nil, 100, 200)
	if !errors.Is(err, ErrX11DnDNotAvailable) {
		t.Errorf("Drop error = %v, want %v", err, ErrX11DnDNotAvailable)
	}
}

func TestDefaultXDNDSeamsLeave(t *testing.T) {
	s := DefaultXDNDSeams()
	err := s.Leave(nil)
	if !errors.Is(err, ErrX11DnDNotAvailable) {
		t.Errorf("Leave error = %v, want %v", err, ErrX11DnDNotAvailable)
	}
}

func TestXDNDSeamsAreReplaceable(t *testing.T) {
	requestCalled := false
	endCalled := false
	enterCalled := false
	posCalled := false
	dropCalled := false
	leaveCalled := false

	s := XDNDSeams{
		Initiate: func(ctx *DragContext) error {
			return nil
		},
		RequestData: func(ctx *DragContext, mime string) ([]byte, error) {
			requestCalled = true
			return []byte("drag-data"), nil
		},
		End: func(ctx *DragContext, success bool) error {
			endCalled = true
			return nil
		},
		Enter: func(sourceWindow uint, version XDNDVersion, mimeTypes []string) (*DragContext, error) {
			enterCalled = true
			return &DragContext{SourceWindow: sourceWindow, Version: version, MIMETypes: mimeTypes}, nil
		},
		Position: func(ctx *DragContext, x, y int, actions core.DragAction, keyState core.ModifierKeyState) (core.DragAction, error) {
			posCalled = true
			return core.DragActionCopy, nil
		},
		Drop: func(ctx *DragContext, x, y int) error {
			dropCalled = true
			return nil
		},
		Leave: func(ctx *DragContext) error {
			leaveCalled = true
			return nil
		},
	}

	// Test Enter -> Position -> Drop -> End lifecycle.
	ctx, err := s.Enter(42, 5, []string{"text/plain", "text/html"})
	if !enterCalled {
		t.Error("Enter fake was not called")
	}
	if err != nil {
		t.Fatalf("Enter error = %v", err)
	}
	if ctx.SourceWindow != 42 {
		t.Errorf("SourceWindow = %d, want 42", ctx.SourceWindow)
	}
	if len(ctx.MIMETypes) != 2 {
		t.Errorf("MIMETypes = %v, want [text/plain text/html]", ctx.MIMETypes)
	}

	action, err := s.Position(ctx, 150, 300, core.DragActionCopy|core.DragActionMove, core.ModifierKeyState{Control: true})
	if !posCalled {
		t.Error("Position fake was not called")
	}
	if err != nil {
		t.Fatalf("Position error = %v", err)
	}
	if action != core.DragActionCopy {
		t.Errorf("Position action = %v, want DragActionCopy", action)
	}

	if err := s.Drop(ctx, 150, 300); err != nil {
		t.Fatalf("Drop error = %v", err)
	}
	if !dropCalled {
		t.Error("Drop fake was not called")
	}

	data, err := s.RequestData(ctx, "text/plain")
	if !requestCalled {
		t.Error("RequestData fake was not called")
	}
	if err != nil {
		t.Fatalf("RequestData error = %v", err)
	}
	if string(data) != "drag-data" {
		t.Errorf("RequestData = %q, want %q", string(data), "drag-data")
	}

	if err := s.End(ctx, true); err != nil {
		t.Fatalf("End error = %v", err)
	}
	if !endCalled {
		t.Error("End fake was not called")
	}

	// Test normal Leave (no drop).
	ctx2 := &DragContext{SourceWindow: 99}
	if err := s.Leave(ctx2); err != nil {
		t.Fatalf("Leave error = %v", err)
	}
	if !leaveCalled {
		t.Error("Leave fake was not called")
	}
}

// ---------------------------------------------------------------------------
// AT-SPI seam tests
// ---------------------------------------------------------------------------

func TestDefaultATSpiSeamsRegister(t *testing.T) {
	s := DefaultATSpiSeams()
	err := s.Register(nil, nil)
	if !errors.Is(err, ErrX11ATSpiNotAvailable) {
		t.Errorf("Register error = %v, want %v", err, ErrX11ATSpiNotAvailable)
	}
}

func TestDefaultATSpiSeamsUnregister(t *testing.T) {
	s := DefaultATSpiSeams()
	err := s.Unregister(nil)
	if !errors.Is(err, ErrX11ATSpiNotAvailable) {
		t.Errorf("Unregister error = %v, want %v", err, ErrX11ATSpiNotAvailable)
	}
}

func TestDefaultATSpiSeamsEmitEvent(t *testing.T) {
	s := DefaultATSpiSeams()
	err := s.EmitEvent(nil, "focus", nil)
	if !errors.Is(err, ErrX11ATSpiNotAvailable) {
		t.Errorf("EmitEvent error = %v, want %v", err, ErrX11ATSpiNotAvailable)
	}
}

func TestDefaultATSpiSeamsTreeUpdate(t *testing.T) {
	s := DefaultATSpiSeams()
	err := s.TreeUpdate(nil, nil, nil, true)
	if !errors.Is(err, ErrX11ATSpiNotAvailable) {
		t.Errorf("TreeUpdate error = %v, want %v", err, ErrX11ATSpiNotAvailable)
	}
}

func TestATSpiSeamsAreReplaceable(t *testing.T) {
	registerCalled := false
	unregisterCalled := false
	emitCalled := false
	treeUpdateCalled := false

	s := ATSpiSeams{
		Register: func(conn *DbusConnection, root *core.ATSpiNode) error {
			registerCalled = true
			return nil
		},
		Unregister: func(conn *DbusConnection) error {
			unregisterCalled = true
			return nil
		},
		EmitEvent: func(conn *DbusConnection, event string, node *core.ATSpiNode) error {
			emitCalled = true
			return nil
		},
		TreeUpdate: func(conn *DbusConnection, parent, child *core.ATSpiNode, added bool) error {
			treeUpdateCalled = true
			return nil
		},
	}

	conn := &DbusConnection{address: ":1.100"}
	root := &core.ATSpiNode{Role: core.ATRoleWindow, Name: "App"}

	if err := s.Register(conn, root); err != nil {
		t.Errorf("Register error = %v", err)
	}
	if !registerCalled {
		t.Error("Register fake was not called")
	}

	if err := s.EmitEvent(conn, "focus", root); err != nil {
		t.Errorf("EmitEvent error = %v", err)
	}
	if !emitCalled {
		t.Error("EmitEvent fake was not called")
	}

	child := &core.ATSpiNode{Role: core.ATRolePushButton, Name: "OK"}
	if err := s.TreeUpdate(conn, root, child, true); err != nil {
		t.Errorf("TreeUpdate error = %v", err)
	}
	if !treeUpdateCalled {
		t.Error("TreeUpdate fake was not called")
	}

	if err := s.Unregister(conn); err != nil {
		t.Errorf("Unregister error = %v", err)
	}
	if !unregisterCalled {
		t.Error("Unregister fake was not called")
	}
}

// ---------------------------------------------------------------------------
// MIT-SHM seam tests
// ---------------------------------------------------------------------------

func TestDefaultSHMSeamsCreateSegment(t *testing.T) {
	s := DefaultSHMSeams()
	info, err := s.CreateSegment(800, 600, 32)
	if !errors.Is(err, ErrX11SHMNotAvailable) {
		t.Errorf("CreateSegment error = %v, want %v", err, ErrX11SHMNotAvailable)
	}
	if info != nil {
		t.Error("CreateSegment should return nil info")
	}
}

func TestDefaultSHMSeamsDestroySegment(t *testing.T) {
	s := DefaultSHMSeams()
	err := s.DestroySegment(&core.X11SharedMemoryInfo{ShmID: 1})
	if !errors.Is(err, ErrX11SHMNotAvailable) {
		t.Errorf("DestroySegment error = %v, want %v", err, ErrX11SHMNotAvailable)
	}
}

func TestDefaultSHMSeamsPutImage(t *testing.T) {
	s := DefaultSHMSeams()
	err := s.PutImage(nil, nil, nil)
	if !errors.Is(err, ErrX11SHMNotAvailable) {
		t.Errorf("PutImage error = %v, want %v", err, ErrX11SHMNotAvailable)
	}
}

func TestDefaultSHMSeamsGetImage(t *testing.T) {
	s := DefaultSHMSeams()
	data, err := s.GetImage(nil)
	if !errors.Is(err, ErrX11SHMNotAvailable) {
		t.Errorf("GetImage error = %v, want %v", err, ErrX11SHMNotAvailable)
	}
	if data != nil {
		t.Error("GetImage should return nil data")
	}
}

func TestSHMSeamsAreReplaceable(t *testing.T) {
	createCalled := false
	destroyCalled := false
	putCalled := false
	getCalled := false

	s := SHMSeams{
		CreateSegment: func(width, height, depth int) (*core.X11SharedMemoryInfo, error) {
			createCalled = true
			return &core.X11SharedMemoryInfo{
				ShmID:        123,
				Width:        width,
				Height:       height,
				Depth:        depth,
				BytesPerLine: width * 4,
				Attached:     true,
			}, nil
		},
		DestroySegment: func(info *core.X11SharedMemoryInfo) error {
			destroyCalled = true
			return nil
		},
		PutImage: func(info *core.X11SharedMemoryInfo, data []byte, cb SHMCompletionCallback) error {
			putCalled = true
			if cb != nil {
				cb(1*time.Millisecond, nil)
			}
			return nil
		},
		GetImage: func(info *core.X11SharedMemoryInfo) ([]byte, error) {
			getCalled = true
			return make([]byte, 800*600*4), nil
		},
	}

	// Create segment.
	info, err := s.CreateSegment(800, 600, 32)
	if !createCalled {
		t.Error("CreateSegment fake was not called")
	}
	if err != nil {
		t.Fatalf("CreateSegment error = %v", err)
	}
	if info.ShmID != 123 {
		t.Errorf("ShmID = %d, want 123", info.ShmID)
	}
	if !info.Attached {
		t.Error("Attached should be true")
	}

	// PutImage with callback.
	cbCalled := false
	err = s.PutImage(info, make([]byte, 800*600*4), func(elapsed time.Duration, err error) {
		cbCalled = true
	})
	if err != nil {
		t.Fatalf("PutImage error = %v", err)
	}
	if !putCalled {
		t.Error("PutImage fake was not called")
	}
	if !cbCalled {
		t.Error("PutImage callback was not called")
	}

	// GetImage.
	data, err := s.GetImage(info)
	if !getCalled {
		t.Error("GetImage fake was not called")
	}
	if err != nil {
		t.Fatalf("GetImage error = %v", err)
	}
	if len(data) != 800*600*4 {
		t.Errorf("GetImage data length = %d, want %d", len(data), 800*600*4)
	}

	// Destroy segment.
	if err := s.DestroySegment(info); err != nil {
		t.Fatalf("DestroySegment error = %v", err)
	}
	if !destroyCalled {
		t.Error("DestroySegment fake was not called")
	}
}

// ---------------------------------------------------------------------------
// XRender seam tests
// ---------------------------------------------------------------------------

func TestDefaultXRenderSeamsCreatePicture(t *testing.T) {
	s := DefaultXRenderSeams()
	pic, err := s.CreatePicture(42, 800, 600)
	if !errors.Is(err, ErrX11RenderNotAvailable) {
		t.Errorf("CreatePicture error = %v, want %v", err, ErrX11RenderNotAvailable)
	}
	if pic != nil {
		t.Error("CreatePicture should return nil picture")
	}
}

func TestDefaultXRenderSeamsFreePicture(t *testing.T) {
	s := DefaultXRenderSeams()
	err := s.FreePicture(&core.X11RenderPicture{PictureID: 1})
	if !errors.Is(err, ErrX11RenderNotAvailable) {
		t.Errorf("FreePicture error = %v, want %v", err, ErrX11RenderNotAvailable)
	}
}

func TestDefaultXRenderSeamsComposite(t *testing.T) {
	s := DefaultXRenderSeams()
	err := s.Composite(nil, nil, nil, 0, 0, 0, 0, 0, 0, 100, 100)
	if !errors.Is(err, ErrX11RenderNotAvailable) {
		t.Errorf("Composite error = %v, want %v", err, ErrX11RenderNotAvailable)
	}
}

func TestDefaultXRenderSeamsFillRectangle(t *testing.T) {
	s := DefaultXRenderSeams()
	err := s.FillRectangle(nil, 0, 0, 100, 100, 0xffff, 0, 0, 0xffff)
	if !errors.Is(err, ErrX11RenderNotAvailable) {
		t.Errorf("FillRectangle error = %v, want %v", err, ErrX11RenderNotAvailable)
	}
}

func TestXRenderSeamsAreReplaceable(t *testing.T) {
	createCalled := false
	freeCalled := false
	compositeCalled := false
	fillCalled := false

	s := XRenderSeams{
		CreatePicture: func(drawable uint, width, height int) (*core.X11RenderPicture, error) {
			createCalled = true
			return &core.X11RenderPicture{
				PictureID: 10,
				Drawable:  drawable,
				Width:     width,
				Height:    height,
			}, nil
		},
		FreePicture: func(pic *core.X11RenderPicture) error {
			freeCalled = true
			return nil
		},
		Composite: func(src, mask, dst *core.X11RenderPicture, srcX, srcY, maskX, maskY, dstX, dstY, width, height int) error {
			compositeCalled = true
			return nil
		},
		FillRectangle: func(dst *core.X11RenderPicture, x, y, width, height int, r, g, b, a uint16) error {
			fillCalled = true
			return nil
		},
	}

	// Create a picture.
	pic, err := s.CreatePicture(100, 640, 480)
	if !createCalled {
		t.Error("CreatePicture fake was not called")
	}
	if err != nil {
		t.Fatalf("CreatePicture error = %v", err)
	}
	if pic.PictureID != 10 {
		t.Errorf("PictureID = %d, want 10", pic.PictureID)
	}
	if pic.Drawable != 100 {
		t.Errorf("Drawable = %d, want 100", pic.Drawable)
	}

	// Composite.
	err = s.Composite(pic, nil, pic, 0, 0, 0, 0, 0, 0, 640, 480)
	if !compositeCalled {
		t.Error("Composite fake was not called")
	}
	if err != nil {
		t.Fatalf("Composite error = %v", err)
	}

	// FillRectangle.
	err = s.FillRectangle(pic, 10, 10, 100, 100, 0xffff, 0xffff, 0xffff, 0xffff)
	if !fillCalled {
		t.Error("FillRectangle fake was not called")
	}
	if err != nil {
		t.Fatalf("FillRectangle error = %v", err)
	}

	// Free.
	err = s.FreePicture(pic)
	if !freeCalled {
		t.Error("FreePicture fake was not called")
	}
	if err != nil {
		t.Fatalf("FreePicture error = %v", err)
	}
}

// ---------------------------------------------------------------------------
// DbusConnection test
// ---------------------------------------------------------------------------

func TestDbusConnectionAddress(t *testing.T) {
	conn := &DbusConnection{address: ":1.100"}
	if conn.address != ":1.100" {
		t.Errorf("address = %q, want %q", conn.address, ":1.100")
	}
}

func TestDbusConnectionZeroValue(t *testing.T) {
	var conn DbusConnection
	if conn.address != "" {
		t.Errorf("address = %q, want empty", conn.address)
	}
}

// ---------------------------------------------------------------------------
// DragContext test
// ---------------------------------------------------------------------------

func TestDragContextDefaults(t *testing.T) {
	var ctx DragContext
	if ctx.SourceWindow != 0 {
		t.Errorf("SourceWindow = %d, want 0", ctx.SourceWindow)
	}
	if ctx.MIMETypes != nil {
		t.Error("MIMETypes should be nil by default")
	}
}

// ---------------------------------------------------------------------------
// Error sentinel comparison tests
// ---------------------------------------------------------------------------

func TestExtensionSentinelErrors(t *testing.T) {
	errs := []error{ErrX11IMENotAvailable, ErrX11DnDNotAvailable, ErrX11ATSpiNotAvailable, ErrX11SHMNotAvailable, ErrX11RenderNotAvailable}
	seen := make(map[string]bool)
	for _, err := range errs {
		msg := err.Error()
		if seen[msg] {
			t.Errorf("duplicate error message: %q", msg)
		}
		seen[msg] = true
	}
}

// ---------------------------------------------------------------------------
// IMEContext test
// ---------------------------------------------------------------------------

func TestIMEContextFields(t *testing.T) {
	ctx := &IMEContext{
		connectionID: 50,
		windowID:     100,
		locale:       "ko_KR.UTF-8",
	}
	if ctx.connectionID != 50 {
		t.Errorf("connectionID = %d, want 50", ctx.connectionID)
	}
	if ctx.windowID != 100 {
		t.Errorf("windowID = %d, want 100", ctx.windowID)
	}
	if ctx.locale != "ko_KR.UTF-8" {
		t.Errorf("locale = %q, want %q", ctx.locale, "ko_KR.UTF-8")
	}
}

// ---------------------------------------------------------------------------
// XDNDVersion test
// ---------------------------------------------------------------------------

func TestXDNDVersionConstants(t *testing.T) {
	if XDNDVersion(5) != 5 {
		t.Errorf("XDNDVersion(5) = %d, want 5", XDNDVersion(5))
	}
}

// ---------------------------------------------------------------------------
// SHMCompletionCallback test
// ---------------------------------------------------------------------------

func TestSHMCompletionCallbackInvocation(t *testing.T) {
	called := false
	cb := SHMCompletionCallback(func(elapsed time.Duration, err error) {
		called = true
	})
	cb(1*time.Millisecond, nil)
	if !called {
		t.Error("SHMCompletionCallback was not invoked")
	}
}

func TestSHMCompletionCallbackWithError(t *testing.T) {
	var capturedErr error
	cb := SHMCompletionCallback(func(elapsed time.Duration, err error) {
		capturedErr = err
	})
	injected := errors.New("shm error")
	cb(0, injected)
	if !errors.Is(capturedErr, injected) {
		t.Errorf("captured error = %v, want %v", capturedErr, injected)
	}
}
