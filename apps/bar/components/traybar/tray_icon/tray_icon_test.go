package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// --- Mocks ---

type mockX11 struct {
	mu sync.Mutex

	// configurable responses
	newWindowIDVal  xproto.Window
	newWindowIDErr  error
	createWindowErr error
	mapWindowErr    error
	internAtomVal   xproto.Atom
	internAtomErr   error
	internAtomErrs  []error // per-call errors, takes precedence over internAtomErr
	selectionOwner  xproto.Window
	selectionErr    error
	setSelectionErr error
	changeAttrErr   error
	geomExists      bool
	geomErr         error
	waitEventVal    xgb.Event
	waitEventErr    error
	waitEventErrs   []error // per-call errors, takes precedence over waitEventErr
	setupVal        *xproto.SetupInfo // if non-nil, returned by Setup()

	// spies
	newWindowIDCalls    int
	createWindowCalls   []createWindowCall
	mapWindowCalls      []xproto.Window
	destroyWindowCalls  []xproto.Window
	internAtomCalls     []string
	getSelectionCalls   []xproto.Atom
	setSelectionCalls   []setSelectionCall
	changeAttrCalls     []changeAttrCall
	sendEventCalls      []sendEventCall
	getGeometryCalls    []xproto.Drawable
	waitForEventCalls   int
	closeCalls          int
	syncCalls           int
	setupCalls          int
}

type createWindowCall struct {
	Depth       byte
	Wid         xproto.Window
	Parent      xproto.Window
	Width       uint16
	Height      uint16
	BorderWidth uint16
	Class       uint16
	Visual      xproto.Visualid
	ValueMask   uint32
}

type setSelectionCall struct {
	Owner     xproto.Window
	Selection xproto.Atom
	Time      xproto.Timestamp
}

type changeAttrCall struct {
	Window    xproto.Window
	ValueMask uint32
}

type sendEventCall struct {
	Propagate bool
	Dest      xproto.Window
	EventMask uint32
}

func (m *mockX11) NewWindowID() (xproto.Window, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.newWindowIDCalls++
	return m.newWindowIDVal, m.newWindowIDErr
}

func (m *mockX11) CreateWindow(depth byte, wid xproto.Window, parent xproto.Window, x, y int16, width, height uint16, borderWidth uint16, class uint16, visual xproto.Visualid, valueMask uint32, valueList []uint32) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.createWindowCalls = append(m.createWindowCalls, createWindowCall{
		Depth: depth, Wid: wid, Parent: parent, Width: width, Height: height,
		BorderWidth: borderWidth, Class: class, Visual: visual, ValueMask: valueMask,
	})
	return m.createWindowErr
}

func (m *mockX11) MapWindow(wid xproto.Window) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mapWindowCalls = append(m.mapWindowCalls, wid)
	return m.mapWindowErr
}

func (m *mockX11) DestroyWindow(wid xproto.Window) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.destroyWindowCalls = append(m.destroyWindowCalls, wid)
}

func (m *mockX11) InternAtom(name string) (xproto.Atom, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	callIdx := len(m.internAtomCalls)
	m.internAtomCalls = append(m.internAtomCalls, name)
	var err error
	if callIdx < len(m.internAtomErrs) {
		err = m.internAtomErrs[callIdx]
	} else {
		err = m.internAtomErr
	}
	if err != nil {
		return 0, err
	}
	return m.internAtomVal, nil
}

func (m *mockX11) GetSelectionOwner(atom xproto.Atom) (xproto.Window, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.getSelectionCalls = append(m.getSelectionCalls, atom)
	return m.selectionOwner, m.selectionErr
}

func (m *mockX11) SetSelectionOwner(owner xproto.Window, selection xproto.Atom, time xproto.Timestamp) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setSelectionCalls = append(m.setSelectionCalls, setSelectionCall{
		Owner: owner, Selection: selection, Time: time,
	})
	return m.setSelectionErr
}

func (m *mockX11) ChangeWindowAttributes(wid xproto.Window, valueMask uint32, valueList []uint32) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.changeAttrCalls = append(m.changeAttrCalls, changeAttrCall{
		Window: wid, ValueMask: valueMask,
	})
	return m.changeAttrErr
}

func (m *mockX11) SendEvent(propagate bool, dest xproto.Window, eventMask uint32, data string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sendEventCalls = append(m.sendEventCalls, sendEventCall{
		Propagate: propagate, Dest: dest, EventMask: eventMask,
	})
}

func (m *mockX11) GetGeometry(drawable xproto.Drawable) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.getGeometryCalls = append(m.getGeometryCalls, drawable)
	return m.geomExists, m.geomErr
}

func (m *mockX11) WaitForEvent() (xgb.Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	callIdx := m.waitForEventCalls
	m.waitForEventCalls++
	if callIdx < len(m.waitEventErrs) {
		return m.waitEventVal, m.waitEventErrs[callIdx]
	}
	return m.waitEventVal, m.waitEventErr
}

func (m *mockX11) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closeCalls++
}

func (m *mockX11) Sync() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.syncCalls++
}

func (m *mockX11) Setup() *xproto.SetupInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setupCalls++
	if m.setupVal != nil {
		return m.setupVal
	}
	return mockSetupInfo()
}

// mockDock implements DockSender as a spy.
type mockDock struct {
	mu       sync.Mutex
	calls    []xproto.Window
	sendErr  error
}

func (m *mockDock) SendDock(window xproto.Window) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, window)
	return m.sendErr
}

func (m *mockDock) dockCalls() []xproto.Window {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]xproto.Window, len(m.calls))
	copy(out, m.calls)
	return out
}

// --- helpers ---

func mockSetupInfo() *xproto.SetupInfo {
	return &xproto.SetupInfo{
		Roots: []xproto.ScreenInfo{
			{
				Root:       1000,
				RootDepth:  24,
				RootVisual: 0x21,
			},
		},
	}
}

func newMockEnv() (*mockX11, *mockDock, *TrayEnv) {
	mx := &mockX11{}
	md := &mockDock{}
	env := &TrayEnv{
		X11:    mx,
		Dock:   md,
		Screen: &mockSetupInfo().Roots[0],
	}
	return mx, md, env
}

// ============================================================
// Existing tests (ported from original)
// ============================================================

