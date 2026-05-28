// Package x11 provides an X11 renderer with a stub fallback and a
// visible placeholder for lifecycle smoke tests.
//
// The package contains three rendering paths:
//  1. Placeholder renderer (renderer.go, build tag !nox11): fills the
//     X11 window with a solid background colour. Sufficient for initial
//     lifecycle smoke tests before real app-tree rasterization (TASK-016).
//  2. Stub rasterizer (renderer_stub.go, unconditional): always returns
//     ErrX11Unavailable. Lets code compile without X11 runtime libs.
//  3. Seams layer (renderer_seams.go, unconditional): injectable function
//     pointers for GL texture/font/image operations and the placeholder
//     paint function. Tests replace seams with fakes.
//
// Architecture
//
//   - The stub exists so code referencing an X11 renderer compiles
//     without the X11 development headers or runtime libraries.
//   - The placeholder renderer (build tag !nox11) uses xgb to paint
//     into the X11 window. Callers inject the xgb connection and
//     window handle.
//   - The Rasterizer stub implements the full raster interface but
//     always returns ErrX11Unavailable. Real rasterization (TASK-016)
//     will replace or extend it.
//
// Use renderer/headless for offscreen deterministic rendering.
// Use testkit.Renderer for fake frame recording in tests.
package x11
