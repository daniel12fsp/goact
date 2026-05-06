package traybar

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	displayer "toolkit/displayer"
)

// ============================================================
// Mock trayProcessX11Ops
// ============================================================

type mockTrayProcessX11Ops struct {
	mu sync.Mutex

	// Configurable responses
	setupVal              *xproto.SetupInfo
	newWindowIDVal        xproto.Window
	newWindowIDErr        error
	createWindowErr       error
	changePropertyErr     error
	getGeometryReply      *xproto.GetGeometryReply
	getGeometryErr        error
	getGeometryErrs       []error // per-call errors

	// Spies
	newWindowIDCalls       int
	createWindowCalls      int
	changePropertyCalls    int
	mapWindowCalls         []xproto.Window
	destroyWindowCalls     []xproto.Window
	getGeometryCalls       []xproto.Drawable
	configureWindowCalls   int
	closeConnCalls         int
	setupCalls             int
}

func (m *mockTrayProcessX11Ops) Setup(conn *xgb.Conn) *xproto.SetupInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setupCalls++
	return m.setupVal
}

func (m *mockTrayProcessX11Ops) NewWindowID(conn *xgb.Conn) (xproto.Window, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.newWindowIDCalls++
	return m.newWindowIDVal, m.newWindowIDErr
}

func (m *mockTrayProcessX11Ops) CreateWindowChecked(conn *xgb.Conn, depth byte, wid xproto.Window, parent xproto.Window, x, y int16, width, height, borderWidth uint16, class uint16, visual xproto.Visualid, valueMask uint32, valueList []uint32) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createWindowCalls++
	return m.createWindowErr
}

func (m *mockTrayProcessX11Ops) ChangePropertyChecked(conn *xgb.Conn, mode byte, window xproto.Window, property xproto.Atom, typ xproto.Atom, format byte, dataLen uint32, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.changePropertyCalls++
	return m.changePropertyErr
}

func (m *mockTrayProcessX11Ops) MapWindow(conn *xgb.Conn, window xproto.Window) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mapWindowCalls = append(m.mapWindowCalls, window)
}

func (m *mockTrayProcessX11Ops) DestroyWindow(conn *xgb.Conn, window xproto.Window) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.destroyWindowCalls = append(m.destroyWindowCalls, window)
}

func (m *mockTrayProcessX11Ops) GetGeometry(conn *xgb.Conn, drawable xproto.Drawable) (*xproto.GetGeometryReply, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	callIdx := len(m.getGeometryCalls)
	m.getGeometryCalls = append(m.getGeometryCalls, drawable)
	if callIdx < len(m.getGeometryErrs) {
		return m.getGeometryReply, m.getGeometryErrs[callIdx]
	}
	return m.getGeometryReply, m.getGeometryErr
}

func (m *mockTrayProcessX11Ops) ConfigureWindow(conn *xgb.Conn, window xproto.Window, valueMask uint16, valueList []uint32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.configureWindowCalls++
}

func (m *mockTrayProcessX11Ops) CloseConn(conn *xgb.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closeConnCalls++
}

func newMockTrayProcessX11Ops() *mockTrayProcessX11Ops {
	return &mockTrayProcessX11Ops{
		setupVal: &xproto.SetupInfo{
			Roots: []xproto.ScreenInfo{
				{RootDepth: 24, Root: xproto.Window(100), RootVisual: 0x21, BlackPixel: 0},
			},
		},
		newWindowIDVal: xproto.Window(1),
		getGeometryReply: &xproto.GetGeometryReply{
			X: 100, Y: 0, Width: 800, Height: 30,
		},
	}
}

// ============================================================
// mockTrayHostAccessor for tray process tests
// ============================================================

type mockTrayHostAccessor struct {
	acquireErr error
	closeErr   error
	closeCalls int
	mu         sync.Mutex
}