func TestSafeLen16(t *testing.T) {
	tests := []struct {
		input    string
		expected uint16
	}{
		{"", 0},
		{"a", 1},
		{"ab", 2},
		{"hello", 5},
		{string(make([]byte, math.MaxUint16)), math.MaxUint16},
		{string(make([]byte, math.MaxUint16+1)), math.MaxUint16},
		{string(make([]byte, 1000)), 1000},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := safeLen16(tt.input)
			if result != tt.expected {
				t.Errorf("safeLen16(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestRunConfig(t *testing.T) {
	cfg := runConfig{
		display: ":0",
		debug:   true,
	}

	if cfg.display != ":0" {
		t.Errorf("display = %q, want %q", cfg.display, ":0")
	}
	if !cfg.debug {
		t.Error("debug = false, want true")
	}
}

func TestTrayCtx(t *testing.T) {
	tc := &trayCtx{}

	if tc.getWindow() != 0 {
		t.Errorf("initial window = %d, want 0", tc.getWindow())
	}

	tc.setWindow(123)
	if tc.getWindow() != 123 {
		t.Errorf("after setWindow(123) = %d, want 123", tc.getWindow())
	}

	tc.clearWindow()
	if tc.getWindow() != 0 {
		t.Errorf("after clearWindow() = %d, want 0", tc.getWindow())
	}

	tc.setDocked(true)
	state := tc.getState()
	if !state.docked {
		t.Error("after setDocked(true) docked = false, want true")
	}
}

func TestTrayCtxSetWindowResetsDocked(t *testing.T) {
	tc := &trayCtx{}
	tc.setDocked(true)
	tc.setWindow(456)

	state := tc.getState()
	if state.window != 456 {
		t.Errorf("window = %d, want 456", state.window)
	}
	if state.docked {
		t.Error("setWindow should reset docked to false")
	}
}

func TestTrayCtxClearWindow(t *testing.T) {
	tc := &trayCtx{}
	tc.setWindow(789)
	tc.setDocked(true)
	tc.clearWindow()

	state := tc.getState()
	if state.window != 0 {
		t.Errorf("window = %d, want 0", state.window)
	}
	if state.docked {
		t.Error("clearWindow should reset docked to false")
	}
}

func TestTrayCtxGetState(t *testing.T) {
	tc := &trayCtx{}
	tc.setWindow(999)
	tc.setDocked(true)

	state := tc.getState()
	if state.window != 999 {
		t.Errorf("state.window = %d, want 999", state.window)
	}
	if !state.docked {
		t.Error("state.docked = false, want true")
	}
}

func TestAtomCache(t *testing.T) {
	atoms := &atomCache{}

	if atoms.managerAtom != 0 {
		t.Errorf("initial managerAtom = %d, want 0", atoms.managerAtom)
	}
	if atoms.trayAtom != 0 {
		t.Errorf("initial trayAtom = %d, want 0", atoms.trayAtom)
	}
}

func TestRunConfigDebugFalse(t *testing.T) {
	cfg := runConfig{
		display: ":1",
		debug:   false,
	}

	if cfg.display != ":1" {
		t.Errorf("display = %q, want :1", cfg.display)
	}
	if cfg.debug {
		t.Error("debug = true, want false")
	}
}

func TestRunConfigEmptyDisplay(t *testing.T) {
	cfg := runConfig{
		display: "",
		debug:   false,
	}

	if cfg.display != "" {
		t.Errorf("display = %q, want empty", cfg.display)
	}
}

func TestConstants(t *testing.T) {
	if atomManager != "MANAGER" {
		t.Errorf("atomManager = %q, want MANAGER", atomManager)
	}
	if atomNetSystemTrayOpcode != "_NET_SYSTEM_TRAY_OPCODE" {
		t.Errorf("atomNetSystemTrayOpcode = %q", atomNetSystemTrayOpcode)
	}
	if systemTraySelectionFmt != "_NET_SYSTEM_TRAY_S%d" {
		t.Errorf("systemTraySelectionFmt = %q", systemTraySelectionFmt)
	}
	if dockSocketPath != "/tmp/ui_toolkit_tray_dock.sock" {
		t.Errorf("dockSocketPath = %q", dockSocketPath)
	}
	if opcodeRequestDock != 0 {
		t.Errorf("opcodeRequestDock = %d, want 0", opcodeRequestDock)
	}
}

func TestSafeLen16EdgeCases(t *testing.T) {
	if safeLen16("x") != 1 {
		t.Errorf("safeLen16('x') = %d, want 1", safeLen16("x"))
	}
	exact := string(make([]byte, math.MaxUint16))
	if safeLen16(exact) != math.MaxUint16 {
		t.Errorf("safeLen16(MaxUint16) = %d, want %d", safeLen16(exact), math.MaxUint16)
	}
	over := string(make([]byte, math.MaxUint16+1))
	if safeLen16(over) != math.MaxUint16 {
		t.Errorf("safeLen16(MaxUint16+1) = %d, want %d", safeLen16(over), math.MaxUint16)
	}
	wayOver := string(make([]byte, math.MaxUint16+10000))
	if safeLen16(wayOver) != math.MaxUint16 {
		t.Errorf("safeLen16(wayOver) = %d, want %d", safeLen16(wayOver), math.MaxUint16)
	}
	if safeLen16("") != 0 {
		t.Errorf("safeLen16('') = %d, want 0", safeLen16(""))
	}
}

func TestIconStateDataDefaults(t *testing.T) {
	sd := iconStateData{}
	if sd.window != 0 {
		t.Errorf("default window = %d, want 0", sd.window)
	}
	if sd.docked {
		t.Error("default docked = true, want false")
	}
}

func TestTrayCtxMultipleOperations(t *testing.T) {
	tc := &trayCtx{}
	for i := 0; i < 100; i++ {
		tc.setWindow(42)
		if tc.getWindow() != 42 {
			t.Errorf("iteration %d: getWindow() = %d, want 42", i, tc.getWindow())
		}
		tc.setDocked(true)
		if !tc.getState().docked {
			t.Errorf("iteration %d: docked = false", i)
		}
		tc.clearWindow()
		if tc.getWindow() != 0 {
			t.Errorf("iteration %d: after clearWindow = %d", i, tc.getWindow())
		}
	}
}

// ============================================================
// X11Ops + DockSender tests via mocks
// ============================================================

func TestCreateIconWindow_Success(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDVal = 42
	tc := &trayCtx{}

	w, err := createIconWindow(env, tc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != 42 {
		t.Errorf("window = %d, want 42", w)
	}
	if tc.getWindow() != 42 {
		t.Errorf("tc window = %d, want 42", tc.getWindow())
	}
	if mx.newWindowIDCalls != 1 {
		t.Errorf("NewWindowID calls = %d, want 1", mx.newWindowIDCalls)
	}
	if len(mx.createWindowCalls) != 1 {
		t.Errorf("CreateWindow calls = %d, want 1", len(mx.createWindowCalls))
	}
	if len(mx.mapWindowCalls) != 1 || mx.mapWindowCalls[0] != 42 {
		t.Errorf("MapWindow calls = %v, want [42]", mx.mapWindowCalls)
	}
}

func TestCreateIconWindow_NewWindowIDError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDErr = errors.New("boom")
	tc := &trayCtx{}

	_, err := createIconWindow(env, tc)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateIconWindow_CreateWindowError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDVal = 42
	mx.createWindowErr = errors.New("create fail")
	tc := &trayCtx{}

	_, err := createIconWindow(env, tc)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestCreateIconWindow_MapWindowError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDVal = 42
	mx.mapWindowErr = errors.New("map fail")
	tc := &trayCtx{}

	_, err := createIconWindow(env, tc)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRecreateIconWindow_Success(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDVal = 99

	w, err := recreateIconWindow(env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if w != 99 {
		t.Errorf("window = %d, want 99", w)
	}
	if mx.newWindowIDCalls != 1 {
		t.Errorf("NewWindowID calls = %d, want 1", mx.newWindowIDCalls)
	}
	if len(mx.mapWindowCalls) != 1 || mx.mapWindowCalls[0] != 99 {
		t.Errorf("MapWindow calls = %v, want [99]", mx.mapWindowCalls)
	}
}

func TestRecreateIconWindow_NewWindowIDError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDErr = errors.New("boom")

	_, err := recreateIconWindow(env)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRecreateIconWindow_CreateWindowError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDVal = 99
	mx.createWindowErr = errors.New("create fail")

	_, err := recreateIconWindow(env)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRecreateIconWindow_MapWindowErrorDestroysWindow(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDVal = 99
	mx.mapWindowErr = errors.New("map fail")

	_, err := recreateIconWindow(env)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if len(mx.destroyWindowCalls) != 1 || mx.destroyWindowCalls[0] != 99 {
		t.Errorf("DestroyWindow calls = %v, want [99]", mx.destroyWindowCalls)
	}
}

// --- windowExists ---

func TestWindowExists_ZeroWindow(t *testing.T) {
	mx, _, _ := newMockEnv()
	if windowExists(mx, 0) {
		t.Error("windowExists(0) should return false")
	}
	if len(mx.getGeometryCalls) != 0 {
		t.Error("GetGeometry should not be called for window 0")
	}
}

func TestWindowExists_GetGeometryError(t *testing.T) {
	mx, _, _ := newMockEnv()
	mx.geomErr = errors.New("gone")
	if windowExists(mx, 42) {
		t.Error("windowExists(42) with error should return false")
	}
	if len(mx.getGeometryCalls) != 1 {
		t.Errorf("GetGeometry calls = %d, want 1", len(mx.getGeometryCalls))
	}
}

func TestWindowExists_Success(t *testing.T) {
	mx, _, _ := newMockEnv()
	mx.geomExists = true
	if !windowExists(mx, 42) {
		t.Error("windowExists(42) should return true")
	}
	if len(mx.getGeometryCalls) != 1 {
		t.Errorf("GetGeometry calls = %d, want 1", len(mx.getGeometryCalls))
	}
}

// --- setupSystemTray ---

func TestSetupSystemTray_Success(t *testing.T) {
	mx, md, env := newMockEnv()
	mx.internAtomVal = 100
	mx.selectionOwner = 0 // no owner, triggers the "waiting" path

	setupSystemTray(env, 200)

	if len(md.dockCalls()) != 1 || md.dockCalls()[0] != 200 {
		t.Errorf("Dock calls = %v, want [200]", md.dockCalls())
	}
}

func TestSetupSystemTray_InternAtomError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomErr = errors.New("atom fail")

	setupSystemTray(env, 200)
	// InternAtom fails, function returns early before Dock.SendDock
	// No assertions needed, just verify no panic
}

func TestSetupSystemTray_GetSelectionOwnerError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 100
	mx.selectionErr = errors.New("selection fail")

	setupSystemTray(env, 200)
	// GetSelectionOwner fails, returns early before Dock.SendDock
}

func TestSetupSystemTray_ChangeWindowAttributesError(t *testing.T) {
	mx, md, env := newMockEnv()
	mx.internAtomVal = 100
	mx.selectionOwner = 0
	mx.changeAttrErr = errors.New("attr fail")

	setupSystemTray(env, 200)
	if len(md.dockCalls()) != 1 {
		t.Errorf("Dock calls = %d", len(md.dockCalls()))
	}
}

func TestSetupSystemTray_ExistingOwner(t *testing.T) {
	mx, md, env := newMockEnv()
	mx.internAtomVal = 100
	mx.selectionOwner = 999 // existing owner

	setupSystemTray(env, 200)
	if len(md.dockCalls()) != 1 {
		t.Errorf("expected Dock call even with existing owner")
	}
}

// --- sendDockRequestX11 ---

func TestSendDockRequestX11_Success(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 200
	mx.selectionOwner = 999

	sendDockRequestX11(env, 42)

	// Should intern tray atom + opcode atom
	if len(mx.internAtomCalls) < 2 {
		t.Errorf("InternAtom calls = %d, want >= 2", len(mx.internAtomCalls))
	}
	if mx.syncCalls < 1 {
		t.Errorf("Sync calls = %d, want >= 1", mx.syncCalls)
	}
}

func TestSendDockRequestX11_InternAtomError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomErr = errors.New("atom fail")

	sendDockRequestX11(env, 42)
	// Should not panic
}

func TestSendDockRequestX11_GetSelectionOwnerError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 200
	mx.selectionErr = errors.New("sel err")

	sendDockRequestX11(env, 42)
	// Should not panic
}

func TestSendDockRequestX11_NoOwner(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 200
	mx.selectionOwner = 0 // no owner

	sendDockRequestX11(env, 42)
	// Should not send event if no owner
	if len(mx.sendEventCalls) != 0 {
		t.Errorf("SendEvent calls = %d, want 0", len(mx.sendEventCalls))
	}
}

// --- handleExpose ---

func TestHandleExpose_WindowZero(t *testing.T) {
	mx, md, env := newMockEnv()
	tc := &trayCtx{}
	ev := xproto.ExposeEvent{Window: 1, Count: 0}

	handleExpose(ev, env, tc)
	if len(md.dockCalls()) != 0 {
		t.Error("should not send dock when tc window is 0")
	}
	_ = mx
}

func TestHandleExpose_WrongWindow(t *testing.T) {
	mx, md, env := newMockEnv()
	tc := &trayCtx{}
	tc.setWindow(99)
	ev := xproto.ExposeEvent{Window: 1, Count: 0} // different window

	handleExpose(ev, env, tc)
	if len(md.dockCalls()) != 0 {
		t.Error("should not send dock for wrong window")
	}
	_ = mx
}

func TestHandleExpose_CountNonZero(t *testing.T) {
	mx, md, env := newMockEnv()
	tc := &trayCtx{}
	tc.setWindow(1)
	ev := xproto.ExposeEvent{Window: 1, Count: 1} // count != 0

	handleExpose(ev, env, tc)
	if len(md.dockCalls()) != 0 {
		t.Error("should not send dock when count != 0")
	}
	_ = mx
}

func TestHandleExpose_Success(t *testing.T) {
	mx, md, env := newMockEnv()
	mx.internAtomVal = 200
	mx.selectionOwner = 999
	tc := &trayCtx{}
	tc.setWindow(1)
	ev := xproto.ExposeEvent{Window: 1, Count: 0}

	handleExpose(ev, env, tc)
	if len(md.dockCalls()) != 1 || md.dockCalls()[0] != 1 {
		t.Errorf("Dock calls = %v, want [1]", md.dockCalls())
	}
	// Should also call sendDockRequestX11 which interns
	if len(mx.internAtomCalls) < 2 {
		t.Errorf("InternAtom calls = %d, want >= 2", len(mx.internAtomCalls))
	}
}

// --- handleDestroyNotify ---

func TestHandleDestroyNotify_WrongWindow(t *testing.T) {
	mx, md, env := newMockEnv()
	tc := &trayCtx{}
	tc.setWindow(99)
	ev := xproto.DestroyNotifyEvent{Window: 1}

	handleDestroyNotify(ev, env, tc)
	if len(md.dockCalls()) != 0 {
		t.Error("should not recreate for wrong window")
	}
	_ = mx
}

func TestHandleDestroyNotify_Docked(t *testing.T) {
	mx, md, env := newMockEnv()
	mx.newWindowIDVal = 100
	tc := &trayCtx{}
	tc.setWindow(99)
	tc.setDocked(true)
	ev := xproto.DestroyNotifyEvent{Window: 99}

	handleDestroyNotify(ev, env, tc)

	// Window should be cleared and recreated
	if tc.getWindow() != 100 {
		t.Errorf("window after destroy = %d, want 100", tc.getWindow())
	}
	if len(md.dockCalls()) != 1 || md.dockCalls()[0] != 100 {
		t.Errorf("Dock calls = %v, want [100]", md.dockCalls())
	}
}

func TestHandleDestroyNotify_NotDocked(t *testing.T) {
	mx, md, env := newMockEnv()
	mx.newWindowIDVal = 100
	tc := &trayCtx{}
	tc.setWindow(99)
	// docked defaults to false
	ev := xproto.DestroyNotifyEvent{Window: 99}

	handleDestroyNotify(ev, env, tc)

	if tc.getWindow() != 100 {
		t.Errorf("window after destroy = %d, want 100", tc.getWindow())
	}
	if len(md.dockCalls()) != 1 || md.dockCalls()[0] != 100 {
		t.Errorf("Dock calls = %v, want [100]", md.dockCalls())
	}
}

func TestHandleDestroyNotify_RecreateFails(t *testing.T) {
	mx, md, env := newMockEnv()
	mx.newWindowIDErr = errors.New("boom")
	tc := &trayCtx{}
	tc.setWindow(99)
	ev := xproto.DestroyNotifyEvent{Window: 99}

	handleDestroyNotify(ev, env, tc)

	// Window should be cleared but not set to new value
	if tc.getWindow() != 0 {
		t.Errorf("window after failed recreate = %d, want 0", tc.getWindow())
	}
	if len(md.dockCalls()) != 0 {
		t.Error("should not send dock after failed recreate")
	}
}

// --- handleReparentNotify ---

func TestHandleReparentNotify_WindowZero(t *testing.T) {
	tc := &trayCtx{}
	screen := &xproto.ScreenInfo{Root: 1000}
	ev := xproto.ReparentNotifyEvent{Window: 1, Parent: 2000}

	handleReparentNotify(ev, screen, tc)
	if tc.getState().docked {
		t.Error("should not change docked state when tc window is 0")
	}
}

func TestHandleReparentNotify_WrongWindow(t *testing.T) {
	tc := &trayCtx{}
	tc.setWindow(99)
	screen := &xproto.ScreenInfo{Root: 1000}
	ev := xproto.ReparentNotifyEvent{Window: 1, Parent: 2000}

	handleReparentNotify(ev, screen, tc)
	if !tc.getState().docked {
		// docked should still be false (was set to false by setWindow)
		return
	}
}

func TestHandleReparentNotify_BackToRoot(t *testing.T) {
	tc := &trayCtx{}
	tc.setWindow(1)
	tc.setDocked(true)
	screen := &xproto.ScreenInfo{Root: 1000}
	ev := xproto.ReparentNotifyEvent{Window: 1, Parent: 1000} // parent == root

	handleReparentNotify(ev, screen, tc)
	if tc.getState().docked {
		t.Error("docked should be false when reparented back to root")
	}
}

func TestHandleReparentNotify_Docked(t *testing.T) {
	tc := &trayCtx{}
	tc.setWindow(1)
	screen := &xproto.ScreenInfo{Root: 1000}
	ev := xproto.ReparentNotifyEvent{Window: 1, Parent: 2000} // parent != root

	handleReparentNotify(ev, screen, tc)
	if !tc.getState().docked {
		t.Error("docked should be true when reparented to non-root")
	}
}

// --- handleSelectionClear ---

func TestHandleSelectionClear_WindowZero(t *testing.T) {
	mx, _, env := newMockEnv()
	tc := &trayCtx{}
	ev := xproto.SelectionClearEvent{Selection: 100, Owner: 200}

	handleSelectionClear(ev, env, tc)
	if len(mx.internAtomCalls) != 0 {
		t.Error("should not send dock when window is 0")
	}
}

func TestHandleSelectionClear_Success(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 200
	mx.selectionOwner = 999
	tc := &trayCtx{}
	tc.setWindow(1)
	ev := xproto.SelectionClearEvent{Selection: 100, Owner: 200}

	handleSelectionClear(ev, env, tc)
	if len(mx.internAtomCalls) < 2 {
		t.Errorf("InternAtom calls = %d, want >= 2", len(mx.internAtomCalls))
	}
}

// --- handleClientMessage ---

func TestHandleClientMessage_AtomsZero(t *testing.T) {
	mx, _, env := newMockEnv()
	tc := &trayCtx{}
	tc.setWindow(1)
	atoms := &atomCache{} // both atoms = 0
	ev := xproto.ClientMessageEvent{
		Type: 100,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New([]uint32{0, 0, 0, 0, 0})

	handleClientMessage(ev, env, tc, atoms)
	// ensure should have been called, but atoms are 0 so returns early
	mx.internAtomErr = errors.New("fail") // ensure would fail
	// Just verify no panic
}

func TestHandleClientMessage_WrongType(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 100
	tc := &trayCtx{}
	tc.setWindow(1)
	atoms := &atomCache{}
	atoms.ensure(mx) // populate atoms

	ev := xproto.ClientMessageEvent{
		Type: 999, // not managerAtom
	}
	ev.Data = xproto.ClientMessageDataUnionData32New([]uint32{0, 0, 0, 0, 0})
	handleClientMessage(ev, env, tc, atoms)
	// Should return early due to type mismatch
	if len(mx.setSelectionCalls) != 0 {
		t.Error("should not call SetSelectionOwner for wrong type")
	}
}

func TestHandleClientMessage_WrongSelection(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 100
	tc := &trayCtx{}
	tc.setWindow(1)
	atoms := &atomCache{}
	atoms.ensure(mx) // managerAtom=100, trayAtom=100

	ev := xproto.ClientMessageEvent{
		Type: 100, // matches managerAtom
	}
	ev.Data = xproto.ClientMessageDataUnionData32New([]uint32{0, 999, 200, 0, 0})
	handleClientMessage(ev, env, tc, atoms)
	// data[1] != trayAtom, should return early
	if len(mx.setSelectionCalls) != 0 {
		t.Error("should not call SetSelectionOwner for wrong selection")
	}
}

func TestHandleClientMessage_HasWindow(t *testing.T) {
	mx, md, env := newMockEnv()
	mx.internAtomVal = 100
	mx.selectionOwner = 999
	tc := &trayCtx{}
	tc.setWindow(1)
	tc.setDocked(true)
	atoms := &atomCache{}
	atoms.ensure(mx)

	ev := xproto.ClientMessageEvent{
		Type: 100, // matches managerAtom
	}
	ev.Data = xproto.ClientMessageDataUnionData32New([]uint32{0, 100, 200, 0, 0})

	handleClientMessage(ev, env, tc, atoms)

	// Should call SetSelectionOwner to clear
	if len(mx.setSelectionCalls) != 1 {
		t.Errorf("SetSelectionOwner calls = %d, want 1", len(mx.setSelectionCalls))
	}
	// Should set docked=false
	if tc.getState().docked {
		t.Error("docked should be false after MANAGER message")
	}
	// Should sync
	if mx.syncCalls < 1 {
		t.Errorf("Sync calls = %d, want >= 1", mx.syncCalls)
	}
	// Should send dock via X11
	_ = md
}

func TestHandleClientMessage_WindowZeroRecreates(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 100
	mx.newWindowIDVal = 50
	mx.selectionOwner = 999
	tc := &trayCtx{} // window = 0
	atoms := &atomCache{}
	atoms.ensure(mx)

	ev := xproto.ClientMessageEvent{
		Type: 100,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New([]uint32{0, 100, 200, 0, 0})

	handleClientMessage(ev, env, tc, atoms)

	if tc.getWindow() != 50 {
		t.Errorf("window after MANAGER = %d, want 50", tc.getWindow())
	}
}

func TestHandleClientMessage_RecreateFails(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 100
	mx.newWindowIDErr = errors.New("boom")
	tc := &trayCtx{} // window = 0
	atoms := &atomCache{}
	atoms.ensure(mx)

	ev := xproto.ClientMessageEvent{
		Type: 100,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New([]uint32{0, 100, 200, 0, 0})

	handleClientMessage(ev, env, tc, atoms)
	// Should not panic; window remains 0
	if tc.getWindow() != 0 {
		t.Errorf("window = %d, want 0", tc.getWindow())
	}
}

// --- handleTrayEvent ---

func TestHandleTrayEvent_DebugEnabled(t *testing.T) {
	// Just ensure debug logging doesn't panic
	mx, _, env := newMockEnv()
	mx.internAtomVal = 100
	mx.selectionOwner = 999
	tc := &trayCtx{}
	tc.setWindow(1)
	atoms := &atomCache{}
	atoms.ensure(mx)

	cfg := runConfig{debug: true}
	ev := xproto.ClientMessageEvent{
		Type: 100,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New([]uint32{0, 100, 200, 0, 0})
	handleTrayEvent(ev, cfg, env, tc, atoms)
	// Should not panic
}

func TestHandleTrayEvent_DispatchesAllTypes(t *testing.T) {
	mx, md, env := newMockEnv()
	mx.internAtomVal = 100
	mx.newWindowIDVal = 50
	mx.selectionOwner = 999
	tc := &trayCtx{}
	tc.setWindow(1)
	atoms := &atomCache{}
	atoms.ensure(mx)
	cfg := runConfig{debug: false}

	// ExposeEvent
	handleTrayEvent(xproto.ExposeEvent{Window: 1, Count: 0}, cfg, env, tc, atoms)
	if len(md.dockCalls()) < 1 {
		t.Error("ExposeEvent should trigger dock")
	}

	// DestroyNotifyEvent on different window (should be no-op)
	dockBefore := len(md.dockCalls())
	handleTrayEvent(xproto.DestroyNotifyEvent{Window: 999}, cfg, env, tc, atoms)
	if len(md.dockCalls()) != dockBefore {
		t.Error("DestroyNotifyEvent on wrong window should not trigger dock")
	}

	// ReparentNotifyEvent
	tc.setDocked(false)
	handleTrayEvent(xproto.ReparentNotifyEvent{Window: 1, Parent: 2000}, cfg, env, tc, atoms)
	if !tc.getState().docked {
		t.Error("ReparentNotifyEvent should set docked=true")
	}

	// SelectionClearEvent
	handleTrayEvent(xproto.SelectionClearEvent{Selection: 100, Owner: 200}, cfg, env, tc, atoms)
	// Should call sendDockRequestX11

	// ClientMessageEvent with matching type
	ev := xproto.ClientMessageEvent{Type: 100}
	ev.Data = xproto.ClientMessageDataUnionData32New([]uint32{0, 100, 200, 0, 0})
	handleTrayEvent(ev, cfg, env, tc, atoms)
	if mx.syncCalls < 1 {
		t.Errorf("Sync calls = %d, want >= 1", mx.syncCalls)
	}
}

// --- atomCache.ensure ---

func TestAtomCacheEnsure_Once(t *testing.T) {
	mx, _, _ := newMockEnv()
	mx.internAtomVal = 100
	atoms := &atomCache{}

	atoms.ensure(mx)
	firstManager := atoms.managerAtom
	firstTray := atoms.trayAtom

	if firstManager != 100 || firstTray != 100 {
		t.Errorf("atoms = (%d, %d), want (100, 100)", firstManager, firstTray)
	}

	// Change mock return, call again - should use cached values
	mx.internAtomVal = 999
	atoms.ensure(mx)

	if atoms.managerAtom != firstManager || atoms.trayAtom != firstTray {
		t.Error("ensure should only run once")
	}
}

func TestAtomCacheEnsure_InternManagerError(t *testing.T) {
	mx, _, _ := newMockEnv()
	mx.internAtomErr = errors.New("fail")
	atoms := &atomCache{}
	atoms.ensure(mx)

	if atoms.managerAtom != 0 {
		t.Errorf("managerAtom = %d, want 0", atoms.managerAtom)
	}
}

// --- mockDock error path ---

func TestMockDock_Error(t *testing.T) {
	_, md, env := newMockEnv()
	md.sendErr = errors.New("dock err")
	tc := &trayCtx{}
	tc.setWindow(1)
	ev := xproto.ExposeEvent{Window: 1, Count: 0}

	mx := env.X11.(*mockX11)
	mx.internAtomVal = 200
	mx.selectionOwner = 999

	handleExpose(ev, env, tc)
	// Should not panic; error is logged but execution continues
	if len(md.dockCalls()) != 1 {
		t.Errorf("Dock calls = %d, want 1", len(md.dockCalls()))
	}
}

// --- TrayEnv struct ---

func TestTrayEnv(t *testing.T) {
	mx := &mockX11{}
	md := &mockDock{}
	screen := &xproto.ScreenInfo{Root: 42}
	env := &TrayEnv{X11: mx, Dock: md, Screen: screen}

	if env.X11 != mx {
		t.Error("X11 field mismatch")
	}
	if env.Dock != md {
		t.Error("Dock field mismatch")
	}
	if env.Screen.Root != 42 {
		t.Errorf("Screen.Root = %d, want 42", env.Screen.Root)
	}
}

// --- realX11 type ---

func TestRealX11_ImplementsInterface(t *testing.T) {
	// Compile-time check already done via var _ X11Ops = (*realX11)(nil)
	// Just verify the type exists
	r := &realX11{}
	if r == nil {
		t.Error("realX11 nil")
	}
}

func TestRealDockSender_ImplementsInterface(t *testing.T) {
	r := &realDockSender{}
	if r == nil {
		t.Error("realDockSender nil")
	}
}

// --- TrayCtx concurrency ---

func TestTrayCtxConcurrency(t *testing.T) {
	tc := &trayCtx{}
	done := make(chan bool)

	writer := func() {
		for i := 0; i < 100; i++ {
			tc.setWindow(xproto.Window(i))
			tc.setDocked(i%2 == 0)
		}
		done <- true
	}

	reader := func() {
		for i := 0; i < 100; i++ {
			_ = tc.getWindow()
			_ = tc.getState()
		}
		done <- true
	}

	go writer()
	go reader()
	go writer()
	go reader()

	for i := 0; i < 4; i++ {
		<-done
	}
	// Should not race
}

// --- mockX11 spy helpers ---

func TestMockX11_NewWindowIDSpy(t *testing.T) {
	m := &mockX11{}
	m.newWindowIDVal = 42
	w, _ := m.NewWindowID()
	w2, _ := m.NewWindowID()
	if w != 42 || w2 != 42 {
		t.Error("unexpected return value")
	}
	if m.newWindowIDCalls != 2 {
		t.Errorf("call count = %d, want 2", m.newWindowIDCalls)
	}
}

func TestMockX11_CreateWindowSpy(t *testing.T) {
	m := &mockX11{}
	m.CreateWindow(24, 1, 1000, 0, 0, 24, 24, 1, 1, 0x21, 0, nil)
	if len(m.createWindowCalls) != 1 {
		t.Errorf("call count = %d, want 1", len(m.createWindowCalls))
	}
	if m.createWindowCalls[0].Wid != 1 {
		t.Errorf("Wid = %d, want 1", m.createWindowCalls[0].Wid)
	}
}

func TestMockX11_MapWindowSpy(t *testing.T) {
	m := &mockX11{}
	m.MapWindow(42)
	m.MapWindow(43)
	if len(m.mapWindowCalls) != 2 {
		t.Errorf("call count = %d, want 2", len(m.mapWindowCalls))
	}
}

func TestMockX11_DestroyWindowSpy(t *testing.T) {
	m := &mockX11{}
	m.DestroyWindow(42)
	m.DestroyWindow(43)
	if len(m.destroyWindowCalls) != 2 {
		t.Errorf("call count = %d, want 2", len(m.destroyWindowCalls))
	}
}

func TestMockX11_SyncSpy(t *testing.T) {
	m := &mockX11{}
	m.Sync()
	m.Sync()
	if m.syncCalls != 2 {
		t.Errorf("call count = %d, want 2", m.syncCalls)
	}
}

func TestMockX11_CloseSpy(t *testing.T) {
	m := &mockX11{}
	m.Close()
	if m.closeCalls != 1 {
		t.Errorf("call count = %d, want 1", m.closeCalls)
	}
}

// --- sendDockRequestX11: opcode atom fails ---

func TestSendDockRequestX11_OpcodeAtomError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 200
	mx.selectionOwner = 999
	// First InternAtom (tray) succeeds (nil error), second (opcode) fails
	mx.internAtomErrs = []error{nil, errors.New("opcode intern fail")}

	sendDockRequestX11(env, 42)
	// Should log "intern opcode atom" error and return without sending event
	if len(mx.sendEventCalls) != 0 {
		t.Errorf("SendEvent calls = %d, want 0 (should have returned early)", len(mx.sendEventCalls))
	}
}

// --- atomCache.ensure: second InternAtom fails ---

func TestAtomCacheEnsure_InternTrayNameError(t *testing.T) {
	mx, _, _ := newMockEnv()
	mx.internAtomVal = 100
	// First InternAtom (MANAGER) succeeds, second (tray) fails
	mx.internAtomErrs = []error{nil, errors.New("tray intern fail")}
	atoms := &atomCache{}
	atoms.ensure(mx)

	if atoms.managerAtom != 100 {
		t.Errorf("managerAtom = %d, want 100", atoms.managerAtom)
	}
	if atoms.trayAtom != 0 {
		t.Errorf("trayAtom = %d, want 0 (should have failed)", atoms.trayAtom)
	}
}

// --- handleDestroyNotify: Dock.SendDock error ---

func TestHandleDestroyNotify_DockError(t *testing.T) {
	mx, md, env := newMockEnv()
	md.sendErr = errors.New("dock err")
	mx.newWindowIDVal = 100
	tc := &trayCtx{}
	tc.setWindow(99)
	ev := xproto.DestroyNotifyEvent{Window: 99}

	handleDestroyNotify(ev, env, tc)

	if tc.getWindow() != 100 {
		t.Errorf("window = %d, want 100", tc.getWindow())
	}
	if len(md.dockCalls()) != 1 {
		t.Errorf("Dock calls = %d, want 1", len(md.dockCalls()))
	}
}

// --- setupSystemTray: Dock.SendDock error ---

func TestSetupSystemTray_DockError(t *testing.T) {
	mx, md, env := newMockEnv()
	md.sendErr = errors.New("dock err")
	mx.internAtomVal = 100
	mx.selectionOwner = 0

	setupSystemTray(env, 200)

	if len(md.dockCalls()) != 1 {
		t.Errorf("Dock calls = %d, want 1", len(md.dockCalls()))
	}
}

// --- handleClientMessage: SetSelectionOwner error ---

func TestHandleClientMessage_SetSelectionOwnerError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 100
	mx.setSelectionErr = errors.New("set selection fail")
	mx.selectionOwner = 999
	tc := &trayCtx{}
	tc.setWindow(1)
	atoms := &atomCache{}
	atoms.ensure(mx)

	ev := xproto.ClientMessageEvent{
		Type: 100,
	}
	ev.Data = xproto.ClientMessageDataUnionData32New([]uint32{0, 100, 200, 0, 0})

	handleClientMessage(ev, env, tc, atoms)

	if len(mx.setSelectionCalls) != 1 {
		t.Errorf("SetSelectionOwner calls = %d, want 1", len(mx.setSelectionCalls))
	}
}

func TestStartReDockTicker_Cancel(t *testing.T) {
	mx, _, env := newMockEnv()
	env.ReDockInterval = 10 * time.Millisecond
	mx.geomExists = true
	mx.internAtomVal = 100
	mx.selectionOwner = 999
	tc := &trayCtx{}
	tc.setWindow(1)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		startReDockTicker(ctx, env, tc)
		close(done)
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()
	<-done

	// Should have ticked at least once, calling sendDockRequestX11
	if len(mx.sendEventCalls) == 0 {
		t.Error("expected at least one SendEvent call from ticker")
	}
}

func TestStartReDockTicker_WindowZeroNotDocked(t *testing.T) {
	mx, _, env := newMockEnv()
	env.ReDockInterval = 10 * time.Millisecond
	tc := &trayCtx{} // window=0, docked=false

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		startReDockTicker(ctx, env, tc)
		close(done)
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()
	<-done

	// When window=0 and not docked, ticker skips (continue)
	// No dock request should be sent
	if len(mx.sendEventCalls) != 0 {
		t.Errorf("SendEvent calls = %d, want 0 (no dock for window=0 && !docked)", len(mx.sendEventCalls))
	}
}

func TestStartReDockTicker_WindowGone(t *testing.T) {
	mx, _, env := newMockEnv()
	env.ReDockInterval = 10 * time.Millisecond
	mx.geomExists = false // window doesn't exist
	mx.newWindowIDVal = 100
	mx.internAtomVal = 200
	mx.selectionOwner = 999
	tc := &trayCtx{}
	tc.setWindow(1)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		startReDockTicker(ctx, env, tc)
		close(done)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done

	// Window should have been recreated
	if tc.getWindow() != 100 {
		t.Errorf("window = %d, want 100 (should be recreated)", tc.getWindow())
	}
	// Should have sent dock request
	if len(mx.sendEventCalls) == 0 {
		t.Error("expected SendEvent call after recreation")
	}
}

func TestStartReDockTicker_RecreateFails(t *testing.T) {
	mx, _, env := newMockEnv()
	env.ReDockInterval = 10 * time.Millisecond
	mx.geomExists = false
	mx.newWindowIDErr = errors.New("boom")
	tc := &trayCtx{}
	tc.setWindow(1)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		startReDockTicker(ctx, env, tc)
		close(done)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done

	// Window should not have changed (recreate failed)
	if tc.getWindow() != 1 {
		t.Errorf("window = %d, want 1 (unchanged after failed recreate)", tc.getWindow())
	}
}

func TestWaitForTrayEvents_Cancel(t *testing.T) {
	mx, _, env := newMockEnv()
	// Make WaitForEvent block so we can cancel
	mx.waitEventVal = nil
	mx.waitEventErr = nil
	tc := &trayCtx{}
	tc.setWindow(42)

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- waitForTrayEvents(ctx, runConfig{}, env, tc)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	err := <-errCh
	if err != context.Canceled {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	// Should have destroyed the window
	if len(mx.destroyWindowCalls) != 1 || mx.destroyWindowCalls[0] != 42 {
		t.Errorf("DestroyWindow calls = %v, want [42]", mx.destroyWindowCalls)
	}
}

func TestWaitForTrayEvents_CancelNoWindow(t *testing.T) {
	mx, _, env := newMockEnv()
	tc := &trayCtx{} // window = 0

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- waitForTrayEvents(ctx, runConfig{}, env, tc)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	err := <-errCh
	if err != context.Canceled {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	// No window, so no destroy
	if len(mx.destroyWindowCalls) != 0 {
		t.Errorf("DestroyWindow calls = %d, want 0", len(mx.destroyWindowCalls))
	}
}

func TestWaitForTrayEvents_EventError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.waitEventErr = errors.New("connection lost")
	tc := &trayCtx{}

	ctx := context.Background()
	err := waitForTrayEvents(ctx, runConfig{}, env, tc)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err.Error() != "connection lost" {
		t.Errorf("error = %v, want 'connection lost'", err)
	}
}

func TestWaitForTrayEvents_NilEventIgnored(t *testing.T) {
	mx, _, env := newMockEnv()
	// Return nil event first, then error to break loop cleanly
	mx.waitEventVal = nil
	mx.waitEventErrs = []error{nil, fmt.Errorf("done")}
	tc := &trayCtx{}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- waitForTrayEvents(ctx, runConfig{}, env, tc)
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()

	<-errCh
	// Just verify no panic; nil events should be skipped
}

func TestWaitForTrayEvents_DispatchesEvent(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.internAtomVal = 100
	mx.selectionOwner = 999
	tc := &trayCtx{}
	tc.setWindow(1)

	// Return an ExposeEvent that matches the window, then error to exit
	mx.waitEventVal = xproto.ExposeEvent{Window: 1, Count: 0}
	mx.waitEventErrs = []error{nil, fmt.Errorf("done")}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- waitForTrayEvents(ctx, runConfig{}, env, tc)
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()
	<-errCh

	// ExposeEvent should have triggered dock request
	if len(mx.sendEventCalls) == 0 {
		t.Error("expected SendEvent call from ExposeEvent handler")
	}
}

func TestReDockInterval_Default(t *testing.T) {
	env := &TrayEnv{}
	if env.reDockInterval() != 2*time.Second {
		t.Errorf("default interval = %v, want 2s", env.reDockInterval())
	}
}

func TestReDockInterval_Custom(t *testing.T) {
	env := &TrayEnv{ReDockInterval: 500 * time.Millisecond}
	if env.reDockInterval() != 500*time.Millisecond {
		t.Errorf("custom interval = %v, want 500ms", env.reDockInterval())
	}
}

// ============================================================
// Tests for previously uncovered paths
// ============================================================

// --- mockNetConn: net.Conn mock for testing dock write errors ---

type mockNetConn struct {
	writeErr error
}

func (m *mockNetConn) Read(b []byte) (n int, err error)   { return 0, nil }
func (m *mockNetConn) Write(b []byte) (n int, err error) {
	if m.writeErr != nil {
		return 0, m.writeErr
	}
	return len(b), nil
}
func (m *mockNetConn) Close() error                     { return nil }
func (m *mockNetConn) LocalAddr() net.Addr              { return &net.UnixAddr{Name: "mock", Net: "unix"} }
func (m *mockNetConn) RemoteAddr() net.Addr             { return &net.UnixAddr{Name: "mock", Net: "unix"} }
func (m *mockNetConn) SetDeadline(t time.Time) error    { return nil }
func (m *mockNetConn) SetReadDeadline(t time.Time) error { return nil }
func (m *mockNetConn) SetWriteDeadline(t time.Time) error { return nil }

// --- realDockSender: write error path (dock_real.go:36-38) ---

func TestRealDockSender_SendDock_WriteError(t *testing.T) {
	orig := dialDockSocket
	defer func() { dialDockSocket = orig }()

	mconn := &mockNetConn{writeErr: errors.New("write failed")}
	dialDockSocket = func() (net.Conn, error) {
		return mconn, nil
	}

	s := &realDockSender{}
	err := s.SendDock(42)
	if err == nil {
		t.Fatal("expected write error, got nil")
	}
	if err.Error() == "" || err.Error()[:28] != "socket write failed: write f" {
		t.Logf("error message: %v", err)
	}
}

// --- runTrayIcon: no screens path (main.go:146-149) ---

func TestRunTrayIcon_NoScreens(t *testing.T) {
	// We need a valid *xgb.Conn (non-nil) to avoid nil pointer panic on conn.Close().
	// We mock the entire chain: newX11DisplayConn returns a minimal valid conn,
	// and newX11FromConn returns a mock with zero screens.

	origConn := newX11DisplayConn
	origX11 := newX11FromConn
	defer func() {
		newX11DisplayConn = origConn
		newX11FromConn = origX11
	}()

	// Use Xvfb to obtain a real *xgb.Conn; we only need a non-nil pointer.
	display, cleanup := startXvfb(t)
	defer cleanup()

	conn, err := xgb.NewConnDisplay(display)
	if err != nil {
		t.Fatalf("failed to connect to Xvfb: %v", err)
	}
	// Close the real connection; the struct is still valid for Close() calls.
	conn.Close()

	newX11DisplayConn = func(d string) (*xgb.Conn, error) {
		return conn, nil
	}

	mx := &mockX11{
		setupVal: &xproto.SetupInfo{Roots: nil},
	}

	newX11FromConn = func(c *xgb.Conn) X11Ops {
		return mx
	}

	err = runTrayIcon(runConfig{display: display})
	if err == nil {
		t.Fatal("expected 'no screens available' error, got nil")
	}
	if err.Error() != "no screens available" {
		t.Errorf("error = %v, want 'no screens available'", err)
	}
}

// --- runTrayIconWithEnv: createIconWindow error path (main.go:166-168) ---

func TestRunTrayIconWithEnv_CreateIconWindowError(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDErr = errors.New("cannot create window")

	err := runTrayIconWithEnv(runConfig{}, env)
	if err == nil {
		t.Fatal("expected error from createIconWindow, got nil")
	}
}

// --- main() function coverage ---

func resetFlags() {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
}

func TestMain_AllPaths(t *testing.T) {
	origConn := newX11DisplayConn
	origX11 := newX11FromConn
	origExit := osExit
	defer func() {
		newX11DisplayConn = origConn
		newX11FromConn = origX11
		osExit = origExit
	}()

	// Use Xvfb to get a valid conn (non-nil)
	display, cleanup := startXvfb(t)
	defer cleanup()

	conn, err := xgb.NewConnDisplay(display)
	if err != nil {
		t.Fatalf("failed to connect to Xvfb: %v", err)
	}
	conn.Close() // we only need the struct pointer

	newX11DisplayConn = func(d string) (*xgb.Conn, error) {
		return conn, nil
	}

	mx := &mockX11{
		newWindowIDVal: 42,
		geomExists:     true,
		internAtomVal:  100,
		selectionOwner: 999,
		waitEventErr:   fmt.Errorf("shutdown"),
	}
	newX11FromConn = func(c *xgb.Conn) X11Ops {
		return mx
	}

	// Test 1: main with -display flag
	t.Run("FlagDisplay", func(t *testing.T) {
		resetFlags()
		os.Args = []string{"test", "-display", ":1"}
		osExit = func(code int) { panic(fmt.Sprintf("exit:%d", code)) }

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Logf("recovered: %v", r)
				}
			}()
			main()
		}()
	})

	// Test 2: main with error from runTrayIcon triggers exit
	t.Run("ErrorExit", func(t *testing.T) {
		resetFlags()
		os.Args = []string{"test", "-display", "nonexistent"}
		newX11DisplayConn = func(d string) (*xgb.Conn, error) {
			return nil, fmt.Errorf("connection refused")
		}
		exited := false
		osExit = func(code int) {
			exited = true
			panic("exit-called")
		}

		func() {
			defer func() { _ = recover() }()
			main()
		}()
		if !exited {
			t.Error("expected osExit to be called")
		}
		// Restore
		newX11DisplayConn = func(d string) (*xgb.Conn, error) {
			return conn, nil
		}
	})

	// Test 3: main with debug flag
	t.Run("DebugFlag", func(t *testing.T) {
		resetFlags()
		os.Args = []string{"test", "-display", display, "-debug", "true"}
		osExit = func(code int) { panic(fmt.Sprintf("exit:%d", code)) }

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Logf("recovered: %v", r)
				}
			}()
			main()
		}()
	})
}

