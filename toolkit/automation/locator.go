package automation

import (
	"image"
	"strings"

	renderpkg "toolkit/render"
)

// Position represents a pixel coordinate in the rendered frame.
// It is intended for mouse-like automation primitives.
type Position struct {
	X int
	Y int
}

// RegionLocator locates interactive elements using renderer click regions.
//
// This is intentionally backend-agnostic: both X11 and PNG backends ultimately
// render click regions via the canvas renderer.
type RegionLocator struct {
	regions []renderpkg.ClickRegion
}

// NewRegionLocator creates a locator from a click-region snapshot.
func NewRegionLocator(regions []renderpkg.ClickRegion) *RegionLocator {
	cpy := make([]renderpkg.ClickRegion, len(regions))
	copy(cpy, regions)
	return &RegionLocator{regions: cpy}
}

// FindByText returns the center position of the first interactive region whose
// payload contains the provided text. Returns nil if not found.
func (l *RegionLocator) FindByText(text string) *Position {
	if l == nil || text == "" {
		return nil
	}
	for _, r := range l.regions {
		if !r.Interactive {
			continue
		}
		if strings.Contains(r.EventPayload, text) {
			pos := regionCenter(r.Bounds)
			return &pos
		}
	}
	return nil
}

// FindByID returns the center position of the first interactive region matching
// the provided component ID.
//
// Convention:
//   - inputs render click payloads as "input:<component-id>".
//   - buttons may render payloads as either their text or their explicit name.
//
// Returns nil if not found.
func (l *RegionLocator) FindByID(id string) *Position {
	if l == nil || id == "" {
		return nil
	}
	for _, r := range l.regions {
		if !r.Interactive {
			continue
		}
		if r.EventPayload == id {
			pos := regionCenter(r.Bounds)
			return &pos
		}
		if strings.TrimPrefix(r.EventPayload, "input:") == id {
			pos := regionCenter(r.Bounds)
			return &pos
		}
	}
	return nil
}

func regionCenter(bounds image.Rectangle) Position {
	return Position{X: (bounds.Min.X + bounds.Max.X) / 2, Y: (bounds.Min.Y + bounds.Max.Y) / 2}
}