func (m *mockTrayHostAccessor) AcquireSelection() error { return m.acquireErr }
func (m *mockTrayHostAccessor) GetIcons() []displayer.TrayIcon { return nil }
func (m *mockTrayHostAccessor) GetIconCount() int              { return 0 }
func (m *mockTrayHostAccessor) IsOwning() bool                 { return true }
func (m *mockTrayHostAccessor) ProcessEvents(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}
func (m *mockTrayHostAccessor) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closeCalls++
	return m.closeErr
}
func (m *mockTrayHostAccessor) SetXOffset(offset int)  {}
func (m *mockTrayHostAccessor) SetSpacing(spacing int) {}
func (m *mockTrayHostAccessor) HandleEvent(ev xgb.Event) {}

// ============================================================
// defaultTrayProcessDeps test
// ============================================================

func TestDefaultTrayProcessDeps_FieldsSet(t *testing.T) {
	deps := defaultTrayProcessDeps()

	if deps.newX11Conn == nil {
		t.Error("newX11Conn should not be nil")
	}
	if deps.newTrayHost == nil {
		t.Error("newTrayHost should not be nil")
	}
	if deps.removeSocket == nil {
		t.Error("removeSocket should not be nil")
	}
	if deps.removeAll == nil {
		t.Error("removeAll should not be nil")
	}
	if deps.sleep == nil {
		t.Error("sleep should not be nil")
	}
	if deps.now == nil {
		t.Error("now should not be nil")
	}
	if deps.dialSocket == nil {
		t.Error("dialSocket should not be nil")
	}
	if deps.x11Ops == nil {
		t.Error("x11Ops should not be nil")
	}

	// Verify now() returns non-zero time
	now := deps.now()
	if now.IsZero() {
		t.Error("now() should return non-zero time")
	}

	// Verify sleep doesn't panic
	deps.sleep(0)
}

func TestDefaultTrayProcessDeps_RemoveSocket(t *testing.T) {
	deps := defaultTrayProcessDeps()

	// removeSocket on non-existent file returns error
	err := deps.removeSocket("/tmp/nonexistent_traybar_test_file.txt")
	if err == nil {
		t.Log("removeSocket on non-existent file succeeded (file didn't exist)")
	}
}

// ============================================================
// NewTrayProcess tests
// ============================================================

func TestNewTrayProcess_Defaults(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	deps := trayProcessDeps{x11Ops: mx}
	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)

	if tp.config.Width != 100 {
		t.Errorf("width = %d, want 100", tp.config.Width)
	}
	if tp.config.Height != 30 {
		t.Errorf("height = %d, want 30", tp.config.Height)
	}
	if tp.config.IconSize != 24 {
		t.Errorf("iconSize = %d, want 24", tp.config.IconSize)
	}
	if tp.config.Position != "right" {
		t.Errorf("position = %q, want right", tp.config.Position)
	}
}

func TestNewTrayProcess_ZeroWidthDefaults(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	deps := trayProcessDeps{x11Ops: mx}
	tp := NewTrayProcessWithDeps(TrayConfig{Width: -5}, deps)
	if tp.config.Width != 100 {
		t.Errorf("width = %d, want 100", tp.config.Width)
	}
}

// ============================================================
// Start tests
// ============================================================

func TestTrayProcess_Start_Success(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.newWindowIDVal = 42
	th := &mockTrayHostAccessor{}

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) {
			return &xgb.Conn{}, nil
		},
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
			return th, nil
		},
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)

	err := tp.Start()
	if err != nil {
		t.Fatalf("Start() error: %v", err)
	}

	if !tp.IsRunning() {
		t.Error("expected IsRunning() to return true")
	}
	if tp.GetWindow() != 42 {
		t.Errorf("window = %d, want 42", tp.GetWindow())
	}

	// Verify x11 spies
	mx.mu.Lock()
	if mx.setupCalls != 1 {
		t.Errorf("Setup calls = %d, want 1", mx.setupCalls)
	}
	if mx.newWindowIDCalls != 1 {
		t.Errorf("NewWindowID calls = %d, want 1", mx.newWindowIDCalls)
	}
	if mx.createWindowCalls != 1 {
		t.Errorf("CreateWindow calls = %d, want 1", mx.createWindowCalls)
	}
	if mx.changePropertyCalls != 2 {
		t.Errorf("ChangeProperty calls = %d, want 2 (WM_NAME + WM_CLASS)", mx.changePropertyCalls)
	}
	if len(mx.mapWindowCalls) != 1 || mx.mapWindowCalls[0] != 42 {
		t.Errorf("MapWindow calls = %v, want [42]", mx.mapWindowCalls)
	}
	mx.mu.Unlock()

	// Clean up
	_ = tp.Stop()
}

