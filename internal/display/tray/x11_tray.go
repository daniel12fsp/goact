package tray

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	"my_bar/internal/log"
)

const (
	DockSocketPath = "/tmp/my_bar_tray_dock.sock"
	SocketTimeout  = 5 * time.Second
)

var (
	ErrNoX11Connection = errors.New("no X11 display available")
	ErrSelectionFailed = errors.New("failed to acquire system tray selection")
	ErrAlreadyOwned    = errors.New("system tray selection already owned")
)

type TrayHost struct {
	conn      *xgb.Conn
	screen    *xproto.ScreenInfo
	barWindow xproto.Window
	atoms     map[string]xproto.Atom

	icons     IconList
	iconSize  int
	barHeight int
	owning    bool
	xOffset   int

	mu       sync.RWMutex
	stopChan chan struct{}

	sockLn   net.Listener
	sockConn net.Conn
}

type TrayConfig struct {
	Conn      *xgb.Conn
	Screen    int
	BarWindow xproto.Window
	IconSize  int
	BarHeight int
}

func NewTrayHost(cfg TrayConfig) (*TrayHost, error) {
	if cfg.Conn == nil {
		return nil, ErrNoX11Connection
	}
	if cfg.BarWindow == 0 {
		return nil, errors.New("bar window required")
	}

	setup := xproto.Setup(cfg.Conn)
	if len(setup.Roots) == 0 {
		return nil, ErrNoX11Connection
	}

	screenNum := cfg.Screen
	if screenNum >= len(setup.Roots) {
		screenNum = 0
	}
	screen := &setup.Roots[screenNum]

	host := &TrayHost{
		conn:      cfg.Conn,
		screen:    screen,
		barWindow: cfg.BarWindow,
		icons:     make(IconList, 0),
		iconSize:  DefaultIconSize,
		barHeight: cfg.BarHeight,
		atoms:     make(map[string]xproto.Atom),
		stopChan:  make(chan struct{}),
	}

	if cfg.IconSize > 0 {
		host.iconSize = cfg.IconSize
	}

	if host.barHeight <= 0 {
		host.barHeight = host.iconSize * 2
	}

	if err := host.initAtoms(); err != nil {
		return nil, fmt.Errorf("failed to init atoms: %w", err)
	}

	if err := host.startSocketListener(); err != nil {
		log.Debug("traybar: socket listener failed (continuing anyway)", "error", err)
	}

	return host, nil
}

func (h *TrayHost) startSocketListener() error {
	ln, err := net.ListenUnix("unix", &net.UnixAddr{
		Name: DockSocketPath,
		Net:  "unix",
	})
	if err != nil {
		return fmt.Errorf("failed to create socket: %w", err)
	}

	ln.SetDeadline(time.Now().Add(SocketTimeout))
	h.sockLn = ln

	go func() {
		for h.sockLn != nil {
			conn, err := h.sockLn.Accept()
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Temporary() {
					continue
				}
				return
			}
			h.handleSocketConn(conn)
		}
	}()

	log.Debug("traybar: socket listener started", "path", DockSocketPath)
	return nil
}

func (h *TrayHost) handleSocketConn(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		log.Debug("traybar: socket read error", "error", err)
		return
	}

	if n < 4 {
		log.Debug("traybar: socket data too short", "len", n)
		return
	}

	windowID := binary.BigEndian.Uint32(buf[:4])
	window := xproto.Window(windowID)

	log.Debug("traybar: socket dock request", "window", window)
	h.dockIcon(window)
}

func (h *TrayHost) initAtoms() error {
	atomNames := []string{
		AtomManager,
		AtomXEmbed,
		AtomXEmbedInfo,
		AtomNetSystemTrayOpcode,
		AtomNetSystemTrayMessageData,
	}

	for _, name := range atomNames {
		atom, err := h.internAtom(name)
		if err != nil {
			return err
		}
		h.atoms[name] = atom
	}

	return nil
}

func (h *TrayHost) internAtom(name string) (xproto.Atom, error) {
	reply, err := xproto.InternAtom(h.conn, false, uint16(len(name)), name).Reply()
	if err != nil {
		return 0, fmt.Errorf("failed to intern atom %s: %w", name, err)
	}
	return reply.Atom, nil
}

func (h *TrayHost) getSystemTrayAtom(screenNum int) (xproto.Atom, error) {
	name := fmt.Sprintf(SystemTraySelectionFormat, screenNum)
	return h.internAtom(name)
}

