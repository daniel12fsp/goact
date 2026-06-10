package core

import (
	"toolkit/layout"
	"toolkit/render"
)

// HitResult represents a resolved hit target at a given point.
type HitResult struct {
	Target render.InstanceKey
	Region layout.HitRegion
}

// HitTest returns the topmost HitResult whose hit region contains the given
// point (x, y). Nil is returned when no region contains the point or when
// targets is empty. Ties are broken by Z (higher Z wins), which preserves
// tree depth ordering.
func HitTest(x, y float64, targets []HitResult) *HitResult {
	var best *HitResult
	for i := range targets {
		r := targets[i].Region.Rect
		if x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height {
			if best == nil || targets[i].Region.Z > best.Region.Z {
				best = &targets[i]
			}
		}
	}
	return best
}