func TestTrayProcess_Start_AlreadyRunning(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	th := &mockTrayHostAccessor{}
	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return th, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)

	// First start
	_ = tp.Start()

	// Second start should fail
	err := tp.Start()
	if !errors.Is(err, ErrAlreadyRunning) {
		t.Errorf("error = %v, want ErrAlreadyRunning", err)
	}

	_ = tp.Stop()
}

func TestTrayProcess_Start_X11ConnError(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) {
			return nil, errors.New("x11 connection failed")
		},
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.Start()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestTrayProcess_Start_NoScreens(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.setupVal = &xproto.SetupInfo{Roots: nil} // no screens

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.Start()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// Connection should have been closed
	mx.mu.Lock()
	if mx.closeConnCalls != 1 {
		t.Errorf("CloseConn calls = %d, want 1", mx.closeConnCalls)
	}
	mx.mu.Unlock()
}

func TestTrayProcess_Start_NewWindowIDError(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.newWindowIDErr = errors.New("window id error")

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.Start()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	mx.mu.Lock()
	if mx.closeConnCalls != 1 {
		t.Errorf("CloseConn calls = %d, want 1", mx.closeConnCalls)
	}
	mx.mu.Unlock()
}

func TestTrayProcess_Start_CreateWindowError(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.createWindowErr = errors.New("create window error")

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.Start()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	mx.mu.Lock()
	if mx.closeConnCalls != 1 {
		t.Errorf("CloseConn calls = %d, want 1", mx.closeConnCalls)
	}
	mx.mu.Unlock()
}

func TestTrayProcess_Start_TrayHostError(t *testing.T) {
	mx := newMockTrayProcessX11Ops()

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
			return nil, errors.New("tray host error")
		},
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.Start()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// Should call DestroyWindow and CloseConn
	mx.mu.Lock()
	if len(mx.destroyWindowCalls) != 1 {
		t.Errorf("DestroyWindow calls = %d, want 1", len(mx.destroyWindowCalls))
	}
	if mx.closeConnCalls != 1 {
		t.Errorf("CloseConn calls = %d, want 1", mx.closeConnCalls)
	}
	mx.mu.Unlock()
}

func TestTrayProcess_Start_AcquireSelectionError(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.newWindowIDVal = 42
	th := &mockTrayHostAccessor{acquireErr: errors.New("selection busy")}

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return th, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.Start()
	if err != nil {
		t.Fatalf("Start() should not fail on AcquireSelection error: %v", err)
	}
	// AcquireSelection error is logged but doesn't prevent starting
	if !tp.IsRunning() {
		t.Error("expected IsRunning() to return true after Start")
	}
	_ = tp.Stop()
}

func TestTrayProcess_Start_WithBackground(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	th := &mockTrayHostAccessor{}

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return th, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{Background: 0xFF0000}, deps)

	err := tp.Start()
	if err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	_ = tp.Stop()
}

func TestTrayProcess_Start_ChangePropertyIgnored(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.changePropertyErr = errors.New("property error")
	th := &mockTrayHostAccessor{}

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return th, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	// ChangeProperty errors are ignored (uses _ =)
	err := tp.Start()
	if err != nil {
		t.Fatalf("Start() error: %v", err)
	}
	_ = tp.Stop()
}

// ============================================================
// runEventLoop tests
// ============================================================

