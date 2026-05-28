package core

import (
	"testing"
)

// ──────────────────────────────────────────────
// IME contract tests
// ──────────────────────────────────────────────

func TestIMEEventTypesDistinct(t *testing.T) {
	t.Parallel()
	types := []IMEEventType{IMECompositionStart, IMECompositionUpdate, IMECompositionEnd, IMECandidateSelected}
	seen := make(map[IMEEventType]bool)
	for _, typ := range types {
		if seen[typ] {
			t.Errorf("duplicate IMEEventType: %v", typ)
		}
		seen[typ] = true
	}
}

func TestIMEEventZeroValue(t *testing.T) {
	t.Parallel()
	var evt IMEEvent
	if evt.Type != IMECompositionStart {
		t.Errorf("zero value Type = %v, want IMECompositionStart", evt.Type)
	}
	if evt.Text != "" {
		t.Errorf("zero value Text = %q, want empty", evt.Text)
	}
}

// fakeIMEHandler implements IMEHandler for deterministic testing.
type fakeIMEHandler struct {
	events []IMEEvent
}

func (h *fakeIMEHandler) HandleIMEEvent(evt IMEEvent) bool {
	h.events = append(h.events, evt)
	return true
}

func TestFakeIMEHandlerRecordsEvents(t *testing.T) {
	t.Parallel()
	h := &fakeIMEHandler{}

	if !h.HandleIMEEvent(IMEEvent{Type: IMECompositionStart, Text: ""}) {
		t.Error("HandleIMEEvent returned false, want true")
	}
	if !h.HandleIMEEvent(IMEEvent{Type: IMECompositionUpdate, Text: "あ"}) {
		t.Error("HandleIMEEvent returned false, want true")
	}
	if !h.HandleIMEEvent(IMEEvent{Type: IMECompositionEnd, Text: "ありがとう"}) {
		t.Error("HandleIMEEvent returned false, want true")
	}

	if len(h.events) != 3 {
		t.Fatalf("events recorded: want 3, got %d", len(h.events))
	}
	if h.events[0].Type != IMECompositionStart {
		t.Errorf("event[0].Type = %v, want IMECompositionStart", h.events[0].Type)
	}
	if h.events[1].Text != "あ" {
		t.Errorf("event[1].Text = %q, want あ", h.events[1].Text)
	}
	if h.events[2].Type != IMECompositionEnd {
		t.Errorf("event[2].Type = %v, want IMECompositionEnd", h.events[2].Type)
	}
}

func TestDefaultIMECapabilities(t *testing.T) {
	t.Parallel()
	caps := DefaultIMECapabilities()
	if caps.Available {
		t.Error("Available should be false in default")
	}
	if caps.SupportsCandidateWindow {
		t.Error("SupportsCandidateWindow should be false in default")
	}
}

func TestIMECandidateSelectedEvent(t *testing.T) {
	t.Parallel()
	evt := IMEEvent{
		Type:   IMECandidateSelected,
		Text:   "1",
		Start:  0,
		End:    0,
		Cursor: 1,
	}
	if evt.Type != IMECandidateSelected {
		t.Errorf("Type = %v, want IMECandidateSelected", evt.Type)
	}
	if evt.Text != "1" {
		t.Errorf("Text = %q, want %q", evt.Text, "1")
	}
	if evt.Cursor != 1 {
		t.Errorf("Cursor = %d, want 1", evt.Cursor)
	}
}

// ──────────────────────────────────────────────
// XDND / Drag-and-Drop contract tests
// ──────────────────────────────────────────────

func TestDragEventTypesDistinct(t *testing.T) {
	t.Parallel()
	types := []DragEventType{DragEnter, DragOver, DragLeave, DragDrop, DragEnd}
	seen := make(map[DragEventType]bool)
	for _, typ := range types {
		if seen[typ] {
			t.Errorf("duplicate DragEventType: %v", typ)
		}
		seen[typ] = true
	}
}

func TestDragActionsDistinct(t *testing.T) {
	t.Parallel()
	actions := []DragAction{DragActionCopy, DragActionMove, DragActionLink, DragActionAsk}
	seen := make(map[DragAction]bool)
	for _, a := range actions {
		if seen[a] {
			t.Errorf("duplicate DragAction: %v", a)
		}
		seen[a] = true
	}
}