func (h *TrayHost) AcquireSelection() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	trayAtom, err := h.getSystemTrayAtom(0)
	if err != nil {
		return err
	}

	managerAtom := h.atoms[AtomManager]
	if managerAtom == 0 {
		return ErrSelectionFailed
	}

	log.Debug("traybar: AcquireSelection", "trayAtom", trayAtom, "managerAtom", managerAtom, "barWindow", h.barWindow)

	currentOwner, err := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
	if err != nil {
		return fmt.Errorf("failed to get selection owner: %w", err)
	}

	log.Debug("traybar: current selection owner", "owner", currentOwner.Owner)

	if currentOwner.Owner != 0 && currentOwner.Owner != h.barWindow {
		log.Debug("traybar: selection already owned", "owner", currentOwner.Owner, "barWindow", h.barWindow)
		return ErrAlreadyOwned
	}

	err = xproto.SetSelectionOwnerChecked(
		h.conn,
		h.barWindow,
		trayAtom,
		xproto.TimeCurrentTime,
	).Check()
	if err != nil {
		log.Debug("traybar: SetSelectionOwner failed", "error", err)
		return ErrSelectionFailed
	}

	log.Debug("traybar: SetSelectionOwner succeeded", "barWindow", h.barWindow)

	h.sendManagerMessage(managerAtom, trayAtom)

	err = xproto.ChangeWindowAttributesChecked(h.conn, h.barWindow,
		xproto.CwEventMask,
		[]uint32{
			xproto.EventMaskStructureNotify,
			xproto.EventMaskSubstructureNotify,
			xproto.EventMaskExposure,
		},
	).Check()
	if err != nil {
		log.Debug("traybar: ChangeWindowAttributes failed", "error", err)
	}
	log.Debug("traybar: set event mask on bar window", "barWindow", h.barWindow)

	h.owning = true
	h.conn.Sync()

	log.Debug("traybar: AcquireSelection complete", "owning", h.owning)

	return nil
}

func (h *TrayHost) sendManagerMessage(managerAtom, trayAtom xproto.Atom) {
	data := []uint32{
		uint32(xproto.TimeCurrentTime),
		uint32(trayAtom),
		uint32(h.barWindow),
		0, 0,
	}

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: h.screen.Root,
		Type:   managerAtom,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New(data)

	xproto.SendEvent(
		h.conn,
		false,
		h.screen.Root,
		xproto.EventMaskStructureNotify,
		string(ev.Bytes()),
	)
}

func (h *TrayHost) ProcessEvents(ctx context.Context) error {
	log.Debug("traybar: ProcessEvents loop starting", "conn", h.conn)

	opcodeAtom := h.atoms[AtomNetSystemTrayOpcode]
	log.Debug("traybar: listening for opcode atom", "opcodeAtom", opcodeAtom)

	h.conn.Sync()

	for {
		select {
		case <-ctx.Done():
			log.Debug("traybar: ProcessEvents loop exiting via context")
			return ctx.Err()
		case <-h.stopChan:
			log.Debug("traybar: ProcessEvents loop exiting via stopChan")
			return nil
		default:
			log.Debug("traybar: wait for event (blocking)")
			ev, err := h.conn.WaitForEvent()
			if err != nil {
				log.Debug("traybar: WaitForEvent error", "error", err)
				return fmt.Errorf("event error: %w", err)
			}
			if ev == nil {
				log.Debug("traybar: WaitForEvent nil")
				continue
			}

			log.Debug("traybar: received X11 event", "type", fmt.Sprintf("%T", ev), "window", fmt.Sprintf("%v", ev))

			switch e := ev.(type) {
			case xproto.ClientMessageEvent:
				log.Debug("traybar: ClientMessageEvent", "window", e.Window, "type", e.Type, "format", e.Format)
				h.handleClientMessage(e)
			case xproto.DestroyNotifyEvent:
				log.Debug("traybar: DestroyNotifyEvent", "window", e.Window)
				h.undockIcon(e.Window)
			default:
				log.Debug("traybar: unhandled event type", "type", fmt.Sprintf("%T", ev))
			}
		}
	}
}

func (h *TrayHost) handleClientMessage(ev xproto.ClientMessageEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	opcodeAtom := h.atoms[AtomNetSystemTrayOpcode]

	log.Debug("traybar: handleClientMessage",
		"ev.Type", ev.Type,
		"opcodeAtom", opcodeAtom,
		"barWindow", h.barWindow)

	if ev.Type != opcodeAtom {
		log.Debug("traybar: type mismatch, skipping", "ev.Type", ev.Type, "expected", opcodeAtom)
		return
	}

	data := ev.Data.Data32
	if len(data) < 5 {
		log.Debug("traybar: data too short", "len", len(data))
		return
	}

	opcode := data[1]
	log.Debug("traybar: opcode", "opcode", opcode)

	switch opcode {
	case OpcodeRequestDock:
		window := xproto.Window(data[2])
		log.Debug("traybar: received dock request", "window", window)
		h.dockIcon(window)
	}
}