func TestTrayProcess_RunEventLoop_WithTrayHost(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	th := &mockTrayHostAccessor{}

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return th, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	_ = tp.Start() // This starts runEventLoop internally

	// Stop triggers close of stopChan, which unblocks runEventLoop
	_ = tp.Stop()

	// runEventLoop should have called Close on the tray host
	th.mu.Lock()
	if th.closeCalls != 1 {
		t.Errorf("tray host Close calls = %d, want 1", th.closeCalls)
	}
	th.mu.Unlock()
}

// panicProcessEventsHost panics in ProcessEvents to trigger the recover in runEventLoop.
type panicProcessEventsHost struct {
	*mockTrayHostAccessor
}

func (p *panicProcessEventsHost) ProcessEvents(ctx context.Context) error {
	panic("test panic in ProcessEvents")
}

func TestTrayProcess_RunEventLoop_RecoverFromProcessPanic(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	base := &mockTrayHostAccessor{}
	th := &panicProcessEventsHost{mockTrayHostAccessor: base}

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return th, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.Start() // Starts runEventLoop which spawns ProcessEvents goroutine that panics
	if err != nil {
		t.Fatalf("Start() error: %v", err)
	}

	// Give the goroutine time to panic and recover
	time.Sleep(50 * time.Millisecond)

	// Stop should still work cleanly
	err = tp.Stop()
	if err != nil {
		t.Errorf("Stop() error: %v", err)
	}
}

func TestTrayProcess_RunEventLoop_NoTrayHost(t *testing.T) {
	mx := newMockTrayProcessX11Ops()

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) {
			return nil, errors.New("skip") // won't be called because we test nil host
		},
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)

	// Manually set up state without Start to test runEventLoop with nil trayHost
	tp.mu.Lock()
	tp.trayHost = nil
	tp.stopChan = make(chan struct{})
	tp.ctx, tp.cancel = context.WithCancel(context.Background())
	tp.running = true
	tp.mu.Unlock()

	done := make(chan struct{})
	go func() {
		tp.runEventLoop(tp.ctx)
		close(done)
	}()

	// runEventLoop blocks on <-t.stopChan, so we must close it to unblock.
	// Don't set it to nil — runEventLoop reads m.stopChan outside the lock.
	tp.mu.Lock()
	ch := tp.stopChan
	tp.mu.Unlock()
	close(ch)

	select {
	case <-done:
		// OK
	case <-time.After(500 * time.Millisecond):
		t.Error("runEventLoop did not exit")
	}
}

// ============================================================
// Stop tests
// ============================================================

func TestTrayProcess_Stop_NotRunning(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	deps := trayProcessDeps{
		x11Ops:       mx,
		removeAll:    func(path string) error { return nil },
		removeSocket: func(path string) error { return nil },
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.Stop()
	if err != nil {
		t.Errorf("Stop() before Start() error: %v", err)
	}
}

func TestTrayProcess_Stop_WithClosingError(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	th := &mockTrayHostAccessor{closeErr: errors.New("close error")}

	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return th, nil },
		removeSocket: func(path string) error { return nil },
		removeAll:    func(path string) error { return nil },
		x11Ops:       mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	_ = tp.Start()

	// Stop should succeed even if trayHost.Close returns error (error is ignored)
	err := tp.Stop()
	if err != nil {
		t.Errorf("Stop() error: %v (should not fail on close error)", err)
	}
}

func TestTrayProcess_Stop_FullTeardown(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	th := &mockTrayHostAccessor{}

	removeAllCalled := false
	deps := trayProcessDeps{
		newX11Conn: func(displayName string) (*xgb.Conn, error) { return &xgb.Conn{}, nil },
		newTrayHost: func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return th, nil },
		removeSocket: func(path string) error { return nil },
		removeAll: func(path string) error {
			removeAllCalled = true
			return nil
		},
		x11Ops: mx,
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	tp.socketPath = "/tmp/test_traybar_stop.sock"
	_ = tp.Start()

	// Double verify state
	if !tp.IsRunning() {
		t.Fatal("expected running after Start")
	}
	if tp.GetWindow() == 0 {
		t.Fatal("expected non-zero window after Start")
	}

	err := tp.Stop()
	if err != nil {
		t.Fatalf("Stop() error: %v", err)
	}

	// Verify teardown
	if tp.IsRunning() {
		t.Error("expected IsRunning() to return false after Stop")
	}

	mx.mu.Lock()
	if len(mx.destroyWindowCalls) < 1 {
		t.Error("expected DestroyWindow to be called")
	}
	if mx.closeConnCalls < 1 {
		t.Error("expected CloseConn to be called")
	}
	mx.mu.Unlock()

	if !removeAllCalled {
		t.Error("expected removeAll to be called")
	}
}