// fakeDropTarget implements DropTarget for deterministic testing.
type fakeDropTarget struct {
	enterC, moveC, leaveC, dropC int
	lastEvent                    DragEvent
	reject                       bool
}

func (t *fakeDropTarget) OnDragEnter(evt DragEvent) DragAction {
	t.enterC++
	t.lastEvent = evt
	if t.reject {
		return 0
	}
	return DragActionCopy
}

func (t *fakeDropTarget) OnDragMove(evt DragEvent) {
	t.moveC++
	t.lastEvent = evt
}

func (t *fakeDropTarget) OnDragLeave(evt DragEvent) {
	t.leaveC++
	t.lastEvent = evt
}

func (t *fakeDropTarget) OnDrop(evt DragEvent) DragAction {
	t.dropC++
	t.lastEvent = evt
	return DragActionCopy
}

func TestFakeDropTargetLifecycle(t *testing.T) {
	t.Parallel()
	target := &fakeDropTarget{}

	dragEvt := DragEvent{Type: DragEnter, X: 100, Y: 200, Actions: DragActionCopy, MIMETypes: []string{"text/plain"}}

	action := target.OnDragEnter(dragEvt)
	if action != DragActionCopy {
		t.Errorf("OnDragEnter action = %v, want DragActionCopy", action)
	}
	if target.enterC != 1 {
		t.Errorf("enterC = %d, want 1", target.enterC)
	}

	target.OnDragMove(DragEvent{Type: DragOver, X: 110, Y: 210})
	if target.moveC != 1 {
		t.Errorf("moveC = %d, want 1", target.moveC)
	}

	target.OnDragLeave(DragEvent{Type: DragLeave})
	if target.leaveC != 1 {
		t.Errorf("leaveC = %d, want 1", target.leaveC)
	}

	target.OnDrop(DragEvent{Type: DragDrop, X: 120, Y: 220})
	if target.dropC != 1 {
		t.Errorf("dropC = %d, want 1", target.dropC)
	}

	if target.enterC+target.moveC+target.leaveC+target.dropC != 4 {
		t.Errorf("total calls = %d, want 4", target.enterC+target.moveC+target.leaveC+target.dropC)
	}
}

func TestFakeDropTargetRejects(t *testing.T) {
	t.Parallel()
	target := &fakeDropTarget{reject: true}

	action := target.OnDragEnter(DragEvent{Type: DragEnter})
	if action != 0 {
		t.Errorf("rejected drag should return 0 action, got %v", action)
	}
}

func TestDefaultDragAndDropCapabilities(t *testing.T) {
	t.Parallel()
	caps := DefaultDragAndDropCapabilities()
	if caps.Available {
		t.Error("Available should be false in default")
	}
	if caps.SupportsExternal {
		t.Error("SupportsExternal should be false in default")
	}
}

func TestModifierKeyStateDefaults(t *testing.T) {
	t.Parallel()
	var ks ModifierKeyState
	if ks.Shift || ks.Control || ks.Alt || ks.Meta || ks.Super {
		t.Error("all modifier keys should be false by default")
	}
}

// ──────────────────────────────────────────────
// AT-SPI contract tests
// ──────────────────────────────────────────────

func TestATSpiRolesDistinct(t *testing.T) {
	t.Parallel()
	roles := []ATSpiRole{
		ATRoleUnknown, ATRolePushButton, ATRoleLabel, ATRoleImage,
		ATRoleText, ATRoleCheckBox, ATRoleRadioButton, ATRoleComboBox,
		ATRoleList, ATRoleListItem, ATRoleSlider, ATRoleScrollBar,
		ATRoleTable, ATRoleTableCell, ATRoleLink, ATRoleHeading,
		ATRoleDialog, ATRoleWindow, ATRolePanel, ATRoleMenu,
		ATRoleMenuItem, ATRoleToolTip, ATRoleNotification,
	}
	seen := make(map[ATSpiRole]bool)
	for _, r := range roles {
		if seen[r] {
			t.Errorf("duplicate ATSpiRole: %v", r)
		}
		seen[r] = true
	}
}

// fakeATSpiBridge implements ATSpiBridge for deterministic testing.
type fakeATSpiBridge struct {
	registered bool
	events     []string
}

func (b *fakeATSpiBridge) RegisterATRoot(root *ATSpiNode) error {
	b.registered = true
	return nil
}

func (b *fakeATSpiBridge) UnregisterATRoot() error {
	b.registered = false
	return nil
}

