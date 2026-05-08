package traybar

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"sync"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	displayer "toolkit/displayer"
	x11tray "toolkit/displayer/x11/tray"
	"toolkit/log"
)

// SocketPath is the Unix domain socket path for traybar IPC.
const (
	SocketPath        = "/tmp/ui_toolkit_tray.sock"
	SocketTimeout     = 10 * time.Second
	PositionRetryMax  = 5
	PositionRetryWait = 500 * time.Millisecond
	SocketRetryMax    = 3
	SocketRetryDelay  = 100 * time.Millisecond
)

// ErrNotStarted is returned when operations are attempted before Start.
// ErrAlreadyRunning is returned when trying to start an already-running process.
var (
	ErrNotStarted     = errors.New("tray process not started")
	ErrAlreadyRunning = errors.New("tray process already running")
)

// trayProcessX11Ops wraps xproto operations used by TrayProcess for testability.
type trayProcessX11Ops interface {
	Setup(conn *xgb.Conn) *xproto.SetupInfo
	NewWindowID(conn *xgb.Conn) (xproto.Window, error)
	CreateWindowChecked(conn *xgb.Conn, depth byte, wid xproto.Window, parent xproto.Window, x, y int16, width, height, borderWidth uint16, class uint16, visual xproto.Visualid, valueMask uint32, valueList []uint32) error
	ChangePropertyChecked(conn *xgb.Conn, mode byte, window xproto.Window, property xproto.Atom, typ xproto.Atom, format byte, dataLen uint32, data []byte) error
	MapWindow(conn *xgb.Conn, window xproto.Window)
	DestroyWindow(conn *xgb.Conn, window xproto.Window)
	GetGeometry(conn *xgb.Conn, drawable xproto.Drawable) (*xproto.GetGeometryReply, error)
	ConfigureWindow(conn *xgb.Conn, window xproto.Window, valueMask uint16, valueList []uint32)
	CloseConn(conn *xgb.Conn)
}

// realTrayProcessX11Ops is the production implementation backed by xproto.
type realTrayProcessX11Ops struct{}

func (realTrayProcessX11Ops) Setup(conn *xgb.Conn) *xproto.SetupInfo { return xproto.Setup(conn) }
func (realTrayProcessX11Ops) NewWindowID(conn *xgb.Conn) (xproto.Window, error) {
	return xproto.NewWindowId(conn)
}
func (realTrayProcessX11Ops) CreateWindowChecked(conn *xgb.Conn, depth byte, wid xproto.Window, parent xproto.Window, x, y int16, width, height, borderWidth uint16, class uint16, visual xproto.Visualid, valueMask uint32, valueList []uint32) error {
	return xproto.CreateWindowChecked(conn, depth, wid, parent, x, y, width, height, borderWidth, class, visual, valueMask, valueList).Check()
}
func (realTrayProcessX11Ops) ChangePropertyChecked(conn *xgb.Conn, mode byte, window xproto.Window, property xproto.Atom, typ xproto.Atom, format byte, dataLen uint32, data []byte) error {
	return xproto.ChangePropertyChecked(conn, mode, window, property, typ, format, dataLen, data).Check()
}
func (realTrayProcessX11Ops) MapWindow(conn *xgb.Conn, window xproto.Window) {
	xproto.MapWindow(conn, window)
}
func (realTrayProcessX11Ops) DestroyWindow(conn *xgb.Conn, window xproto.Window) {
	xproto.DestroyWindow(conn, window)
}
func (realTrayProcessX11Ops) GetGeometry(conn *xgb.Conn, drawable xproto.Drawable) (*xproto.GetGeometryReply, error) {
	return xproto.GetGeometry(conn, drawable).Reply()
}
func (realTrayProcessX11Ops) ConfigureWindow(conn *xgb.Conn, window xproto.Window, valueMask uint16, valueList []uint32) {
	xproto.ConfigureWindow(conn, window, valueMask, valueList)
}
func (realTrayProcessX11Ops) CloseConn(conn *xgb.Conn) {
	conn.Close()
}

