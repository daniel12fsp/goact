package traybar

import (
	"context"
	"errors"
	"fmt"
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

const (
	SocketPath        = "/tmp/ui_toolkit_tray.sock"
	SocketTimeout     = 10 * time.Second
	PositionRetryMax  = 5
	PositionRetryWait = 500 * time.Millisecond
	SocketRetryMax    = 3
	SocketRetryDelay  = 100 * time.Millisecond
)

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

type TrayConfig struct {
	Width      int
	Height     int
	Position   string
	Background uint32
	IconSize   int
}

type TrayProcess struct {
	mu         sync.RWMutex
	running    bool
	conn       *xgb.Conn
	window     xproto.Window
	screen     *xproto.ScreenInfo
	trayHost   trayHostAccessor
	config     TrayConfig
	stopChan   chan struct{}
	socketPath string
	ctx        context.Context
	cancel     context.CancelFunc
	deps       trayProcessDeps
}

func NewTrayProcess(config TrayConfig) *TrayProcess {
	return NewTrayProcessWithDeps(config, defaultTrayProcessDeps())
}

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
		socketPath: SocketPath,
		deps:       deps,
	}
}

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

func (t *TrayProcess) Start() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.running {
		return ErrAlreadyRunning
	}

	RemoveStaleSocket(t.socketPath)

	conn, err := t.deps.newX11Conn("")
	if err != nil {
		return fmt.Errorf("failed to connect to X11: %w", err)
	}
	t.conn = conn

	setup := t.deps.x11Ops.Setup(conn)
	if len(setup.Roots) == 0 {
		t.deps.x11Ops.CloseConn(conn)
		return errors.New("no X11 screens available")
	}
	t.screen = &setup.Roots[0]

	bgColor := t.config.Background
	if bgColor == 0 {
		bgColor = t.screen.BlackPixel
	}

	windowID, err := t.deps.x11Ops.NewWindowID(conn)
	if err != nil {
		t.deps.x11Ops.CloseConn(conn)
		return fmt.Errorf("failed to create window ID: %w", err)
	}

	err = t.deps.x11Ops.CreateWindowChecked(conn, t.screen.RootDepth, windowID, t.screen.Root,
		0, 0, uint16(t.config.Width), uint16(t.config.Height), 0,
		xproto.WindowClassInputOutput, t.screen.RootVisual,
		xproto.CwBackPixel,
		[]uint32{bgColor})
	if err != nil {
		t.deps.x11Ops.CloseConn(conn)
		return fmt.Errorf("failed to create window: %w", err)
	}

	windowname := fmt.Sprintf("ui_toolkit_tray_%d", windowID)
	_ = t.deps.x11Ops.ChangePropertyChecked(conn, xproto.PropModeReplace, windowID,
		xproto.AtomWmName, xproto.AtomString, 8, uint32(len(windowname)), []byte(windowname))

	class := append([]byte("ui_toolkit"), 0)
	class = append(class, []byte("tray")...)
	_ = t.deps.x11Ops.ChangePropertyChecked(conn, xproto.PropModeReplace, windowID,
		xproto.AtomWmClass, xproto.AtomString, 8, uint32(len(class)), class)

	log.Debug("tray: created window", "window", windowID, "width", t.config.Width, "height", t.config.Height)

	t.window = windowID

	trayCfg := displayer.TrayConfig{
		Conn:      conn,
		Screen:    0,
		BarWindow: windowID,
		IconSize:  t.config.IconSize,
		BarHeight: t.config.Height,
	}

	th, err := t.deps.newTrayHost(trayCfg)
	if err != nil {
		t.deps.x11Ops.DestroyWindow(conn, windowID)
		t.deps.x11Ops.CloseConn(conn)
		return fmt.Errorf("failed to create tray host: %w", err)
	}
	t.trayHost = th

	if err := th.AcquireSelection(); err != nil {
		log.Warn("tray: failed to acquire selection", "error", err)
	}

	t.deps.x11Ops.MapWindow(conn, windowID)

	t.ctx, t.cancel = context.WithCancel(context.Background())
	t.running = true

	go t.runEventLoop(t.ctx)

	log.Info("tray: process started", "window", windowID)
	return nil
}

func (t *TrayProcess) runEventLoop(ctx context.Context) {
	if t.trayHost != nil {
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Error("tray: panic in ProcessEvents", "panic", r)
				}
			}()
			_ = t.trayHost.ProcessEvents(ctx)
			log.Debug("tray: ProcessEvents returned")
		}()
	}

	<-t.stopChan
	log.Debug("tray: event loop exiting")
	if t.trayHost != nil {
		_ = t.trayHost.Close()
	}
}

func (t *TrayProcess) Stop() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.running {
		return nil
	}

	if t.cancel != nil {
		t.cancel()
	}

	if t.trayHost != nil {
		_ = t.trayHost.Close()
	}

	close(t.stopChan)

	if t.window != 0 {
		t.deps.x11Ops.DestroyWindow(t.conn, t.window)
	}

	if t.conn != nil {
		t.deps.x11Ops.CloseConn(t.conn)
	}

	_ = t.deps.removeAll(t.socketPath)

	t.running = false

	log.Info("tray: process stopped")
	return nil
}

func (t *TrayProcess) GetWindow() xproto.Window {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.window
}

func (t *TrayProcess) IsRunning() bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.running
}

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

		var x, y int16
		switch position {
		case "left":
			x = geo.X - int16(t.config.Width)
			y = geo.Y
		case "right":
			x = geo.X + int16(geo.Width)
			y = geo.Y
		default:
			x = geo.X + int16(geo.Width)
			y = geo.Y
		}

		t.deps.x11Ops.ConfigureWindow(t.conn, t.window,
			xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{uint32(x), uint32(y)})

		log.Debug("tray: positioned", "position", position, "x", x, "y", y)
		return nil
	}

	return errors.New("failed to position tray window after max retries")
}

func (t *TrayProcess) SocketPath() string {
	return t.socketPath
}

func (t *TrayProcess) SendBarWindow(barWindow xproto.Window) error {
	conn, err := t.deps.dialSocket(t.socketPath)
	if err != nil {
		return fmt.Errorf("failed to dial socket: %w", err)
	}
	defer func() { _ = conn.Close() }()

	_ = conn.SetDeadline(t.deps.now().Add(SocketTimeout))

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