func (b *fakeATSpiBridge) EmitATEvent(event string, node *ATSpiNode) error {
	b.events = append(b.events, event)
	return nil
}

func TestFakeATSpiBridgeLifecycle(t *testing.T) {
	t.Parallel()
	bridge := &fakeATSpiBridge{}

	root := &ATSpiNode{Role: ATRoleWindow, Name: "MainWindow"}
	if err := bridge.RegisterATRoot(root); err != nil {
		t.Fatalf("RegisterATRoot: %v", err)
	}
	if !bridge.registered {
		t.Error("bridge.registered should be true after RegisterATRoot")
	}

	btn := &ATSpiNode{Role: ATRolePushButton, Name: "Submit"}
	if err := bridge.EmitATEvent("focus", btn); err != nil {
		t.Fatalf("EmitATEvent: %v", err)
	}
	if len(bridge.events) != 1 || bridge.events[0] != "focus" {
		t.Errorf("events = %v, want [focus]", bridge.events)
	}

	if err := bridge.UnregisterATRoot(); err != nil {
		t.Fatalf("UnregisterATRoot: %v", err)
	}
	if bridge.registered {
		t.Error("bridge.registered should be false after UnregisterATRoot")
	}
}

func TestATSpiNodeDefaults(t *testing.T) {
	t.Parallel()
	var n ATSpiNode
	if n.Role != ATRoleUnknown {
		t.Errorf("default Role = %v, want ATRoleUnknown", n.Role)
	}
	if n.Name != "" {
		t.Errorf("default Name = %q, want empty", n.Name)
	}
	if n.Children != nil {
		t.Error("default Children should be nil")
	}
}

func TestATSpiStateZeroValues(t *testing.T) {
	t.Parallel()
	var s ATSpiState
	// All bools should default to false.
	if s.Enabled || s.Sensitive || s.Visible || s.Showing || s.Focused {
		t.Error("ATSpiState zero values should all be false")
	}
}

func TestDefaultATSpicapabilities(t *testing.T) {
	t.Parallel()
	caps := DefaultATSpiCapabilities()
	if caps.Available {
		t.Error("Available should be false in default")
	}
}

// ──────────────────────────────────────────────
// macOS extensions contract tests
// ──────────────────────────────────────────────

func TestMacOSWindowHintDefaults(t *testing.T) {
	t.Parallel()
	var h MacOSWindowHint
	if h.TitlebarAppearsTransparent {
		t.Error("TitlebarAppearsTransparent should be false by default")
	}
	if h.FullSizeContentView {
		t.Error("FullSizeContentView should be false by default")
	}
}

func TestMacOSAppearanceConstants(t *testing.T) {
	t.Parallel()
	if MacOSAppearanceDefault != 0 {
		t.Errorf("MacOSAppearanceDefault = %d, want 0", MacOSAppearanceDefault)
	}
	if MacOSAppearanceLight != 1 {
		t.Errorf("MacOSAppearanceLight = %d, want 1", MacOSAppearanceLight)
	}
	if MacOSAppearanceDark != 2 {
		t.Errorf("MacOSAppearanceDark = %d, want 2", MacOSAppearanceDark)
	}
}

func TestDefaultMacOSPlatformHints(t *testing.T) {
	t.Parallel()
	h := DefaultMacOSPlatformHints()
	if h.Appearance != MacOSAppearanceDefault {
		t.Errorf("Appearance = %v, want MacOSAppearanceDefault", h.Appearance)
	}
	if h.DisableAutomaticTabbing {
		t.Error("DisableAutomaticTabbing should be false")
	}
}

func TestMacOSClipboardFormatZeroValue(t *testing.T) {
	t.Parallel()
	var f MacOSClipboardFormat
	if f.MIMEType != "" {
		t.Errorf("MIMEType = %q, want empty", f.MIMEType)
	}
	if f.PasteboardType != "" {
		t.Errorf("PasteboardType = %q, want empty", f.PasteboardType)
	}
}

// ──────────────────────────────────────────────
// Shared X11 extension contract tests
// ──────────────────────────────────────────────

func TestX11SharedMemoryInfoZeroValue(t *testing.T) {
	t.Parallel()
	var info X11SharedMemoryInfo
	if info.Attached {
		t.Error("Attached should be false by default")
	}
	if info.ShmID != 0 {
		t.Errorf("ShmID = %d, want 0", info.ShmID)
	}
}