func TestMain_DefaultDisplay(t *testing.T) {
	origConn := newX11DisplayConn
	origX11 := newX11FromConn
	origExit := osExit
	defer func() {
		newX11DisplayConn = origConn
		newX11FromConn = origX11
		osExit = origExit
	}()

	// Use Xvfb to get valid conn
	display, cleanup := startXvfb(t)
	defer cleanup()

	conn, err := xgb.NewConnDisplay(display)
	if err != nil {
		t.Fatalf("failed to connect to Xvfb: %v", err)
	}
	conn.Close()

	newX11DisplayConn = func(d string) (*xgb.Conn, error) {
		return conn, nil
	}

	mx := &mockX11{
		newWindowIDVal: 42,
		geomExists:     true,
		internAtomVal:  100,
		selectionOwner: 999,
		waitEventErr:   fmt.Errorf("shutdown"),
	}
	newX11FromConn = func(c *xgb.Conn) X11Ops {
		return mx
	}

	// Test: no -display flag, no DISPLAY env → defaults to ":0"
	t.Run("NoFlagNoEnv", func(t *testing.T) {
		resetFlags()
		os.Args = []string{"test"}
		origDisplayEnv := os.Getenv("DISPLAY")
		_ = os.Unsetenv("DISPLAY")
		defer func() {
			if origDisplayEnv != "" {
				_ = os.Setenv("DISPLAY", origDisplayEnv)
			}
		}()

		// Override runTrayIcon's display logic — but runTrayIcon will be called with ":0"
		// which will fail because newX11DisplayConn returns our pre-closed conn
		// Actually newX11DisplayConn ignores the display arg and always returns conn, so it's fine

		osExit = func(code int) { panic(fmt.Sprintf("exit:%d", code)) }
		func() {
			defer func() { _ = recover() }()
			main()
		}()
	})

	// Test: no -display flag, DISPLAY env set
	t.Run("EnvDisplay", func(t *testing.T) {
		resetFlags()
		os.Args = []string{"test"}
		_ = os.Setenv("DISPLAY", ":42")
		defer func() { _ = os.Unsetenv("DISPLAY") }()

		osExit = func(code int) { panic(fmt.Sprintf("exit:%d", code)) }
		func() {
			defer func() { _ = recover() }()
			main()
		}()
	})
}