type trayProcessDeps struct {
	newX11Conn   func(displayName string) (*xgb.Conn, error)
	newTrayHost  func(cfg displayer.TrayConfig) (trayHostAccessor, error)
	removeSocket func(path string) error
	removeAll    func(path string) error
	sleep        func(time.Duration)
	now          func() time.Time
	dialSocket   func(path string) (net.Conn, error)
	x11Ops       trayProcessX11Ops
}

func defaultTrayProcessDeps() trayProcessDeps {
	return trayProcessDeps{
		newX11Conn:   func(displayName string) (*xgb.Conn, error) { return xgb.NewConnDisplay(displayName) },
		newTrayHost:  func(cfg displayer.TrayConfig) (trayHostAccessor, error) { return x11tray.NewTrayHost(cfg) },
		removeSocket: os.Remove,
		removeAll:    os.RemoveAll,
		sleep:        time.Sleep,
		now:          time.Now,
		dialSocket: func(socketPath string) (net.Conn, error) {
			return net.DialUnix("unix", nil, &net.UnixAddr{Name: socketPath, Net: "unix"})
		},
		x11Ops: realTrayProcessX11Ops{},
	}
}

// TrayConfig holds configuration for the tray process window.
type TrayConfig struct {
	Width      int
	Height     int
	Position   string
	Background uint32
	IconSize   int
}

// TrayProcess manages the X11 tray window lifecycle.
type TrayProcess struct {
	mu         sync.RWMutex
	running    bool
	conn       *xgb.Conn
	window     xproto.Window
	screen     *xproto.ScreenInfo
	trayHost   trayHostAccessor
	config     TrayConfig
	stopChan   chan struct{}
	doneChan   chan struct{}
	socketPath string
	ctx        context.Context
	cancel     context.CancelFunc
	deps       trayProcessDeps
}

// NewTrayProcess creates a new TrayProcess with the given config.
func NewTrayProcess(config TrayConfig) *TrayProcess {
	return NewTrayProcessWithDeps(config, defaultTrayProcessDeps())
}

// NewTrayProcessWithDeps creates a TrayProcess with custom dependencies for testing.
func NewTrayProcessWithDeps(config TrayConfig, deps trayProcessDeps) *TrayProcess {
	if config.Width <= 0 {
		config.Width = 100
	}
	if config.Height <= 0 {
		config.Height = 30
	}
	if config.IconSize <= 0 {
		config.IconSize = 24
	}
	if config.Position == "" {
		config.Position = "right"
	}

	return &TrayProcess{
		config:     config,
		stopChan:   make(chan struct{}),
		doneChan:   make(chan struct{}),
		socketPath: SocketPath,
		deps:       deps,
	}
}

// RemoveStaleSocket removes a leftover Unix domain socket from a previous run.
// It returns true if removal was successful or the socket didn't exist.
func RemoveStaleSocket(socketPath string) bool {
	deps := defaultTrayProcessDeps()
	for i := 0; i < SocketRetryMax; i++ {
		if i > 0 {
			deps.sleep(SocketRetryDelay)
		}
		if err := deps.removeSocket(socketPath); err == nil {
			return true
		}
	}
	return false
}

// Start initializes the X11 tray window and begins the event loop.
func (t *TrayProcess) Start() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		return ErrAlreadyRunning
	}

	RemoveStaleSocket(t.socketPath)

	if err := t.initX11Connection(); err != nil {
		return err
	}

	bgColor := resolveBackgroundColor(t.screen, t.config.Background)

	windowID, err := t.createTrayWindow(bgColor)
	if err != nil {
		t.deps.x11Ops.CloseConn(t.conn)
		return err
	}
	t.window = windowID

	th, err := t.deps.newTrayHost(displayer.TrayConfig{
		Conn:      t.conn,
		Screen:    0,
		BarWindow: windowID,
		IconSize:  t.config.IconSize,
		BarHeight: t.config.Height,
	})
	if err != nil {
		t.deps.x11Ops.DestroyWindow(t.conn, windowID)
		t.deps.x11Ops.CloseConn(t.conn)
		return fmt.Errorf("failed to create tray host: %w", err)
	}
	t.trayHost = th

	t.finalizeStartup()
	return nil
}