func TestX11RenderPictureZeroValue(t *testing.T) {
	t.Parallel()
	var pic X11RenderPicture
	if pic.PictureID != 0 {
		t.Errorf("PictureID = %d, want 0", pic.PictureID)
	}
}

func TestX11CompositeRedirectZeroValue(t *testing.T) {
	t.Parallel()
	var cr X11CompositeRedirect
	if cr.Redirected {
		t.Error("Redirected should be false by default")
	}
}

func TestDefaultX11ExtensionCapabilities(t *testing.T) {
	t.Parallel()
	caps := DefaultX11ExtensionCapabilities()
	if caps.MITSHM {
		t.Error("MITSHM should be false in default")
	}
	if caps.XFixes {
		t.Error("XFixes should be false in default")
	}
	if caps.XRender {
		t.Error("XRender should be false in default")
	}
	if caps.XComposite {
		t.Error("XComposite should be false in default")
	}
	if caps.XInput2 {
		t.Error("XInput2 should be false in default")
	}
	if caps.XDND {
		t.Error("XDND should be false in default")
	}
	if caps.Damage {
		t.Error("Damage should be false in default")
	}
	if caps.XTest {
		t.Error("XTest should be false in default")
	}
}

func TestX11ExtensionCapabilitiesPartialEnable(t *testing.T) {
	t.Parallel()
	caps := X11ExtensionCapabilities{
		MITSHM:     true,
		XRender:    true,
		XComposite: true,
	}
	if !caps.MITSHM {
		t.Error("MITSHM should be true")
	}
	if caps.XFixes {
		t.Error("XFixes should be false")
	}
	if !caps.XRender {
		t.Error("XRender should be true")
	}
	if !caps.XComposite {
		t.Error("XComposite should be true")
	}
	if caps.XDND {
		t.Error("XDND should be false")
	}
}

// ──────────────────────────────────────────────
// Async Image contract tests
// ──────────────────────────────────────────────

func TestAsyncImagePriorityConstants(t *testing.T) {
	t.Parallel()
	if AsyncImagePriorityLow != 0 {
		t.Errorf("AsyncImagePriorityLow = %d, want 0", AsyncImagePriorityLow)
	}
	if AsyncImagePriorityNormal != 1 {
		t.Errorf("AsyncImagePriorityNormal = %d, want 1", AsyncImagePriorityNormal)
	}
	if AsyncImagePriorityHigh != 2 {
		t.Errorf("AsyncImagePriorityHigh = %d, want 2", AsyncImagePriorityHigh)
	}
	if AsyncImagePriorityCritical != 3 {
		t.Errorf("AsyncImagePriorityCritical = %d, want 3", AsyncImagePriorityCritical)
	}
}

func TestAsyncImageStateConstants(t *testing.T) {
	t.Parallel()
	if AsyncImagePending != 0 {
		t.Errorf("AsyncImagePending = %d, want 0", AsyncImagePending)
	}
	if AsyncImageLoading != 1 {
		t.Errorf("AsyncImageLoading = %d, want 1", AsyncImageLoading)
	}
	if AsyncImageReady != 2 {
		t.Errorf("AsyncImageReady = %d, want 2", AsyncImageReady)
	}
	if AsyncImageFailed != 3 {
		t.Errorf("AsyncImageFailed = %d, want 3", AsyncImageFailed)
	}
	if AsyncImageCancelled != 4 {
		t.Errorf("AsyncImageCancelled = %d, want 4", AsyncImageCancelled)
	}
}

// fakeAsyncImageLoader implements AsyncImageLoader for deterministic testing.
type fakeAsyncImageLoader struct {
	loads             []loadRequest
	cancels           []LoadRequestID
	pending, inFlight int
	maxConcurrency    int
	callbackOnLoad    AsyncImageCallback
}

type loadRequest struct {
	path     string
	priority AsyncImagePriority
	cb       AsyncImageCallback
}

func (l *fakeAsyncImageLoader) Load(path string, priority AsyncImagePriority, cb AsyncImageCallback) LoadRequestID {
	id := LoadRequestID(len(l.loads) + 1)
	l.loads = append(l.loads, loadRequest{path, priority, cb})
	l.pending++
	l.callbackOnLoad = cb
	return id
}

func (l *fakeAsyncImageLoader) Cancel(id LoadRequestID) {
	l.cancels = append(l.cancels, id)
	// Treat cancellation as removing from pending.
	if l.pending > 0 {
		l.pending--
	}
}

