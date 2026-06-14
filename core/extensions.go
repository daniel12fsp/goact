// Package core defines the central contracts and types for the UI toolkit.
//
// This file holds typed placeholders and documentation for deferred platform
// extension APIs. Each section defines core interfaces, types, and constants
// that platform adapters (X11, macOS, headless) will implement when the
// corresponding feature is built out.
//
// Current status: TBD (To Be Deferred). All interfaces are defined here as
// core contracts so callers in headless, testkit, and adapter layers can
// compile against stable types. Platform-specific production implementations
// live in adapter/*/extensions.go packages and return sentinel errors.
//
// Deferred extension areas:
//   - IME (Input Method Editor): platform-compose text input
//   - XDND (X11 Drag-and-Drop): drag source / drop target
//   - AT-SPI (Linux accessibility): assistive technology bridge
//   - macOS: Cocoa/AppKit platform extensions
//   - Shared X11: MIT-SHM, Xfixes, Xrender, XComposite
//   - Async Image: non-blocking image decode and upload
package core

// ---------------------------------------------------------------------------
// IME — Input Method Editor
// ---------------------------------------------------------------------------

// IMEEventType categorises IME-related events.
type IMEEventType int

const (
	// IMECompositionStart is emitted when the IME begins a composition session.
	IMECompositionStart IMEEventType = iota
	// IMECompositionUpdate is emitted when the composition string changes.
	IMECompositionUpdate
	// IMECompositionEnd is emitted when the IME finalises the composition.
	IMECompositionEnd
	// IMECandidateSelected is emitted when the user picks a candidate from the
	// IME candidate window.
	IMECandidateSelected
)

// IMEEvent carries the payload of an IME lifecycle event.
type IMEEvent struct {
	Type   IMEEventType
	Text   string // composition text (set for CompositionUpdate/End)
	Start  int    // cursor offset within the editor
	End    int
	Cursor int // selection cursor within composition text

	// CandidateWindowHint is a platform hint for positioning the IME candidate
	// window relative to the focused editor.
	CandidateWindowHint struct {
		X, Y, Width, Height int
	}
}

// IMEHandler is the contract for any text editor that participates in IME
// composition. Platform adapters invoke these methods during an IME session.
type IMEHandler interface {
	// HandleIMEEvent processes an IME lifecycle event and returns true if the
	// event was accepted (the editor supports IME composition).
	HandleIMEEvent(evt IMEEvent) bool
}

// IMECapabilities describes what IME features a platform supports.
type IMECapabilities struct {
	// Available indicates whether an IME is available on the platform.
	Available bool
	// SupportsCandidateWindow indicates whether the platform can display a
	// floating candidate selection window.
	SupportsCandidateWindow bool
	// SupportsSurroundingText indicates whether the IME can read text already
	// present in the editor for better prediction.
	SupportsSurroundingText bool
}

// DefaultIMECapabilities returns the baseline IME capability set (all
// features unavailable).
func DefaultIMECapabilities() IMECapabilities {
	return IMECapabilities{
		Available:               false,
		SupportsCandidateWindow: false,
		SupportsSurroundingText: false,
	}
}

// ---------------------------------------------------------------------------
// XDND — X11 Drag-and-Drop
// ---------------------------------------------------------------------------

// DragAction describes the type of drag operation.
type DragAction int

const (
	// DragActionCopy indicates the source data should be copied.
	DragActionCopy DragAction = iota
	// DragActionMove indicates the source data should be moved (deleted on drop).
	DragActionMove
	// DragActionLink indicates a link/reference to the source data.
	DragActionLink
	// DragActionAsk indicates the user should be asked which action to perform.
	DragActionAsk
)

// DragEventType categorises drag-and-drop lifecycle events.
type DragEventType int

const (
	// DragEnter is emitted when a dragged object enters a drop target.
	DragEnter DragEventType = iota
	// DragOver is emitted continuously while the pointer moves over a target.
	DragOver
	// DragLeave is emitted when the pointer exits a drop target.
	DragLeave
	// DragDrop is emitted when the object is dropped onto the target.
	DragDrop
	// DragEnd is emitted when the drag operation completes (drop or cancel).
	DragEnd
)

// DragEvent carries the payload of a drag-and-drop lifecycle event.
type DragEvent struct {
	Type      DragEventType
	X, Y      int // pointer position relative to the target component
	Actions   DragAction
	MIMETypes []string                          // available MIME types offered by the source
	Data      func(mime string) ([]byte, error) // lazily read source data
	Source    DragSource                        // the component that initiated the drag
	KeyState  ModifierKeyState                  // modifier keys held during the event
}

