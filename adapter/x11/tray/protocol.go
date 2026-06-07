//go:build !nox11

package tray

// Atom name constants for freedesktop.org system tray specification.
const (
	// SystemTraySelectionFormat is the printf format for screen-specific
	// tray selection atoms (e.g. _NET_SYSTEM_TRAY_S0).
	SystemTraySelectionFormat = "_NET_SYSTEM_TRAY_S%d"

	AtomNetSystemTrayOpcode      = "_NET_SYSTEM_TRAY_OPCODE"
	AtomNetSystemTrayMessageData = "_NET_SYSTEM_TRAY_MESSAGE_DATA"
	AtomNetSystemTrayOrientation = "_NET_SYSTEM_TRAY_ORIENTATION"
	AtomNetSystemTrayColors      = "_NET_SYSTEM_TRAY_COLORS"
	AtomManager                  = "MANAGER"
	AtomXEmbed                   = "_XEMBED"
	AtomXEmbedInfo               = "_XEMBED_INFO"
	AtomWMClass                  = "WM_CLASS"
	AtomWMName                   = "WM_NAME"
	AtomNetWMName                = "_NET_WM_NAME"
)

// System tray client message opcodes.
const (
	OpcodeRequestDock   = 0
	OpcodeBeginMessage  = 1
	OpcodeCancelMessage = 2
)

// XEmbed protocol opcodes and constants.
const (
	XEmbedEmbeddedNotify   = 0
	XEmbedWindowActivate   = 1
	XEmbedWindowDeactivate = 2
	XEmbedVersion          = 0
	XEmbedMappedFlag       = uint32(1)
)

// TrayOrientationHorz is the horizontal tray orientation value.
const TrayOrientationHorz = 0

// Defaults.
const (
	// DefaultIconSize is the default tray icon size in pixels.
	DefaultIconSize = 16

	// DefaultSpacing is the default spacing between tray icons in pixels.
	DefaultSpacing = 0
)