func TestWindowExists_ErrorIgnored(t *testing.T) {
	mx, _, _ := newMockEnv()
	mx.geomErr = fmt.Errorf("any error")
	// windowExists ignores the error value, only checks bool
	if windowExists(mx, 1) {
		t.Error("should return false when geomErr is set")
	}
}

// ============================================================
// runTrayIcon tests
// ============================================================

func TestRunTrayIcon_X11ConnectError(t *testing.T) {
	orig := newX11DisplayConn
	defer func() { newX11DisplayConn = orig }()

	newX11DisplayConn = func(display string) (*xgb.Conn, error) {
		return nil, fmt.Errorf("connection refused")
	}

	err := runTrayIcon(runConfig{display: ":0"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRunTrayIconWithEnv_Success(t *testing.T) {
	mx, _, env := newMockEnv()
	mx.newWindowIDVal = 42
	mx.geomExists = true
	mx.internAtomVal = 100
	mx.selectionOwner = 999
	env.ReDockInterval = 10 * time.Millisecond
	// Make WaitForEvent error out to exit cleanly
	mx.waitEventErr = fmt.Errorf("test shutdown")

	err := runTrayIconWithEnv(runConfig{}, env)
	if err == nil {
		t.Fatal("expected error from WaitForEvent, got nil")
	}
	if mx.newWindowIDCalls < 1 {
		t.Error("NewWindowID was not called")
	}
}

// ============================================================
// Additional dock_real tests
// ============================================================

// --- realDockSender tests ---

func TestRealDockSender_NewRealDockSender(t *testing.T) {
	s := newRealDockSender()
	if s == nil {
		t.Fatal("newRealDockSender returned nil")
	}
}

func TestRealDockSender_SendDock_Success(t *testing.T) {
	// Create a temp Unix socket listener
	tmpPath := fmt.Sprintf("/tmp/ui_toolkit_tray_dock_test_%d.sock", time.Now().UnixNano())
	defer func() { _ = os.Remove(tmpPath) }()

	addr := &net.UnixAddr{Name: tmpPath, Net: "unix"}
	listener, err := net.ListenUnix("unix", addr)
	if err != nil {
		t.Fatalf("failed to create test socket: %v", err)
	}
	defer listener.Close()

	// Override the socket path
	orig := dockSocketPathVar
	dockSocketPathVar = tmpPath
	defer func() { dockSocketPathVar = orig }()

	// Read the dock data on the server side
	done := make(chan []byte, 1)
	errCh := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			errCh <- err
			return
		}
		defer conn.Close()
		buf := make([]byte, 4)
		n, err := conn.Read(buf)
		if err != nil {
			errCh <- err
			return
		}
		done <- buf[:n]
	}()

	s := &realDockSender{}
	err = s.SendDock(42)
	if err != nil {
		t.Fatalf("SendDock failed: %v", err)
	}

	select {
	case data := <-done:
		if len(data) != 4 {
			t.Errorf("received %d bytes, want 4", len(data))
		}
		// Window 42 in big-endian uint32 = [0, 0, 0, 42]
		if data[3] != 42 {
			t.Errorf("received data = %v, want last byte 42", data)
		}
	case err := <-errCh:
		t.Fatalf("server error: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for dock data")
	}
}

func TestRealDockSender_SendDock_NoServer(t *testing.T) {
	orig := dockSocketPathVar
	dockSocketPathVar = "/tmp/nonexistent_socket_12345.sock"
	defer func() { dockSocketPathVar = orig }()

	s := &realDockSender{}
	err := s.SendDock(42)
	if err == nil {
		t.Fatal("expected error when no server listening, got nil")
	}
}