// ModifierKeyState captures the state of modifier keys during a pointer event.
type ModifierKeyState struct {
	Shift   bool
	Control bool
	Alt     bool
	Meta    bool
	Super   bool
}

// DragSource identifies the component that initiated a drag operation.
type DragSource interface {
	// SourceID returns a unique identifier for this source within its tree.
	SourceID() string
}

// DropTarget is the contract for components that accept drops.
type DropTarget interface {
	// OnDragEnter is called when a drag enters the target. Return the set of
	// supported actions or 0 to reject the drop.
	OnDragEnter(evt DragEvent) DragAction

	// OnDragMove is called as the pointer moves inside the target.
	OnDragMove(evt DragEvent)

	// OnDragLeave is called when the pointer exits the target.
	OnDragLeave(evt DragEvent)

	// OnDrop is called when the user drops the payload. Return the action
	// that was actually performed.
	OnDrop(evt DragEvent) DragAction
}

// DragAndDropCapabilities describes what DnD features a platform supports.
type DragAndDropCapabilities struct {
	// Available indicates whether the platform supports native DnD.
	Available bool
	// SupportsExternal indicates whether DnD from/to external applications
	// is supported.
	SupportsExternal bool
	// MaxMIMETypes is the maximum number of MIME types the platform can
	// advertise simultaneously. Zero means unknown/unlimited.
	MaxMIMETypes int
}

// DefaultDragAndDropCapabilities returns the baseline DnD capability set.
func DefaultDragAndDropCapabilities() DragAndDropCapabilities {
	return DragAndDropCapabilities{
		Available:        false,
		SupportsExternal: false,
		MaxMIMETypes:     0,
	}
}

// ---------------------------------------------------------------------------
// AT-SPI — Linux Accessibility Bridge
// ---------------------------------------------------------------------------

// ATSpiRole maps to the AT-SPI2 role constants used by the Linux accessibility
// bus. These follow the standardised AT-SPI2 enumeration.
type ATSpiRole int

// AT-SPI2 role constants (subset — extended as needed).
const (
	ATRoleUnknown      ATSpiRole = 0
	ATRolePushButton   ATSpiRole = 1
	ATRoleLabel        ATSpiRole = 2
	ATRoleImage        ATSpiRole = 3
	ATRoleText         ATSpiRole = 4
	ATRoleCheckBox     ATSpiRole = 5
	ATRoleRadioButton  ATSpiRole = 6
	ATRoleComboBox     ATSpiRole = 7
	ATRoleList         ATSpiRole = 8
	ATRoleListItem     ATSpiRole = 9
	ATRoleSlider       ATSpiRole = 10
	ATRoleScrollBar    ATSpiRole = 11
	ATRoleTable        ATSpiRole = 12
	ATRoleTableCell    ATSpiRole = 13
	ATRoleLink         ATSpiRole = 14
	ATRoleHeading      ATSpiRole = 15
	ATRoleDialog       ATSpiRole = 16
	ATRoleWindow       ATSpiRole = 17
	ATRolePanel        ATSpiRole = 18
	ATRoleMenu         ATSpiRole = 19
	ATRoleMenuItem     ATSpiRole = 20
	ATRoleToolTip      ATSpiRole = 21
	ATRoleNotification ATSpiRole = 22
)

// ATSpiState captures the accessible state of a UI element as exposed over
// the D-Bus accessibility bus.
type ATSpiState struct {
	Enabled       bool
	Sensitive     bool
	Visible       bool
	Showing       bool
	Focused       bool
	Focusable     bool
	Selectable    bool
	Selected      bool
	Checked       bool
	Expandable    bool
	Expanded      bool
	Modal         bool
	MultiLine     bool
	SingleLine    bool
	InvalidEntry  bool
	HasPopup      bool
	Required      bool
	Defunct       bool
	Active        bool
	Busy          bool
	Indeterminate bool
	ReadOnly      bool
}

// ATSpiNode is a single node in the AT-SPI2 accessibility tree. Each node
// corresponds to a UI element and carries role, state, text, children, and
// action metadata.
type ATSpiNode struct {
	Role          ATSpiRole
	States        ATSpiState
	Name          string
	Description   string
	Value         string
	Children      []*ATSpiNode
	IndexInParent int
}