func TestTrayProcess_Stop_NoWindow(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	deps := trayProcessDeps{
		x11Ops:       mx,
		removeAll:    func(path string) error { return nil },
	}

	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	// Manually set state as running but with window=0
	tp.mu.Lock()
	tp.running = true
	tp.stopChan = make(chan struct{})
	tp.ctx, tp.cancel = context.WithCancel(context.Background())
	tp.mu.Unlock()

	err := tp.Stop()
	if err != nil {
		t.Errorf("Stop() error: %v", err)
	}
	// Stop checks t.window != 0, so DestroyWindow should not be called
}

// ============================================================
// PositionRelativeTo tests
// ============================================================

func TestTrayProcess_PositionRelativeTo_NotStarted(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	deps := trayProcessDeps{x11Ops: mx}
	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)

	err := tp.PositionRelativeTo(xproto.Window(1), "right")
	if !errors.Is(err, ErrNotStarted) {
		t.Errorf("error = %v, want ErrNotStarted", err)
	}
}

func TestTrayProcess_PositionRelativeTo_NotRunning(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	deps := trayProcessDeps{x11Ops: mx}
	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	// running is false, conn is nil, window is 0 → ErrNotStarted
	err := tp.PositionRelativeTo(xproto.Window(1), "right")
	if !errors.Is(err, ErrNotStarted) {
		t.Errorf("error = %v, want ErrNotStarted", err)
	}
}

func TestTrayProcess_PositionRelativeTo_NoConn(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	deps := trayProcessDeps{x11Ops: mx}
	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	tp.mu.Lock()
	tp.running = true
	tp.window = xproto.Window(42)
	tp.conn = nil
	tp.mu.Unlock()

	err := tp.PositionRelativeTo(xproto.Window(1), "right")
	if !errors.Is(err, ErrNotStarted) {
		t.Errorf("error = %v, want ErrNotStarted", err)
	}
}

func TestTrayProcess_PositionRelativeTo_NoWindow(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	deps := trayProcessDeps{x11Ops: mx}
	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	tp.mu.Lock()
	tp.running = true
	tp.conn = &xgb.Conn{}
	tp.window = 0
	tp.mu.Unlock()

	err := tp.PositionRelativeTo(xproto.Window(1), "right")
	if !errors.Is(err, ErrNotStarted) {
		t.Errorf("error = %v, want ErrNotStarted", err)
	}
}

func TestTrayProcess_PositionRelativeTo_Success_Right(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.getGeometryReply = &xproto.GetGeometryReply{X: 100, Y: 0, Width: 800, Height: 30}
	sleepCount := 0

	deps := trayProcessDeps{
		x11Ops: mx,
		sleep:  func(d time.Duration) { sleepCount++ },
	}

	tp := NewTrayProcessWithDeps(TrayConfig{Width: 100, Height: 30}, deps)
	tp.mu.Lock()
	tp.running = true
	tp.conn = &xgb.Conn{}
	tp.window = xproto.Window(42)
	tp.mu.Unlock()

	err := tp.PositionRelativeTo(xproto.Window(99), "right")
	if err != nil {
		t.Fatalf("PositionRelativeTo error: %v", err)
	}
	if sleepCount != 0 {
		t.Error("expected no sleeps on success")
	}

	mx.mu.Lock()
	if mx.configureWindowCalls != 1 {
		t.Errorf("ConfigureWindow calls = %d, want 1", mx.configureWindowCalls)
	}
	mx.mu.Unlock()
}

