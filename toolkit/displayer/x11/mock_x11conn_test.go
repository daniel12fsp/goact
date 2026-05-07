package x11

import (
	"errors"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// mockX11Conn is a fully controllable mock of the x11conn interface for testing.
type mockX11Conn struct {
	// Call tracking
	waitForEventCalls int
	syncCalls         int
	closeCalls        int
	newWindowIDCalls  int

	// Configurable responses
	waitForEventFn    func() (xgb.Event, error)
	setupInfo         *xproto.SetupInfo
	newWindowIDErr    error
	newWindowIDResult xproto.Window
	newGcontextIDErr  error
	newFontIDErr      error
	newFontIDResult   xproto.Font
	newCursorIDErr    error
	newCursorIDResult xproto.Cursor

	createWindowErr           error
	destroyWindowErr          error
	mapWindowErr              error
	unmapWindowErr            error
	configureWindowErr        error
	createGCErr               error
	putImageErr               error
	changePropertyErr         error
	internAtomErr             error
	internAtomResult          xproto.Atom
	setInputFocusErr          error
	getInputFocusReply        *xproto.GetInputFocusReply
	getInputFocusReplyErr     error
	getKbMappingReply         *xproto.GetKeyboardMappingReply
	getKbMappingReplyErr      error
	openFontErr               error
	createGlyphCursorErr      error
	changeWinAttrErr          error
	getSelectionOwnerReply    *xproto.GetSelectionOwnerReply
	getSelectionOwnerReplyErr error
	setSelectionOwnerErr      error
	getWinAttrReply           *xproto.GetWindowAttributesReply
	getWinAttrReplyErr        error
	reparentWindowErr         error
	changeSaveSetErr          error

	// Records
	configureWindowCalls  [][]uint32
	mapWindowCalls        []xproto.Window
	unmapWindowCalls      []xproto.Window
	destroyWindowCalls    []xproto.Window
	putImageCalls         int
	sendEventCalls        [][]interface{}
	changePropertyCalls   int
	freeCursorCalls       []xproto.Cursor
	createGlyphCursorArgs [][]interface{}
	changeWinAttrArgs     [][]uint32
}

func newMockX11Conn() *mockX11Conn {
	return &mockX11Conn{
		setupInfo: &xproto.SetupInfo{
			Roots:                make([]xproto.ScreenInfo, 1),
			MaximumRequestLength: 65535,
		},
	}
}

// Connection
func (m *mockX11Conn) WaitForEvent() (xgb.Event, error) {
	m.waitForEventCalls++
	if m.waitForEventFn != nil {
		return m.waitForEventFn()
	}
	return nil, errors.New("mock: no event")
}
func (m *mockX11Conn) Sync()  { m.syncCalls++ }
func (m *mockX11Conn) Close() { m.closeCalls++ }

// Setup
func (m *mockX11Conn) SetupInfo() *xproto.SetupInfo { return m.setupInfo }

// Resource IDs
func (m *mockX11Conn) NewWindowID() (xproto.Window, error) {
	m.newWindowIDCalls++
	if m.newWindowIDErr != nil {
		return 0, m.newWindowIDErr
	}
	return m.newWindowIDResult, nil
}
func (m *mockX11Conn) NewGcontextID() (xproto.Gcontext, error) {
	if m.newGcontextIDErr != nil {
		return 0, m.newGcontextIDErr
	}
	return 1, nil
}
func (m *mockX11Conn) NewFontID() (xproto.Font, error) {
	if m.newFontIDErr != nil {
		return 0, m.newFontIDErr
	}
	return m.newFontIDResult, nil
}
func (m *mockX11Conn) NewCursorID() (xproto.Cursor, error) {
	if m.newCursorIDErr != nil {
		return 0, m.newCursorIDErr
	}
	return m.newCursorIDResult, nil
}

// Windows (checked)
func (m *mockX11Conn) CreateWindowChecked(depth byte, wid, parent xproto.Window, x, y int16, w, h uint16, bw uint16, class uint16, visual xproto.Visualid, mask uint32, list []uint32) error {
	return m.createWindowErr
}
func (m *mockX11Conn) DestroyWindowChecked(window xproto.Window) error {
	return m.destroyWindowErr
}
func (m *mockX11Conn) MapWindowChecked(window xproto.Window) error {
	return m.mapWindowErr
}
func (m *mockX11Conn) UnmapWindowChecked(window xproto.Window) error {
	return m.unmapWindowErr
}
func (m *mockX11Conn) ConfigureWindowChecked(window xproto.Window, mask uint16, list []uint32) error {
	return m.configureWindowErr
}

// Windows (unchecked)
func (m *mockX11Conn) ConfigureWindow(window xproto.Window, mask uint16, list []uint32) {
	m.configureWindowCalls = append(m.configureWindowCalls, list)
}
func (m *mockX11Conn) MapWindow(window xproto.Window) {
	m.mapWindowCalls = append(m.mapWindowCalls, window)
}
func (m *mockX11Conn) UnmapWindow(window xproto.Window) {
	m.unmapWindowCalls = append(m.unmapWindowCalls, window)
}
func (m *mockX11Conn) DestroyWindow(window xproto.Window) {
	m.destroyWindowCalls = append(m.destroyWindowCalls, window)
}

// Graphics
func (m *mockX11Conn) CreateGCChecked(gc xproto.Gcontext, drawable xproto.Drawable, mask uint32, list []uint32) error {
	return m.createGCErr
}
func (m *mockX11Conn) FreeGC(gc xproto.Gcontext) {}
func (m *mockX11Conn) PutImageChecked(format byte, drawable xproto.Drawable, gc xproto.Gcontext, w, h uint16, dstX, dstY int16, leftPad byte, depth byte, data []byte) error {
	m.putImageCalls++
	return m.putImageErr
}

// Properties
func (m *mockX11Conn) ChangePropertyChecked(mode byte, window xproto.Window, property, typ xproto.Atom, format byte, dataLen uint32, data []byte) error {
	m.changePropertyCalls++
	return m.changePropertyErr
}
func (m *mockX11Conn) InternAtom(onlyIfExists bool, name string) (xproto.Atom, error) {
	if m.internAtomErr != nil {
		return 0, m.internAtomErr
	}
	return m.internAtomResult, nil
}

// Input/Focus
func (m *mockX11Conn) SetInputFocusChecked(revertTo byte, focus xproto.Window, time xproto.Timestamp) error {
	return m.setInputFocusErr
}
func (m *mockX11Conn) GetInputFocusReply() (*xproto.GetInputFocusReply, error) {
	return m.getInputFocusReply, m.getInputFocusReplyErr
}
func (m *mockX11Conn) GetKeyboardMappingReply(firstKeycode xproto.Keycode, count byte) (*xproto.GetKeyboardMappingReply, error) {
	return m.getKbMappingReply, m.getKbMappingReplyErr
}

// Cursors
func (m *mockX11Conn) OpenFontChecked(font xproto.Font, name string) error { return m.openFontErr }
func (m *mockX11Conn) CloseFont(font xproto.Font)                          {}
func (m *mockX11Conn) CreateGlyphCursorChecked(cid xproto.Cursor, srcFont, maskFont xproto.Font, srcChar, maskChar uint16, fr, fg, fb, br, bg, bb uint16) error {
	m.createGlyphCursorArgs = append(m.createGlyphCursorArgs, []interface{}{cid, srcFont, maskFont, srcChar, maskChar})
	return m.createGlyphCursorErr
}
func (m *mockX11Conn) FreeCursor(cursor xproto.Cursor) {
	m.freeCursorCalls = append(m.freeCursorCalls, cursor)
}
func (m *mockX11Conn) ChangeWindowAttributesChecked(window xproto.Window, mask uint32, list []uint32) error {
	m.changeWinAttrArgs = append(m.changeWinAttrArgs, list)
	return m.changeWinAttrErr
}

// Tray
func (m *mockX11Conn) SendEvent(propagate bool, dest xproto.Window, eventMask uint32, event string) {
	m.sendEventCalls = append(m.sendEventCalls, []interface{}{propagate, dest, eventMask})
}
func (m *mockX11Conn) GetSelectionOwnerReply(sel xproto.Atom) (*xproto.GetSelectionOwnerReply, error) {
	return m.getSelectionOwnerReply, m.getSelectionOwnerReplyErr
}
func (m *mockX11Conn) SetSelectionOwnerChecked(owner xproto.Window, sel xproto.Atom, time xproto.Timestamp) error {
	return m.setSelectionOwnerErr
}
func (m *mockX11Conn) GetWindowAttributesReply(window xproto.Window) (*xproto.GetWindowAttributesReply, error) {
	return m.getWinAttrReply, m.getWinAttrReplyErr
}
func (m *mockX11Conn) ReparentWindowChecked(window, parent xproto.Window, x, y int16) error {
	return m.reparentWindowErr
}
func (m *mockX11Conn) ChangeSaveSetChecked(mode byte, window xproto.Window) error {
	return m.changeSaveSetErr
}

// Helper to create a minimal screen for tests
func testScreen() *xproto.ScreenInfo {
	return &xproto.ScreenInfo{
		Root:           1,
		RootDepth:      24,
		RootVisual:     0x21,
		WidthInPixels:  1920,
		HeightInPixels: 1080,
		BlackPixel:     0,
	}
}