func (t *TrayProcess) initX11Connection() error {
	conn, err := t.deps.newX11Conn("")
	if err != nil {
		return fmt.Errorf("failed to connect to X11: %w", err)
	}
	t.conn = conn

	setup := t.deps.x11Ops.Setup(conn)
	if len(setup.Roots) == 0 {
		t.deps.x11Ops.CloseConn(conn)
		t.conn = nil
		return errors.New("no X11 screens available")
	}
	t.screen = &setup.Roots[0]
	return nil
}

func resolveBackgroundColor(screen *xproto.ScreenInfo, bgColor uint32) uint32 {
	if bgColor == 0 {
		return screen.BlackPixel
	}
	return bgColor
}

func (t *TrayProcess) createTrayWindow(bgColor uint32) (xproto.Window, error) {
	windowID, err := t.deps.x11Ops.NewWindowID(t.conn)
	if err != nil {
		return 0, fmt.Errorf("failed to create window ID: %w", err)
	}

	err = t.deps.x11Ops.CreateWindowChecked(t.conn, t.screen.RootDepth, windowID, t.screen.Root,
		0, 0, safeUint16(t.config.Width), safeUint16(t.config.Height), 0,
		xproto.WindowClassInputOutput, t.screen.RootVisual,
		xproto.CwBackPixel, []uint32{bgColor})
	if err != nil {
		return 0, fmt.Errorf("failed to create window: %w", err)
	}

	setWindowProperties(t.deps.x11Ops, t.conn, windowID)
	log.Debug("tray: created window", "window", windowID, "width", t.config.Width, "height", t.config.Height)
	return windowID, nil
}

func setWindowProperties(x11Ops trayProcessX11Ops, conn *xgb.Conn, windowID xproto.Window) {
	windowname := fmt.Sprintf("ui_toolkit_tray_%d", windowID)
	if err := x11Ops.ChangePropertyChecked(conn, xproto.PropModeReplace, windowID,
		xproto.AtomWmName, xproto.AtomString, 8, safeUint32(len(windowname)), []byte(windowname)); err != nil {
		log.Debug("tray: set WM_NAME property", "error", err)
	}

	class := append([]byte("ui_toolkit"), 0)
	class = append(class, []byte("tray")...)
	if err := x11Ops.ChangePropertyChecked(conn, xproto.PropModeReplace, windowID,
		xproto.AtomWmClass, xproto.AtomString, 8, safeUint32(len(class)), class); err != nil {
		log.Debug("tray: set WM_CLASS property", "error", err)
	}
}

func (t *TrayProcess) finalizeStartup() {
	if err := t.trayHost.AcquireSelection(); err != nil {
		log.Warn("tray: failed to acquire selection", "error", err)
	}

	t.deps.x11Ops.MapWindow(t.conn, t.window)

	t.ctx, t.cancel = context.WithCancel(context.Background())
	t.running = true

	go t.runEventLoop(t.ctx)

	log.Info("tray: process started", "window", t.window)
}

func (t *TrayProcess) runEventLoop(ctx context.Context) {
	if t.trayHost != nil {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Error("tray: panic in ProcessEvents", "panic", r)
				}
			}()
			if err := t.trayHost.ProcessEvents(ctx); err != nil {
				log.Debug("tray: ProcessEvents error", "error", err)
			}
			log.Debug("tray: ProcessEvents returned")
		}()
	}

	<-t.stopChan
	log.Debug("tray: event loop exiting")
	if t.trayHost != nil {
		if err := t.trayHost.Close(); err != nil {
			log.Debug("tray: close tray host in event loop", "error", err)
		}
	}
	if t.doneChan != nil {
		close(t.doneChan)
	}
}

// Stop shuts down the tray process and cleans up resources.
func (t *TrayProcess) Stop() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return nil
	}

	if t.cancel != nil {
		t.cancel()
	}

	close(t.stopChan)

	if t.doneChan != nil {
		select {
		case <-t.doneChan:
		case <-time.After(500 * time.Millisecond):
		}
	}

	if t.window != 0 {
		t.deps.x11Ops.DestroyWindow(t.conn, t.window)
	}

	if t.conn != nil {
		t.deps.x11Ops.CloseConn(t.conn)
	}

	if err := t.deps.removeAll(t.socketPath); err != nil {
		log.Debug("tray: remove socket path", "error", err)
	}

	t.running = false

	log.Info("tray: process stopped")
	return nil
}