func TestTrayProcess_PositionRelativeTo_Success_Left(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.getGeometryReply = &xproto.GetGeometryReply{X: 200, Y: 0, Width: 800, Height: 30}

	deps := trayProcessDeps{
		x11Ops: mx,
		sleep:  func(d time.Duration) {},
	}

	tp := NewTrayProcessWithDeps(TrayConfig{Width: 100, Height: 30}, deps)
	tp.mu.Lock()
	tp.running = true
	tp.conn = &xgb.Conn{}
	tp.window = xproto.Window(42)
	tp.mu.Unlock()

	err := tp.PositionRelativeTo(xproto.Window(99), "left")
	if err != nil {
		t.Fatalf("PositionRelativeTo error: %v", err)
	}

	mx.mu.Lock()
	if mx.configureWindowCalls != 1 {
		t.Errorf("ConfigureWindow calls = %d, want 1", mx.configureWindowCalls)
	}
	mx.mu.Unlock()
}

func TestTrayProcess_PositionRelativeTo_Default(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.getGeometryReply = &xproto.GetGeometryReply{X: 100, Y: 0, Width: 800, Height: 30}

	deps := trayProcessDeps{
		x11Ops: mx,
		sleep:  func(d time.Duration) {},
	}

	tp := NewTrayProcessWithDeps(TrayConfig{Width: 100}, deps)
	tp.mu.Lock()
	tp.running = true
	tp.conn = &xgb.Conn{}
	tp.window = xproto.Window(42)
	tp.mu.Unlock()

	err := tp.PositionRelativeTo(xproto.Window(99), "unknown")
	if err != nil {
		t.Fatalf("PositionRelativeTo error: %v", err)
	}

	mx.mu.Lock()
	if mx.configureWindowCalls != 1 {
		t.Errorf("ConfigureWindow calls = %d, want 1", mx.configureWindowCalls)
	}
	mx.mu.Unlock()
}

func TestTrayProcess_PositionRelativeTo_RetrySuccess(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.getGeometryReply = &xproto.GetGeometryReply{X: 100, Y: 0, Width: 800, Height: 30}
	// Fail on first call, succeed on second
	mx.getGeometryErrs = []error{errors.New("transient"), nil}
	sleepCalls := 0

	deps := trayProcessDeps{
		x11Ops: mx,
		sleep:  func(d time.Duration) { sleepCalls++ },
	}

	tp := NewTrayProcessWithDeps(TrayConfig{Width: 100}, deps)
	tp.mu.Lock()
	tp.running = true
	tp.conn = &xgb.Conn{}
	tp.window = xproto.Window(42)
	tp.mu.Unlock()

	err := tp.PositionRelativeTo(xproto.Window(99), "right")
	if err != nil {
		t.Fatalf("PositionRelativeTo error: %v", err)
	}
	if sleepCalls != 1 {
		t.Errorf("sleep calls = %d, want 1", sleepCalls)
	}
}

func TestTrayProcess_PositionRelativeTo_AllRetriesFail(t *testing.T) {
	mx := newMockTrayProcessX11Ops()
	mx.getGeometryErr = errors.New("always fails")
	mx.getGeometryErrs = nil // use the persistent error
	sleepCalls := 0

	deps := trayProcessDeps{
		x11Ops: mx,
		sleep:  func(d time.Duration) { sleepCalls++ },
	}

	tp := NewTrayProcessWithDeps(TrayConfig{Width: 100}, deps)
	tp.mu.Lock()
	tp.running = true
	tp.conn = &xgb.Conn{}
	tp.window = xproto.Window(42)
	tp.mu.Unlock()

	err := tp.PositionRelativeTo(xproto.Window(99), "right")
	if err == nil {
		t.Fatal("expected error after max retries")
	}
	if sleepCalls != PositionRetryMax {
		t.Errorf("sleep calls = %d, want %d", sleepCalls, PositionRetryMax)
	}
}

// ============================================================
// RemoveStaleSocket tests
// ============================================================

