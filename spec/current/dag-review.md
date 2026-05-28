# DAG Review — Headless, X11, and Automation Platforms

## Context

Generated from `spec/2026-05-26-headless-x11-automation-spec.md` after auditing the current repo.

Baseline before task planning:

- `go test ./...` passes.
- Working tree was clean before writing this file.
- Previous `spec/*.jsonl` planning artifacts were deleted by the latest spec commit and are not being reused.
- Existing v0 toolkit work is present: core runtime/events, signals, component/flex/layout/testkit, apps/sample, apps/bar.
- New spec work is mostly not implemented yet: no `font`, no `adapter/headless`, no `renderer/headless`, no `adapter/x11`, no `renderer/x11`; `core.Driver` still has `Init()` not `Init(WindowConfig)`; `platform.Capabilities` still exists; automation pixel image API is absent.

Decision log applied:

- D001: Keep current top-level package layout.
- D002: Split X11 into build-tagged contracts/stubs first; real XCB/EGL/OpenGL later.
- D003: Make `core.Driver.Init(core.WindowConfig)` the only API.
- D004: Constructor config is default; `Init(config)` is authoritative override.
- D005: Delete `platform.Capabilities`; use `core.Capabilities` canonically.
- D006: Headless renderer MVP first; deterministic pixels, defer high-fidelity rounded rect AA refinements.
- D007: Use tiny deterministic bitmap font provider first.
- D008: Put planning artifacts under `spec/`, not project root.
- D009: Replace `RuntimeSnapshot` with new component snapshot API, via compatibility migration steps.
- D010: Extend render/layout contracts with text/image/input/component metadata.
- D011: Add typed `core.InstanceKey`.
- D012: Extend `input.Props` with `Name`, `Type`, `Value` while keeping existing fields during migration.
- D013: Add `core.ErrNotCached`.
- D014: Replace/delete public `adapter/fake` and `renderer/fake`; keep `testkit`.
- D015: X11 scope is build-tagged API, capability wiring, fake-tested seams, and explicit TODO/unavailable errors only.
- D016: Add minimal `core.Diagnostic` and `core.DiagnosticSink`.
- D017: Add small style registry/resolver.
- D018: Add pure-Go SVG rasterization as a separate task.
- D019: Migrate automation snapshots in compatibility steps; tests pass after every task.
- D020: Add `WindowConfig.Normalize()` defaults.
- D021: TBD areas get typed extension seams only: X11 IME, XDND, AT-SPI, macOS, multi-window shared X11, async dynamic image API.
- D022: Add optional `core.RasterTarget` framebuffer contract.
- D023: Add `component.NewSignal(scope, name, initial)` with snapshot registration.
- D024: Add optional `core.PixelImageProvider` / pixel texture access for raster renderers.
- D025: SVG support uses a full external library, not a deterministic subset.
- D026: Use `github.com/srwiley/oksvg` + `github.com/srwiley/rasterx` for SVG.

## Proposed Implementation DAG

```mermaid
graph TD
  TASK-001["TASK-001: Extend core platform contracts"]
  TASK-002["TASK-002: Canonicalize capabilities through core"]
  TASK-003["TASK-003: Add font package contracts and deterministic bitmap provider"]
  TASK-004["TASK-004: Add style registry and resolver"]
  TASK-005["TASK-005: Extend render/input/layout metadata contracts"]
  TASK-006["TASK-006: Add component signal snapshot registration"]
  TASK-007["TASK-007: Add new automation snapshot API alongside old fields"]
  TASK-008["TASK-008: Migrate repo tests/users to component snapshot API"]
  TASK-009["TASK-009: Remove old RuntimeSnapshot exported field API"]
  TASK-010["TASK-010: Implement cached PNG/JPEG image provider and pixel access"]
  TASK-011["TASK-011: Implement adapter/headless driver"]
  TASK-012["TASK-012: Implement renderer/headless MVP rasterizer"]
  TASK-013["TASK-013: Integrate headless frame loop and pixel snapshots"]
  TASK-014["TASK-014: Replace public fake adapter/renderer packages"]
  TASK-015["TASK-015: Add SVG rasterization via oksvg/rasterx"]
  TASK-016["TASK-016: Add X11 build-tagged package contracts and unavailable errors"]
  TASK-017["TASK-017: Add X11 driver seam, config, DPI, cursor, and event mapping tests"]
  TASK-018["TASK-018: Add X11 clipboard selection seam tests"]
  TASK-019["TASK-019: Add X11 renderer/font/image stub seams and diagnostics"]
  TASK-020["TASK-020: Add TBD extension seams and deferral docs/tests"]
  TASK-021["TASK-021: Add integration, boundary, and traceability validation"]
  TASK-022["TASK-022: Add performance and deterministic golden-pixel tests"]

  TASK-001 --> TASK-002
  TASK-001 --> TASK-005
  TASK-001 --> TASK-007
  TASK-001 --> TASK-010
  TASK-001 --> TASK-011
  TASK-001 --> TASK-016

  TASK-003 --> TASK-012
  TASK-004 --> TASK-005
  TASK-004 --> TASK-012
  TASK-005 --> TASK-007
  TASK-005 --> TASK-012
  TASK-006 --> TASK-007
  TASK-007 --> TASK-008
  TASK-008 --> TASK-009

  TASK-010 --> TASK-012
  TASK-010 --> TASK-015
  TASK-011 --> TASK-013
  TASK-012 --> TASK-013
  TASK-013 --> TASK-014
  TASK-013 --> TASK-022
  TASK-014 --> TASK-021
  TASK-015 --> TASK-021

  TASK-002 --> TASK-016
  TASK-003 --> TASK-019
  TASK-010 --> TASK-019
  TASK-016 --> TASK-017
  TASK-016 --> TASK-018
  TASK-016 --> TASK-019
  TASK-017 --> TASK-021
  TASK-018 --> TASK-021
  TASK-019 --> TASK-021
  TASK-020 --> TASK-021
  TASK-021 --> TASK-022
```

