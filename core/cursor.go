package core

import "toolkit/cursor"

// CursorShape is a type alias for cursor.Shape, re-exported so consumers
// depend on the core contract layer rather than the cursor package directly.
type CursorShape = cursor.Shape

// CursorShape constants re-exported from the cursor package.
const (
	CursorArrow      = cursor.Arrow
	CursorText       = cursor.Text
	CursorHand       = cursor.Hand
	CursorCrosshair  = cursor.Crosshair
	CursorPointer    = cursor.Pointer
	CursorWait       = cursor.Wait
	CursorResizeNS   = cursor.ResizeNS
	CursorResizeEW   = cursor.ResizeEW
	CursorNotAllowed = cursor.NotAllowed
)