// ATSpiBridge is the contract for registering a toolkit accessibility tree
// with the AT-SPI2 D-Bus daemon. Platform adapters on Linux implement this.
type ATSpiBridge interface {
	// RegisterATRoot announces the root node to the AT-SPI bus.
	RegisterATRoot(root *ATSpiNode) error
	// UnregisterATRoot removes the root node from the AT-SPI bus.
	UnregisterATRoot() error
	// EmitATEvent fires an accessible event (focus, selection, value change)
	// on the D-Bus.
	EmitATEvent(event string, node *ATSpiNode) error
}

// ATSpiCapabilities describes what AT-SPI features a platform supports.
type ATSpiCapabilities struct {
	// Available indicates whether an AT-SPI bridge is active.
	Available bool
	// SupportsTreeChangeEvents indicates whether the platform emits
	// children-changed events.
	SupportsTreeChangeEvents bool
	// SupportsStateChangeEvents indicates whether the platform emits
	// state-changed events.
	SupportsStateChangeEvents bool
	// SupportsTextCaretMoved indicates whether the platform emits
	// text-caret-moved events.
	SupportsTextCaretMoved bool
}

// DefaultATSpiCapabilities returns the baseline AT-SPI capability set.
func DefaultATSpiCapabilities() ATSpiCapabilities {
	return ATSpiCapabilities{
		Available:                 false,
		SupportsTreeChangeEvents:  false,
		SupportsStateChangeEvents: false,
		SupportsTextCaretMoved:    false,
	}
}

// ---------------------------------------------------------------------------
// macOS — Cocoa/AppKit Platform Extensions
// ---------------------------------------------------------------------------

// MacOSWindowHint describes platform-specific window attributes available on
// macOS via AppKit NSWindow.
type MacOSWindowHint struct {
	// TitlebarAppearsTransparent allows the titlebar to blend with content.
	TitlebarAppearsTransparent bool
	// TitlebarSeparatorStyle sets the separator appearance (0 = default).
	TitlebarSeparatorStyle int
	// FullSizeContentView extends the content view into the titlebar.
	FullSizeContentView bool
	// OpaqueBackground disables window backing-store transparency.
	OpaqueBackground bool
	// DisableWindowRestoration prevents the system from restoring this window.
	DisableWindowRestoration bool
	// ToolbarStyle sets the toolbar appearance (0 = default, 1 = unified,
	// 2 = expanded).
	ToolbarStyle int
}

// MacOSAppearance describes the macOS appearance mode.
type MacOSAppearance int

const (
	// MacOSAppearanceDefault follows the system setting.
	MacOSAppearanceDefault MacOSAppearance = iota
	// MacOSAppearanceLight forces light mode.
	MacOSAppearanceLight
	// MacOSAppearanceDark forces dark mode.
	MacOSAppearanceDark
)

// MacOSPlatformHints aggregates macOS-specific window and application hints
// that can be applied when creating the NSApplication/NSWindow.
type MacOSPlatformHints struct {
	Appearance              MacOSAppearance
	WindowHint              MacOSWindowHint
	DisableAutomaticTabbing bool
	DisableTabbedWindows    bool
}

// DefaultMacOSPlatformHints returns the baseline macOS hints.
func DefaultMacOSPlatformHints() MacOSPlatformHints {
	return MacOSPlatformHints{
		Appearance:              MacOSAppearanceDefault,
		DisableAutomaticTabbing: false,
		DisableTabbedWindows:    false,
	}
}

// MacOSClipboardFormat maps MIME types to macOS NSPasteboard types.
type MacOSClipboardFormat struct {
	MIMEType       string
	PasteboardType string
}

// ---------------------------------------------------------------------------
// Shared X11 — MIT-SHM, Xfixes, Xrender, XComposite
// ---------------------------------------------------------------------------

// X11SharedMemoryInfo describes a shared-memory segment used for
// MIT-SHM image transfers between client and X server.
type X11SharedMemoryInfo struct {
	// ShmID is the System V shared memory segment identifier.
	ShmID int
	// ShmAddr is the attached address (nil for pending attach).
	ShmAddr uintptr
	// Width and Height in pixels.
	Width  int
	Height int
	// Depth is the number of bits per pixel.
	Depth int
	// BytesPerLine is the number of bytes per scanline.
	BytesPerLine int
	// Attached indicates whether the segment has been attached.
	Attached bool
}

// X11RenderPicture is a handle to an XRender Picture object.
type X11RenderPicture struct {
	PictureID uint
	Drawable  uint
	Width     int
	Height    int
}

// X11CompositeRedirect describes a single window's compositing redirect
// status for use with the XComposite extension.
type X11CompositeRedirect struct {
	// Window is the X11 window ID.
	Window uint
	// Redirected indicates whether automatic compositing redirection is active.
	Redirected bool
	// UpdateRegion is the bounding box of the damage region since last reset.
	UpdateRegion struct{ X, Y, Width, Height int }
}