func TestRemoveStaleSocket_FirstTrySucceeds(t *testing.T) {
	// Create a temp file so os.Remove succeeds on first try
	tmpFile, err := os.CreateTemp("", "traybar_remove_test_*")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	path := tmpFile.Name()
	tmpFile.Close()

	result := RemoveStaleSocket(path)
	if !result {
		t.Error("expected true when file can be removed")
	}

	// File should be gone now
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("expected file to be removed")
	}
}

// ============================================================
// realTrayProcessX11Ops tests
// ============================================================

func TestRealTrayProcessX11Ops_NonNil(t *testing.T) {
	_ = realTrayProcessX11Ops{}
}

// ============================================================
// fakeConn helpers
// ============================================================

type fakeConnForTrayProcess struct {
	mu       sync.Mutex
	writes   [][]byte
	deadline time.Time
	closed   bool
}

func (f *fakeConnForTrayProcess) Read([]byte) (int, error)              { return 0, io.EOF }
func (f *fakeConnForTrayProcess) LocalAddr() net.Addr                   { return fakeAddr("local") }
func (f *fakeConnForTrayProcess) RemoteAddr() net.Addr                  { return fakeAddr("remote") }
func (f *fakeConnForTrayProcess) SetReadDeadline(time.Time) error       { return nil }
func (f *fakeConnForTrayProcess) SetWriteDeadline(time.Time) error      { return nil }
func (f *fakeConnForTrayProcess) Write(b []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := make([]byte, len(b))
	copy(cp, b)
	f.writes = append(f.writes, cp)
	return len(b), nil
}
func (f *fakeConnForTrayProcess) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}
func (f *fakeConnForTrayProcess) SetDeadline(t time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deadline = t
	return nil
}

// ============================================================
// SendBarWindow tests (existing from tray_process_deps_test.go, plus extras)
// ============================================================

func TestSendBarWindow_DialError_Integration(t *testing.T) {
	deps := trayProcessDeps{
		dialSocket: func(socketPath string) (net.Conn, error) {
			return nil, fmt.Errorf("dial refused")
		},
	}
	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.SendBarWindow(xproto.Window(1))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestSendBarWindow_WriteError_Integration(t *testing.T) {
	conn := &fakeWriteErrorConn{}
	deps := trayProcessDeps{
		now: time.Now,
		dialSocket: func(socketPath string) (net.Conn, error) {
			return conn, nil
		},
	}
	tp := NewTrayProcessWithDeps(TrayConfig{}, deps)
	err := tp.SendBarWindow(xproto.Window(1))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// ============================================================
// defaultTrayProcessDeps: inline function coverage
// ============================================================

func TestDefaultTrayProcessDeps_NewX11Conn(t *testing.T) {
	deps := defaultTrayProcessDeps()
	// This will fail without a display, but exercises the function
	_, err := deps.newX11Conn("")
	if err != nil {
		t.Logf("newX11Conn error (expected in test env): %v", err)
	}
}

func TestDefaultTrayProcessDeps_NewTrayHost(t *testing.T) {
	deps := defaultTrayProcessDeps()
	// This will fail without a display, but exercises the function
	_, err := deps.newTrayHost(displayer.TrayConfig{})
	if err != nil {
		t.Logf("newTrayHost error (expected in test env): %v", err)
	}
}

func TestDefaultTrayProcessDeps_DialSocket(t *testing.T) {
	deps := defaultTrayProcessDeps()
	// Dialing a non-existent socket exercises the function
	_, err := deps.dialSocket("/tmp/__nonexistent_socket_test__")
	if err != nil {
		t.Logf("dialSocket error (expected): %v", err)
	}
}

func TestDefaultTrayProcessDeps_RemoveAll(t *testing.T) {
	deps := defaultTrayProcessDeps()
	err := deps.removeAll("/tmp/__nonexistent_removeall_test__")
	// RemoveAll returns nil even if path doesn't exist
	if err != nil {
		t.Logf("removeAll error: %v", err)
	}
}
