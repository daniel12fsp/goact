// Package render provides rendering abstractions and primitives.
//
// Core types:
//   - RenderNode / RenderTree: app render tree structure
//   - DrawOp: individual drawing operation with platform-neutral type
//   - Frame: timing-aware frame with draw ops (used by frame loop)
//   - RenderFrame: full render pipeline output (identity, size, ops, dirty)
//   - Size: logical rendering dimensions
//   - DrawOpType: platform-neutral operation category (Fill, Text, Rect, Clear)
//
// The render package defines platform-neutral contracts consumed by both
// headless and X11 renderers. Draw operations carry a Type field for
// operation-specific semantics and a Payload field for operation data.
//
// Architecture rule: define contracts in render; inject platform renderer
// implementations through adapters. Keep rendering separate from app logic.
package render
