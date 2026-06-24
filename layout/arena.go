package layout

import "toolkit/arena"

var frameArena *arena.Arena

// SetFrameArena sets the arena used for positioned-node and hit-region slices
// during the current frame. Callers should set this at the top of each frame
// and clear it (SetFrameArena(nil)) after the frame completes.
// When nil (default), all slices use the Go heap.
func SetFrameArena(a *arena.Arena) { frameArena = a }