func (h *TrayHost) dockIcon(window xproto.Window) {
	log.Debug("traybar: dockIcon called", "window", window, "currentIcons", len(h.icons))

	for _, icon := range h.icons {
		if icon.Window == window {
			log.Debug("traybar: icon already docked", "window", window)
			return
		}
	}

	icon := NewTrayIcon(window)
	h.icons = append(h.icons, icon)

	x, y := h.calculateIconPosition(len(h.icons) - 1)

	if err := xproto.ReparentWindowChecked(h.conn, window, h.barWindow, int16(x), int16(y)).Check(); err != nil {
		log.Debug("traybar: ReparentWindow failed", "window", window, "x", x, "y", y, "error", err)
		return
	}
	log.Debug("traybar: ReparentWindow succeeded", "window", window, "x", x, "y", y)

	xproto.ChangeWindowAttributes(h.conn, window,
		xproto.CwOverrideRedirect,
		[]uint32{1})

	if err := xproto.ConfigureWindowChecked(h.conn, window,
		xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{uint32(h.iconSize), uint32(h.iconSize)}).Check(); err != nil {
		log.Debug("traybar: ConfigureWindow failed", "window", window, "error", err)
		return
	}
	log.Debug("traybar: ConfigureWindow succeeded", "window", window, "size", h.iconSize)

	xproto.MapWindow(h.conn, window)
	log.Debug("traybar: MapWindow called", "window", window)

	h.sendXEmbedMessage(window, XEmbedEmbeddedNotify, 0, uint32(h.barWindow), uint32(h.iconSize))

	icon.SetEmbedded()
	log.Debug("traybar: icon marked as embedded", "window", window, "state", icon.State)
}

func (h *TrayHost) SetXOffset(offset int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.xOffset = offset
	h.repositionIconsLocked()
}

func (h *TrayHost) calculateIconPosition(index int) (int16, int16) {
	x := int16(h.xOffset + index*(int(h.iconSize)+DefaultSpacing))
	y := int16((h.barHeight - h.iconSize) / 2)

	return x, y
}

func (h *TrayHost) undockIcon(window xproto.Window) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for i, icon := range h.icons {
		if icon.Window == window {
			h.icons = append(h.icons[:i], h.icons[i+1:]...)
			break
		}
	}

	h.repositionIconsLocked()
}

func (h *TrayHost) repositionIconsLocked() {
	for i, icon := range h.icons {
		x := int16(h.xOffset + i*(int(h.iconSize)+DefaultSpacing))
		y := int16((h.barHeight - h.iconSize) / 2)

		xproto.ConfigureWindow(h.conn, icon.Window,
			xproto.ConfigWindowX|xproto.ConfigWindowY,
			[]uint32{uint32(x), uint32(y)})
	}
}

func (h *TrayHost) sendXEmbedMessage(window xproto.Window, opcode, detail, data1, data2 uint32) {
	xembedAtom := h.atoms[AtomXEmbed]
	if xembedAtom == 0 {
		return
	}

	data := []uint32{
		uint32(xproto.TimeCurrentTime),
		opcode,
		detail,
		data1,
		data2,
	}

	ev := xproto.ClientMessageEvent{
		Format: 32,
		Window: window,
		Type:   xembedAtom,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New(data)

	xproto.SendEvent(h.conn, false, window, xproto.EventMaskNoEvent, string(ev.Bytes()))
}

func (h *TrayHost) GetIcons() IconList {
	h.mu.RLock()
	defer h.mu.RUnlock()

	result := make(IconList, 0, len(h.icons))
	for _, icon := range h.icons {
		if icon.IsVisible() {
			result = append(result, icon)
		}
	}
	return result
}

func (h *TrayHost) GetIconCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.icons)
}

func (h *TrayHost) IsOwning() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.owning
}

func (h *TrayHost) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.stopChan == nil {
		return nil
	}

	close(h.stopChan)
	h.stopChan = nil

	if h.sockLn != nil {
		h.sockLn.Close()
		h.sockLn = nil
	}

	h.icons = nil
	h.owning = false

	return nil
}

func (h *TrayHost) Run(ctx context.Context) error {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-h.stopChan:
				return
			case <-time.After(1 * time.Second):
				iconCount := h.GetIconCount()
				if iconCount > 0 {
					log.Debug("traybar: icons docked", "count", iconCount)
				}
			}
		}
	}()

	return h.ProcessEvents(ctx)
}

type Host interface {
	GetIcons() IconList
	GetIconCount() int
	IsOwning() bool
	ProcessEvents(ctx context.Context) error
	Close() error
	SetXOffset(offset int)
}
