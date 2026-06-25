package core

// WindowConfig specifies platform window creation parameters.
// Default values are applied by Normalize.
type WindowConfig struct {
	Width      int
	Height     int
	Title      string
	Fullscreen bool
	Resizable  bool
	VSync      bool
	MinWidth   int
	MinHeight  int
	MaxWidth   int
	MaxHeight  int

	// ARGBVisual enables transparent window background (BackPixmapNone)
	// for floating/composited windows.
	ARGBVisual bool

	// CloseOnOutsideClick requests a platform close event when a mouse click
	// moves focus outside this window. Platforms that cannot distinguish the
	// cause of focus loss should ignore this flag instead of treating blur as
	// close.
	CloseOnOutsideClick bool

	// MonitorX, MonitorY, MonitorW, MonitorH specify the monitor's geometry
	// for per-display window positioning. When MonitorW > 0, the driver uses
	// these values instead of querying the primary screen geometry.
	MonitorX, MonitorY, MonitorW, MonitorH int
}

const (
	// DefaultWindowWidth is the fallback width when Width <= 0.
	DefaultWindowWidth = 800
	// DefaultWindowHeight is the fallback height when Height <= 0.
	DefaultWindowHeight = 600
	// DefaultWindowTitle is the fallback title when Title is empty.
	DefaultWindowTitle = "UI Toolkit"
)

// Normalize applies default values and clamps dimensions to min/max bounds.
// Returns the config to allow chaining.
func (c *WindowConfig) Normalize() *WindowConfig {
	if c.Width <= 0 {
		c.Width = DefaultWindowWidth
	}
	if c.Height <= 0 {
		c.Height = DefaultWindowHeight
	}
	if c.Title == "" {
		c.Title = DefaultWindowTitle
	}
	if c.MinWidth > 0 && c.Width < c.MinWidth {
		c.Width = c.MinWidth
	}
	if c.MinHeight > 0 && c.Height < c.MinHeight {
		c.Height = c.MinHeight
	}
	if c.MaxWidth > 0 && c.Width > c.MaxWidth {
		c.Width = c.MaxWidth
	}
	if c.MaxHeight > 0 && c.Height > c.MaxHeight {
		c.Height = c.MaxHeight
	}
	return c
}