// GetWindow returns the X11 window ID of the tray.
func (t *TrayProcess) GetWindow() xproto.Window {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.window
}

// IsRunning reports whether the tray process is currently running.
func (t *TrayProcess) IsRunning() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.running
}

// PositionRelativeTo positions the tray window relative to the bar window.
func (t *TrayProcess) PositionRelativeTo(barWindow xproto.Window, position string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running || t.conn == nil || t.window == 0 {
		return ErrNotStarted
	}

	for i := 0; i < PositionRetryMax; i++ {
		geo, err := t.deps.x11Ops.GetGeometry(t.conn, xproto.Drawable(barWindow))
		if err != nil {
			log.Warn("tray: failed to get bar window geometry, retrying", "attempt", i+1, "error", err)
			t.deps.sleep(PositionRetryWait)
			continue
		}

		x, y, err := calculateTrayPosition(t.config.Width, geo, position)
		if err != nil {
			log.Warn("tray: position calculation error", "error", err)
			continue
		}

		t.deps.x11Ops.ConfigureWindow(t.conn, t.window,
			xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{safeUint32FromInt16(x), safeUint32FromInt16(y)})

		log.Debug("tray: positioned", "position", position, "x", x, "y", y)
		return nil
	}

	return errors.New("failed to position tray window after max retries")
}

func calculateTrayPosition(width int, geo *xproto.GetGeometryReply, position string) (x, y int16, err error) {
	widthI16, err := safeInt16(width)
	if err != nil {
		return 0, 0, err
	}
	geoWidthI16, err := safeInt16FromUint16(geo.Width)
	if err != nil {
		return 0, 0, err
	}
	switch position {
	case "left":
		return geo.X - widthI16, geo.Y, nil
	default: // "right" or unknown
		return geo.X + geoWidthI16, geo.Y, nil
	}
}

// SocketPath returns the Unix socket path for IPC.
func (t *TrayProcess) SocketPath() string {
	return t.socketPath
}

// SendBarWindow sends the bar window ID to the tray host via IPC.
func (t *TrayProcess) SendBarWindow(barWindow xproto.Window) error {
	conn, err := t.deps.dialSocket(t.socketPath)
	if err != nil {
		return fmt.Errorf("failed to dial socket: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Debug("tray: close socket connection", "error", err)
		}
	}()

	if err := conn.SetDeadline(t.deps.now().Add(SocketTimeout)); err != nil {
		log.Debug("tray: set deadline error", "error", err)
	}

	data := make([]byte, 4)
	data[0] = byte(barWindow >> 24)
	data[1] = byte(barWindow >> 16)
	data[2] = byte(barWindow >> 8)
	data[3] = byte(barWindow)

	_, err = conn.Write(data)
	if err != nil {
		return fmt.Errorf("failed to send bar window: %w", err)
	}

	return nil
}

// safeUint16 converts an int to uint16, logging and clamping on overflow.
func safeUint16(v int) uint16 {
	if v < 0 || v > math.MaxUint16 {
		log.Warn("tray: value overflow for uint16", "value", v)
		return 0
	}
	return uint16(v)
}

// safeUint32 converts an int to uint32, logging and clamping on overflow.
func safeUint32(v int) uint32 {
	if v < 0 {
		log.Warn("tray: value overflow for uint32", "value", v)
		return 0
	}
	return uint32(v) // #nosec G115 -- safe: bounds check above
}

// safeInt16 converts an int to int16, returning an error on overflow.
func safeInt16(v int) (int16, error) {
	if v < math.MinInt16 || v > math.MaxInt16 {
		return 0, fmt.Errorf("value %d overflows int16", v)
	}
	return int16(v), nil
}

// safeInt16FromUint16 converts a uint16 to int16, returning an error on overflow.
func safeInt16FromUint16(v uint16) (int16, error) {
	if v > math.MaxInt16 {
		return 0, fmt.Errorf("value %d overflows int16", v)
	}
	return int16(v), nil
}

// safeUint32FromInt16 converts an int16 to uint32 (always safe since int16 max fits in uint32).
func safeUint32FromInt16(v int16) uint32 {
	if v < 0 {
		log.Warn("tray: negative value for uint32", "value", v)
		return 0
	}
	return uint32(v)
}