## Task Coverage Summary

| Task | Requirement coverage |
|---|---|
| TASK-001 | `core.Driver.Init(WindowConfig)`, `WindowConfig.Normalize`, `Cursor`, `Clipboard`, `ImageProvider`, `ErrNotCached`, `TextureHandle`, `RasterTarget`, diagnostics, driver config defaults. |
| TASK-002 | `core.Capabilities` is canonical; `platform.Capabilities` removed; renderer capability fields added. |
| TASK-003 | Separate `toolkit/font` package; no platform imports; deterministic default bitmap provider. |
| TASK-004 | Style registry/resolver for renderer access to colors/opacity/size. |
| TASK-005 | Render/layout/input metadata needed for text, images, inputs, component identity, and draw-op capture. |
| TASK-006 | `component.NewSignal(scope, name, initial)` and signal snapshot registry. |
| TASK-007 | New `RuntimeSnapshot` / `ComponentSnapshot` methods, compatibility bridge, image method placeholders. |
| TASK-008 | Existing tests/apps migrated to new snapshot access while old fields still exist. |
| TASK-009 | Old exported snapshot fields removed after migration. |
| TASK-010 | Cached PNG/JPEG image provider, `ErrNotCached`, `PixelImageProvider`. |
| TASK-011 | `adapter/headless.Driver`: double buffers, DPI, cursor record, in-memory clipboard, snapshot. |
| TASK-012 | `renderer/headless.Renderer`: deterministic rectangles/borders/clips/text/images. |
| TASK-013 | Frame loop/headless integration; `RuntimeSnapshot.Image()` and `HasImage()`. |
| TASK-014 | Delete/replace public fake adapter/renderer packages; preserve `testkit`. |
| TASK-015 | SVG support through `oksvg`/`rasterx` as separate dependency task. |
| TASK-016 | `adapter/x11` and `renderer/x11` API surfaces behind build tags/stubs with unavailable errors. |
| TASK-017 | X11 config/DPI/cursor/event mapping seams with fake sources. |
| TASK-018 | X11 clipboard XCB-selection seam and timeout tests using fakes. |
| TASK-019 | X11 renderer/font/image stubs, capabilities, diagnostics, texture-handle seams. |
| TASK-020 | Explicit seams/docs/tests for deferred TBD areas. |
| TASK-021 | Import-boundary, grep, traceability, and API coverage validation. |
| TASK-022 | Performance guard tests and deterministic golden-pixel tests. |

## Validation Checklist

- [ ] No circular dependencies.
- [ ] First task has no dependencies.
- [ ] Every node has a stable ID.
- [ ] Every requirement maps to at least one task.
- [ ] Every task has at least one verification path.
- [ ] Architecture boundaries are respected.
- [ ] Rendering is separate from headless/core logic.
- [ ] Platform behavior uses adapters.
- [ ] Tests use fake adapters where applicable.
- [ ] Performance constraints are represented.
- [ ] X11 tasks are portable and do not require real X11/EGL/OpenGL to run `go test ./...`.
- [ ] SVG dependency task is isolated from the initial image-provider task.
- [ ] Snapshot migration preserves passing tests after every task.

## Open Questions

None.

---

## Dag review

**1)** approved  
**2)** request_changes  
**3)** has_questions
