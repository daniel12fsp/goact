package tray

import (
	"errors"
	"fmt"
	"sync"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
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

	return host, nil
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

	currentOwner, err := xproto.GetSelectionOwner(h.conn, trayAtom).Reply()
	if err != nil {
		return fmt.Errorf("failed to get selection owner: %w", err)
	}

	if currentOwner.Owner != 0 && currentOwner.Owner != h.barWindow {
		return ErrAlreadyOwned
	}

	err = xproto.SetSelectionOwnerChecked(
		h.conn,
		h.barWindow,
		trayAtom,
		xproto.TimeCurrentTime,
	).Check()
	if err != nil {
		return ErrSelectionFailed
	}

	h.sendManagerMessage(managerAtom, trayAtom)

	h.owning = true
	h.conn.Sync()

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

func (h *TrayHost) ProcessEvents() error {
	for {
		select {
		case <-h.stopChan:
			return nil
		default:
			ev, err := h.conn.WaitForEvent()
			if err != nil {
				return fmt.Errorf("event error: %w", err)
			}
			if ev == nil {
				continue
			}

			switch e := ev.(type) {
			case xproto.ClientMessageEvent:
				h.handleClientMessage(e)
			case xproto.DestroyNotifyEvent:
				h.undockIcon(e.Window)
			}
		}
	}
}

func (h *TrayHost) handleClientMessage(ev xproto.ClientMessageEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	opcodeAtom := h.atoms[AtomNetSystemTrayOpcode]
	if ev.Type != opcodeAtom {
		return
	}

	data := ev.Data.Data32
	if len(data) < 5 {
		return
	}

	opcode := data[1]

	switch opcode {
	case OpcodeRequestDock:
		window := xproto.Window(data[2])
		h.dockIcon(window)
	}
}

func (h *TrayHost) dockIcon(window xproto.Window) {
	for _, icon := range h.icons {
		if icon.Window == window {
			return
		}
	}

	icon := NewTrayIcon(window)
	h.icons = append(h.icons, icon)

	x, y := h.calculateIconPosition(len(h.icons) - 1)

	if err := xproto.ReparentWindowChecked(h.conn, window, h.barWindow, int16(x), int16(y)).Check(); err != nil {
		return
	}

	xproto.ChangeWindowAttributes(h.conn, window,
		xproto.CwOverrideRedirect,
		[]uint32{1})

	if err := xproto.ConfigureWindowChecked(h.conn, window,
		xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
		[]uint32{uint32(h.iconSize), uint32(h.iconSize)}).Check(); err != nil {
		return
	}

	xproto.MapWindow(h.conn, window)

	h.sendXEmbedMessage(window, XEmbedEmbeddedNotify, 0, uint32(h.barWindow), uint32(h.iconSize))

	icon.SetEmbedded()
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

	close(h.stopChan)

	h.icons = nil
	h.owning = false

	return nil
}

type Host interface {
	GetIcons() IconList
	GetIconCount() int
	IsOwning() bool
	ProcessEvents() error
	Close() error
	SetXOffset(offset int)
}