// X11ExtensionCapabilities describes which X11 extensions are available
// on the current display connection.
type X11ExtensionCapabilities struct {
	// MITSHM indicates whether MIT-SHM shared memory pixmaps are available.
	MITSHM bool
	// XFixes indicates whether the XFixes extension is available.
	XFixes bool
	// XRender indicates whether the XRender extension is available.
	XRender bool
	// XComposite indicates whether the XComposite extension is available.
	XComposite bool
	// XInput2 indicates whether the XInput 2 extension is available
	// (for multitouch and advanced input).
	XInput2 bool
	// XDND indicates whether the XDND protocol is supported by the window
	// manager.
	XDND bool
	// Damage indicates whether the Damage extension is available.
	Damage bool
	// XTest indicates whether the XTest extension is available.
	XTest bool
}

// DefaultX11ExtensionCapabilities returns the baseline X11 extension set
// (all unavailable).
func DefaultX11ExtensionCapabilities() X11ExtensionCapabilities {
	return X11ExtensionCapabilities{}
}

// ---------------------------------------------------------------------------
// Async Image — Non-blocking Image Decode and Upload
// ---------------------------------------------------------------------------

// AsyncImagePriority defines the priority for an async image load request.
type AsyncImagePriority int

const (
	// AsyncImagePriorityLow is suitable for pre-loading off-screen images.
	AsyncImagePriorityLow AsyncImagePriority = iota
	// AsyncImagePriorityNormal is the standard loading priority.
	AsyncImagePriorityNormal
	// AsyncImagePriorityHigh is for images in the current viewport.
	AsyncImagePriorityHigh
	// AsyncImagePriorityCritical blocks the frame until the image is ready.
	AsyncImagePriorityCritical
)

// AsyncImageState describes the current state of an asynchronous image load.
type AsyncImageState int

const (
	// AsyncImagePending indicates the load request has been queued.
	AsyncImagePending AsyncImageState = iota
	// AsyncImageLoading indicates the image is being decoded.
	AsyncImageLoading
	// AsyncImageReady indicates the image data is available as an ImageRef.
	AsyncImageReady
	// AsyncImageFailed indicates the load or decode failed.
	AsyncImageFailed
	// AsyncImageCancelled indicates the load request was cancelled.
	AsyncImageCancelled
)

// AsyncImageResult carries the outcome of an asynchronous image load.
type AsyncImageResult struct {
	State    AsyncImageState
	ImageRef ImageRef
	Error    error
	Width    int
	Height   int
}

// AsyncImageCallback is invoked when an async image load completes,
// fails, or is cancelled.
type AsyncImageCallback func(result AsyncImageResult)

// AsyncImageLoader is the contract for queueing and managing asynchronous
// image decode and GPU upload operations.
type AsyncImageLoader interface {
	// Load enqueues a non-blocking image load from the given path. The
	// callback is called on the main thread when the image is ready.
	Load(path string, priority AsyncImagePriority, cb AsyncImageCallback) LoadRequestID

	// Cancel cancels a pending or in-flight load request.
	Cancel(id LoadRequestID)

	// PendingCount returns the number of queued but not yet started loads.
	PendingCount() int

	// InFlightCount returns the number of currently decoding loads.
	InFlightCount() int

	// SetMaxConcurrency limits how many images decode simultaneously.
	// A value <= 0 restores the default.
	SetMaxConcurrency(n int)
}

// LoadRequestID uniquely identifies an async image load request.
type LoadRequestID uint64

// AsyncImageCapabilities describes the async image loading features a
// platform supports.
type AsyncImageCapabilities struct {
	// Available indicates whether asynchronous image loading is supported.
	Available bool
	// MaxConcurrentDecodes is the maximum number of simultaneous decode
	// operations. Zero means unknown/unlimited.
	MaxConcurrentDecodes int
	// SupportsPriority indicates whether load priorities are respected.
	SupportsPriority bool
	// SupportsStreaming indicates whether the platform supports progressive
	// / streaming image decode.
	SupportsStreaming bool
}

// DefaultAsyncImageCapabilities returns the baseline async image capability set.
func DefaultAsyncImageCapabilities() AsyncImageCapabilities {
	return AsyncImageCapabilities{
		Available:            false,
		MaxConcurrentDecodes: 0,
		SupportsPriority:     false,
		SupportsStreaming:    false,
	}
}