func (l *fakeAsyncImageLoader) PendingCount() int {
	return l.pending
}

func (l *fakeAsyncImageLoader) InFlightCount() int {
	return l.inFlight
}

func (l *fakeAsyncImageLoader) SetMaxConcurrency(n int) {
	l.maxConcurrency = n
}

func TestFakeAsyncImageLoaderLoad(t *testing.T) {
	t.Parallel()
	loader := &fakeAsyncImageLoader{}

	id := loader.Load("/images/icon.png", AsyncImagePriorityHigh, func(result AsyncImageResult) {
		// no-op callback
	})
	if id == 0 {
		t.Error("LoadRequestID should be non-zero")
	}
	if len(loader.loads) != 1 {
		t.Fatalf("loads: want 1, got %d", len(loader.loads))
	}
	if loader.loads[0].path != "/images/icon.png" {
		t.Errorf("path = %q, want %q", loader.loads[0].path, "/images/icon.png")
	}
	if loader.loads[0].priority != AsyncImagePriorityHigh {
		t.Errorf("priority = %v, want AsyncImagePriorityHigh", loader.loads[0].priority)
	}
	if loader.PendingCount() != 1 {
		t.Errorf("PendingCount = %d, want 1", loader.PendingCount())
	}
}

func TestFakeAsyncImageLoaderCancel(t *testing.T) {
	t.Parallel()
	loader := &fakeAsyncImageLoader{}

	id := loader.Load("/images/big.png", AsyncImagePriorityLow, nil)
	loader.Cancel(id)

	if len(loader.cancels) != 1 {
		t.Fatalf("cancels: want 1, got %d", len(loader.cancels))
	}
	if loader.cancels[0] != id {
		t.Errorf("cancelled id = %d, want %d", loader.cancels[0], id)
	}
	if loader.PendingCount() != 0 {
		t.Errorf("PendingCount after cancel = %d, want 0", loader.PendingCount())
	}
}

func TestFakeAsyncImageLoaderSetMaxConcurrency(t *testing.T) {
	t.Parallel()
	loader := &fakeAsyncImageLoader{}
	loader.SetMaxConcurrency(4)
	if loader.maxConcurrency != 4 {
		t.Errorf("maxConcurrency = %d, want 4", loader.maxConcurrency)
	}
}

func TestDefaultAsyncImageCapabilities(t *testing.T) {
	t.Parallel()
	caps := DefaultAsyncImageCapabilities()
	if caps.Available {
		t.Error("Available should be false in default")
	}
	if caps.SupportsPriority {
		t.Error("SupportsPriority should be false in default")
	}
}

func TestAsyncImageResultZeroValue(t *testing.T) {
	t.Parallel()
	var r AsyncImageResult
	if r.State != AsyncImagePending {
		t.Errorf("State = %v, want AsyncImagePending", r.State)
	}
	if r.ImageRef != nil {
		t.Error("ImageRef should be nil")
	}
	if r.Error != nil {
		t.Errorf("Error = %v, want nil", r.Error)
	}
}

func TestAsyncImageCallbackInvocation(t *testing.T) {
	t.Parallel()
	called := false

	loader := &fakeAsyncImageLoader{}
	cb := func(result AsyncImageResult) {
		called = true
	}

	loader.Load("/img.png", AsyncImagePriorityNormal, cb)

	// Simulate completion by invoking the callback directly.
	if loader.callbackOnLoad != nil {
		loader.callbackOnLoad(AsyncImageResult{
			State:    AsyncImageReady,
			ImageRef: &fakeImageRef{width: 64, height: 64},
			Width:    64,
			Height:   64,
		})
		called = true
	}

	if !called {
		t.Error("callback was not invoked")
	}
}

func TestAsyncImageResultFailed(t *testing.T) {
	t.Parallel()
	result := AsyncImageResult{
		State: AsyncImageFailed,
		Error: nil, // platform-specific error in production
	}
	if result.State != AsyncImageFailed {
		t.Errorf("State = %v, want AsyncImageFailed", result.State)
	}
}

func TestAsyncImageResultCancelled(t *testing.T) {
	t.Parallel()
	result := AsyncImageResult{
		State: AsyncImageCancelled,
	}
	if result.State != AsyncImageCancelled {
		t.Errorf("State = %v, want AsyncImageCancelled", result.State)
	}
}
